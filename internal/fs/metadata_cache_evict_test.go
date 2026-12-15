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
	"fmt"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/metadata"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/wrappers"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/caching"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

const metadataCacheEvictBytesCount = "metadata_cache/evict_bytes_count"

type evictCounts struct {
	posCap, negCap int64
	posInv, negInv int64
}

func metadataCacheEvictBytes(ctx context.Context, t *testing.T, reader *metric.ManualReader) (got evictCounts) {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != metadataCacheEvictBytesCount {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			require.True(t, ok, "%s is a %T, not a Sum[int64]", metadataCacheEvictBytesCount, m.Data)
			require.True(t, sum.IsMonotonic, "%s must be a monotonic counter", metadataCacheEvictBytesCount)
			for _, dp := range sum.DataPoints {
				status, _ := dp.Attributes.Value("entry_status")
				reason, _ := dp.Attributes.Value("evict_reason")
				switch {
				case status.AsString() == "positive" && reason.AsString() == "capacity":
					got.posCap = dp.Value
				case status.AsString() == "negative" && reason.AsString() == "capacity":
					got.negCap = dp.Value
				case status.AsString() == "positive" && reason.AsString() == "invalidation":
					got.posInv = dp.Value
				case status.AsString() == "negative" && reason.AsString() == "invalidation":
					got.negInv = dp.Value
				default:
					t.Errorf("unexpected attributes entry_status=%q evict_reason=%q", status.AsString(), reason.AsString())
				}
			}
		}
	}
	return got
}

func TestMetadataCacheEvictBytesCount_EndToEndScenarios(t *testing.T) {
	ctx := context.Background()

	t.Run("Empty cache has zero evictions", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)

		got := metadataCacheEvictBytes(ctx, t, env.reader)

		assert.Zero(t, got)
	})

	t.Run("TTL expiration records invalidation for positive and negative entries", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)
		env.putObject(ctx, t, "file.txt")
		_, err := env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		_, err = env.lookUp(ctx, fuseops.RootInodeID, "missing.txt")
		require.Equal(t, fuse.ENOENT, err)

		// Advance past TTL and re-lookup so expired entries are evicted as invalidation.
		env.clock.AdvanceTime(env.ttl + time.Second)
		_, err = env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		_, err = env.lookUp(ctx, fuseops.RootInodeID, "missing.txt")
		require.Equal(t, fuse.ENOENT, err)

		got := metadataCacheEvictBytes(ctx, t, env.reader)
		assert.Positive(t, got.posInv)
		assert.Positive(t, got.negInv)
		assert.Zero(t, got.posCap)
		assert.Zero(t, got.negCap)
	})

	t.Run("SetInodeAttributes invalidates positive entry without capacity eviction", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)
		env.putObject(ctx, t, "file.txt")
		res, err := env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)

		mtime := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
		err = env.server.SetInodeAttributes(ctx, &fuseops.SetInodeAttributesOp{
			Inode: res.Entry.Child,
			Mtime: &mtime,
		})
		require.NoError(t, err)

		got := metadataCacheEvictBytes(ctx, t, env.reader)
		assert.Positive(t, got.posInv)
		assert.Zero(t, got.posCap)
	})

	t.Run("Tight cache capacity triggers capacity evictions", func(t *testing.T) {
		origProvider := otel.GetMeterProvider()
		t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
		reader := metric.NewManualReader()
		otel.SetMeterProvider(metric.NewMeterProvider(metric.WithReader(reader)))
		mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
		require.NoError(t, err)

		clock := &timeutil.SimulatedClock{}
		clock.SetTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		const bucketName = "test-bucket"
		uncached := fake.NewFakeBucket(clock, bucketName, gcs.BucketType{})
		// Room for only ~2 positive entries.
		statCache := metadata.NewStatCacheBucketView(
			metadata.NewSharedStatCache(uint64(2*cfg.AverageSizeOfPositiveStatCacheEntry), mh),
			"",
		)
		cached := caching.NewFastStatBucket(metadataCacheTTL, statCache, clock, uncached, metadataCacheTTL, true, false, false)

		server, err := fs.NewFileSystem(ctx, &fs.ServerConfig{
			NewConfig: &cfg.Config{
				EnableHns:                  true,
				EnableTypeCacheDeprecation: true,
				MetadataCache:              cfg.MetadataCacheConfig{TtlSecs: int64(metadataCacheTTL.Seconds()), NegativeTtlSecs: int64(metadataCacheTTL.Seconds()), TypeCacheMaxSizeMb: 4, StatCacheMaxSizeMb: 1},
			},
			MetricHandle:  mh,
			TraceHandle:   tracing.NewNoopTracer(),
			CacheClock:    clock,
			BucketName:    bucketName,
			BucketManager: &fakeBucketManagerWithMetrics{buckets: map[string]gcs.Bucket{bucketName: cached}},
		})
		require.NoError(t, err)
		server = wrappers.WithMonitoring(server, mh)

		objs := map[string][]byte{}
		for i := range 6 {
			objs[fmt.Sprintf("f-%d.txt", i)] = []byte("data")
		}
		require.NoError(t, storageutil.CreateObjects(ctx, uncached, objs))

		for i := range 6 {
			require.NoError(t, server.LookUpInode(ctx, &fuseops.LookUpInodeOp{
				Parent: fuseops.RootInodeID,
				Name:   fmt.Sprintf("f-%d.txt", i),
			}))
		}

		got := metadataCacheEvictBytes(ctx, t, reader)
		assert.Positive(t, got.posCap)
		assert.Zero(t, got.posInv)
	})
}
