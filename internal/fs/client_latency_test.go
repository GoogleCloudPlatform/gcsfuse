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
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/metadata"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/wrappers"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/monitor"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/caching"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/fuse/fuseutil"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type delayingReader struct {
	gcs.StorageReader
	delay time.Duration
}

func (r *delayingReader) Read(p []byte) (int, error) {
	if r.delay > 0 {
		time.Sleep(r.delay)
	}
	return r.StorageReader.Read(p)
}

type delayingBucket struct {
	gcs.Bucket
	statDelay time.Duration
	readDelay time.Duration
}

func (b *delayingBucket) StatObject(ctx context.Context, req *gcs.StatObjectRequest) (*gcs.MinObject, *gcs.ExtendedObjectAttributes, error) {
	if b.statDelay > 0 {
		time.Sleep(b.statDelay)
	}
	return b.Bucket.StatObject(ctx, req)
}

func (b *delayingBucket) GetFolder(ctx context.Context, req *gcs.GetFolderRequest) (*gcs.Folder, error) {
	if b.statDelay > 0 {
		time.Sleep(b.statDelay)
	}
	return b.Bucket.GetFolder(ctx, req)
}

func (b *delayingBucket) NewReaderWithReadHandle(ctx context.Context, req *gcs.ReadObjectRequest) (gcs.StorageReader, error) {
	rc, err := b.Bucket.NewReaderWithReadHandle(ctx, req)
	if err != nil || b.readDelay <= 0 {
		return rc, err
	}
	return &delayingReader{StorageReader: rc, delay: b.readDelay}, nil
}

type clientLatencyBucketManager struct {
	bucket  gcs.Bucket
	tempDir string
}

func (bm *clientLatencyBucketManager) SetUpBucket(context.Context, string, bool, metrics.MetricHandle) (gcsx.SyncerBucket, error) {
	return gcsx.NewSyncerBucket(0, 120, 10, bm.tempDir, gcsx.NewContentTypeBucket(bm.bucket), false), nil
}

func (bm *clientLatencyBucketManager) ShutDown() {}

// slowClientFS adds a small fixed client-side delay around LookUpInode so tests
// can verify client latency > 0 even when GCS waits are subtracted.
type slowClientFS struct {
	fuseutil.FileSystem
	clientWork time.Duration
}

func (s *slowClientFS) LookUpInode(ctx context.Context, op *fuseops.LookUpInodeOp) error {
	time.Sleep(s.clientWork)
	return s.FileSystem.LookUpInode(ctx, op)
}

func histogramSumAndCount(t *testing.T, ctx context.Context, reader *metric.ManualReader, metricName string, fsOp metrics.FsOp) (count uint64, sum int64) {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	attrs := attribute.NewSet(attribute.String("fs_op", string(fsOp)))
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != metricName {
				continue
			}
			hist, ok := m.Data.(metricdata.Histogram[int64])
			require.True(t, ok, "metric %s has type %T, want Histogram[int64]", metricName, m.Data)
			for _, dp := range hist.DataPoints {
				if dp.Attributes.Equals(&attrs) {
					return dp.Count, dp.Sum
				}
			}
		}
	}
	require.Failf(t, "histogram datapoint not found", "%s with fs_op=%s", metricName, fsOp)
	return 0, 0
}

func newClientLatencyTestEnv(t *testing.T, hierarchical bool, statDelay, readDelay time.Duration, enableStatCache bool) (gcs.Bucket, fuseutil.FileSystem, metrics.MetricHandle, *metric.ManualReader) {
	t.Helper()
	ctx := context.Background()
	origProvider := otel.GetMeterProvider()
	t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
	require.NoError(t, err)

	rawBucket := fake.NewFakeBucket(timeutil.RealClock(), "test-bucket", gcs.BucketType{Hierarchical: hierarchical})
	outerBucket := monitor.NewMonitoringBucket(&delayingBucket{
		Bucket:    rawBucket,
		statDelay: statDelay,
		readDelay: readDelay,
	}, mh)

	if enableStatCache {
		lruCache := lru.NewCache(1024 * 1024)
		statView := metadata.NewStatCacheBucketView(lruCache, "")
		outerBucket = caching.NewFastStatBucket(
			time.Minute,
			statView,
			timeutil.RealClock(),
			outerBucket,
			time.Minute,
			true,
			false,
			false,
		)
	}

	serverCfg := &fs.ServerConfig{
		NewConfig: &cfg.Config{
			EnableNewReader:            true,
			EnableTypeCacheDeprecation: true,
			MetadataCache: cfg.MetadataCacheConfig{
				TtlSecs: 60,
			},
		},
		MetricHandle: mh,
		TraceHandle:  tracing.NewNoopTracer(),
		CacheClock:   &timeutil.SimulatedClock{},
		BucketName:   "test-bucket",
		BucketManager: &clientLatencyBucketManager{
			bucket:  outerBucket,
			tempDir: t.TempDir(),
		},
	}

	server, err := fs.NewFileSystem(ctx, serverCfg)
	require.NoError(t, err)
	return rawBucket, server, mh, reader
}

