// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fs_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/wrappers"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

const fileCacheEvictBytesCountMetric = "file_cache/evict_bytes_count"

func readFileCacheEvictMetric(ctx context.Context, t *testing.T, reader *metric.ManualReader) (capacity, invalidation int64) {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != fileCacheEvictBytesCountMetric {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			require.True(t, ok, "%s is a %T, not a Sum[int64]", fileCacheEvictBytesCountMetric, m.Data)
			require.True(t, sum.IsMonotonic, "%s must be a monotonic counter", fileCacheEvictBytesCountMetric)
			for _, dp := range sum.DataPoints {
				reason, _ := dp.Attributes.Value("evict_reason")
				switch reason.AsString() {
				case "capacity":
					capacity = dp.Value
				case "invalidation":
					invalidation = dp.Value
				default:
					t.Errorf("unexpected evict_reason %q", reason.AsString())
				}
			}
		}
	}
	return capacity, invalidation
}

func TestFileCacheEvict_EndToEnd(t *testing.T) {
	ctx := context.Background()

	t.Run("unlink invalidation and cache hit", func(t *testing.T) {
		params := defaultServerConfigParams()
		params.enableFileCache = true
		bucket, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, false)
		server = wrappers.WithMonitoring(server, mh)

		content := strings.Repeat("file-cache-evict-", 500)
		createWithContents(ctx, t, bucket, "evict.txt", content)

		lookupOp := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "evict.txt"}
		require.NoError(t, server.LookUpInode(ctx, lookupOp))
		openOp := &fuseops.OpenFileOp{Inode: lookupOp.Entry.Child}
		require.NoError(t, server.OpenFile(ctx, openOp))
		require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
			Inode:  lookupOp.Entry.Child,
			Handle: openOp.Handle,
			Offset: 0,
			Dst:    make([]byte, len(content)),
		}))
		// Cache hit must not record any eviction.
		require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
			Inode:  lookupOp.Entry.Child,
			Handle: openOp.Handle,
			Offset: 0,
			Dst:    make([]byte, len(content)),
		}))
		waitForMetricsProcessing()
		capEvict, invEvict := readFileCacheEvictMetric(ctx, t, reader)
		assert.Zero(t, capEvict)
		assert.Zero(t, invEvict)

		// Unlink invalidates the cache entry.
		require.NoError(t, server.Unlink(ctx, &fuseops.UnlinkOp{Parent: fuseops.RootInodeID, Name: "evict.txt"}))
		waitForMetricsProcessing()
		capEvict, invEvict = readFileCacheEvictMetric(ctx, t, reader)
		assert.Zero(t, capEvict)
		assert.GreaterOrEqual(t, invEvict, int64(len(content)))
	})

	t.Run("capacity eviction when cache max-size-mb is exceeded", func(t *testing.T) {
		origProvider := otel.GetMeterProvider()
		t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
		reader := metric.NewManualReader()
		otel.SetMeterProvider(metric.NewMeterProvider(metric.WithReader(reader)))
		mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
		require.NoError(t, err)

		bucketName := "test-bucket"
		bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, gcs.BucketType{})
		cacheDir := t.TempDir()
		t.Cleanup(func() { os.RemoveAll(cacheDir) })

		server, err := fs.NewFileSystem(ctx, &fs.ServerConfig{
			NewConfig: &cfg.Config{
				CacheDir:        cfg.ResolvedPath(cacheDir),
				EnableNewReader: true,
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:             1,
					CacheFileForRangeRead: true,
				},
			},
			MetricHandle: mh,
			TraceHandle:  tracing.NewNoopTracer(),
			CacheClock:   &timeutil.SimulatedClock{},
			BucketName:   bucketName,
			BucketManager: &fakeBucketManagerWithMetrics{
				buckets: map[string]gcs.Bucket{bucketName: bucket},
			},
			SequentialReadSizeMb: 200,
		})
		require.NoError(t, err)
		server = wrappers.WithMonitoring(server, mh)

		size := 700 * 1024 // Two 700 KiB files exceed 1 MiB max-size-mb.
		payload := strings.Repeat("c", size)
		createWithContents(ctx, t, bucket, "a.bin", payload)
		createWithContents(ctx, t, bucket, "b.bin", payload)

		for _, name := range []string{"a.bin", "b.bin"} {
			lookup := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: name}
			require.NoError(t, server.LookUpInode(ctx, lookup))
			open := &fuseops.OpenFileOp{Inode: lookup.Entry.Child}
			require.NoError(t, server.OpenFile(ctx, open))
			require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
				Inode:  lookup.Entry.Child,
				Handle: open.Handle,
				Offset: 0,
				Dst:    make([]byte, size),
			}))
		}
		waitForMetricsProcessing()

		capEvict, invEvict := readFileCacheEvictMetric(ctx, t, reader)
		assert.GreaterOrEqual(t, capEvict, int64(size))
		assert.Zero(t, invEvict)
	})
}