func TestOpsClientLatencies_EndToEnd(t *testing.T) {
	ctx := context.Background()

	t.Run("flat lookup detaches parallel stats so client latency stays positive and excludes GCS wait", func(t *testing.T) {
		rawBucket, server, mh, reader := newClientLatencyTestEnv(t, false, 30*time.Millisecond, 0, false)
		createWithContents(ctx, t, rawBucket, "file.txt", "hello")
		wrapped := wrappers.WithMonitoring(&slowClientFS{FileSystem: server, clientWork: 10 * time.Millisecond}, mh)

		err := wrapped.LookUpInode(ctx, &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "file.txt"})
		require.NoError(t, err)
		waitForMetricsProcessing()

		totalCount, totalSum := histogramSumAndCount(t, ctx, reader, "fs/ops_latency", metrics.FsOpLookUpInodeAttr)
		clientCount, clientSum := histogramSumAndCount(t, ctx, reader, "fs/ops_client_latencies", metrics.FsOpLookUpInodeAttr)
		assert.Equal(t, uint64(1), totalCount)
		assert.Equal(t, uint64(1), clientCount)
		// GCS stat took ~30ms; client work took ~10ms. If Detach were missing,
		// two parallel 30ms StatObjects would subtract 60ms and clamp client latency to 0.
		assert.GreaterOrEqual(t, totalSum, int64(35_000))
		assert.GreaterOrEqual(t, clientSum, int64(5_000))
		assert.Less(t, clientSum, totalSum-15_000)
	})

	t.Run("HNS lookup race excludes GCS wait", func(t *testing.T) {
		rawBucket, server, mh, reader := newClientLatencyTestEnv(t, true, 30*time.Millisecond, 0, false)
		createWithContents(ctx, t, rawBucket, "hns_file.txt", "hello")
		wrapped := wrappers.WithMonitoring(&slowClientFS{FileSystem: server, clientWork: 10 * time.Millisecond}, mh)

		err := wrapped.LookUpInode(ctx, &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "hns_file.txt"})
		require.NoError(t, err)
		waitForMetricsProcessing()

		_, totalSum := histogramSumAndCount(t, ctx, reader, "fs/ops_latency", metrics.FsOpLookUpInodeAttr)
		_, clientSum := histogramSumAndCount(t, ctx, reader, "fs/ops_client_latencies", metrics.FsOpLookUpInodeAttr)
		assert.GreaterOrEqual(t, clientSum, int64(5_000))
		assert.Less(t, clientSum, totalSum-15_000)
	})

	t.Run("warm cache hit equals total latency", func(t *testing.T) {
		rawBucket, server, mh, reader := newClientLatencyTestEnv(t, false, 30*time.Millisecond, 0, true)
		createWithContents(ctx, t, rawBucket, "cached.txt", "hello")
		wrapped := wrappers.WithMonitoring(server, mh)

		// First lookup populates cache.
		require.NoError(t, wrapped.LookUpInode(ctx, &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "cached.txt"}))
		waitForMetricsProcessing()
		_, totalAfterMiss := histogramSumAndCount(t, ctx, reader, "fs/ops_latency", metrics.FsOpLookUpInodeAttr)
		_, clientAfterMiss := histogramSumAndCount(t, ctx, reader, "fs/ops_client_latencies", metrics.FsOpLookUpInodeAttr)

		// Second lookup hits stat cache (no GCS calls).
		require.NoError(t, wrapped.LookUpInode(ctx, &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "cached.txt"}))
		waitForMetricsProcessing()
		totalCount, totalAfterHit := histogramSumAndCount(t, ctx, reader, "fs/ops_latency", metrics.FsOpLookUpInodeAttr)
		clientCount, clientAfterHit := histogramSumAndCount(t, ctx, reader, "fs/ops_client_latencies", metrics.FsOpLookUpInodeAttr)
		assert.Equal(t, uint64(2), totalCount)
		assert.Equal(t, uint64(2), clientCount)
		assert.Equal(t, totalAfterHit-totalAfterMiss, clientAfterHit-clientAfterMiss)
	})

	t.Run("ReadFile via RangeReader excludes reader wait", func(t *testing.T) {
		rawBucket, server, mh, reader := newClientLatencyTestEnv(t, false, 0, 35*time.Millisecond, false)
		content := "hello range reader"
		createWithContents(ctx, t, rawBucket, "read.txt", content)
		wrapped := wrappers.WithMonitoring(server, mh)

		lookupOp := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "read.txt"}
		require.NoError(t, wrapped.LookUpInode(ctx, lookupOp))
		openOp := &fuseops.OpenFileOp{Inode: lookupOp.Entry.Child}
		require.NoError(t, wrapped.OpenFile(ctx, openOp))
		readOp := &fuseops.ReadFileOp{
			Inode:  lookupOp.Entry.Child,
			Handle: openOp.Handle,
			Offset: 0,
			Dst:    make([]byte, len(content)),
		}
		require.NoError(t, wrapped.ReadFile(ctx, readOp))
		waitForMetricsProcessing()

		_, totalSum := histogramSumAndCount(t, ctx, reader, "fs/ops_latency", metrics.FsOpReadFileAttr)
		_, clientSum := histogramSumAndCount(t, ctx, reader, "fs/ops_client_latencies", metrics.FsOpReadFileAttr)
		assert.GreaterOrEqual(t, totalSum, int64(30_000))
		assert.Less(t, clientSum, totalSum-20_000)
	})
}
