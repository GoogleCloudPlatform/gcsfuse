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
	"errors"
	"fmt"
	"os"
	"syscall"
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
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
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
	"google.golang.org/api/googleapi"
)

type fakeBucketManagerWithMetrics struct {
	buckets map[string]gcs.Bucket
}

func (bm *fakeBucketManagerWithMetrics) SetUpBucket(
	ctx context.Context,
	name string,
	isMultibucketMount bool,
	mh metrics.MetricHandle) (sb gcsx.SyncerBucket, err error) {
	bucket, ok := bm.buckets[name]
	if !ok {
		err = fmt.Errorf("Bucket %q does not exist", name)
		return sb, err
	}

	// Wrap bucket with monitor.NewMonitoringBucket to enable GCS metrics.
	sb = gcsx.NewSyncerBucket(
		/*appendThreshold=*/ 0,
		/*chunkRetryDeadlineSecs=*/ 120,
		/*chunkTransferTimeoutSecs=*/ 10,
		".gcsfuse_tmp/",
		gcsx.NewContentTypeBucket(monitor.NewMonitoringBucket(bucket, mh)),
		false,
	)
	return sb, err
}

func (bm *fakeBucketManagerWithMetrics) ShutDown() {}

func createTestFileSystemWithMonitoredBucket(ctx context.Context, t *testing.T, params *serverConfigParams) (gcs.Bucket, fuseutil.FileSystem, metrics.MetricHandle, *metric.ManualReader) {
	t.Helper()
	origProvider := otel.GetMeterProvider()
	t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)

	mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
	require.NoError(t, err, "metrics.NewOTelMetrics")
	bucketName := "test-bucket"
	bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, gcs.BucketType{Hierarchical: false})
	serverCfg := &fs.ServerConfig{
		NewConfig: &cfg.Config{
			Write: cfg.WriteConfig{
				GlobalMaxBlocks: 1,
			},
			Read: cfg.ReadConfig{
				EnableBufferedRead: params.enableBufferedRead,
				GlobalMaxBlocks:    1,
				BlockSizeMb:        1,
				MaxBlocksPerHandle: 10,
			},
			EnableNewReader: true, // Not much use testing the case where it's false
		},
		MetricHandle: mh,
		TraceHandle:  tracing.NewNoopTracer(),
		CacheClock:   &timeutil.SimulatedClock{},
		BucketName:   bucketName,
		BucketManager: &fakeBucketManagerWithMetrics{
			buckets: map[string]gcs.Bucket{
				bucketName: bucket,
			},
		},
		SequentialReadSizeMb: 200,
	}

	if params.enableFileCache || params.enableSparseFileCache {
		cacheDir := t.TempDir()
		t.Cleanup(func() {
			os.RemoveAll(cacheDir)
		})
		serverCfg.NewConfig.CacheDir = cfg.ResolvedPath(cacheDir)
		serverCfg.NewConfig.FileCache = cfg.FileCacheConfig{
			MaxSizeMb:                              100,
			CacheFileForRangeRead:                  true,
			ExperimentalEnableChunkCache:           params.enableSparseFileCache,
			DownloadChunkSizeMb:                    1, // 1MB chunks for testing
			EnableParallelDownloads:                params.enableParallelDownloads,
			ExperimentalParallelDownloadsDefaultOn: params.enableParallelDownloadsBlocking,
			ParallelDownloadsPerFile:               16,
		}
	}

	server, err := fs.NewFileSystem(ctx, serverCfg)
	require.NoError(t, err, "NewFileSystem")
	return bucket, server, mh, reader
}

// TestGCSMetrics_RequestCount_StatObject validates the "gcs/request_count" metric for StatObject calls.
//
// Expected Behavior:
//   - LookUpInode invokes StatObject 2 times in this test scenario:
//     1. Lookup Directory: Check if the object is a directory.
//     2. Lookup File: Check if the object itself exists.
//   - GetInodeAttributes invokes StatObject 1 time to refresh attributes.
//   - Therefore, we verify that "gcs/request_count" with "gcs_method=StatObject" is recorded as 3.
func TestGCSMetrics_RequestCount_StatObject(t *testing.T) {
	ctx := context.Background()
	bucket, server, _, reader := createTestFileSystemWithMonitoredBucket(ctx, t, defaultServerConfigParams())
	fileName := "test.txt"
	createWithContents(ctx, t, bucket, fileName, "test")
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}

	err := server.LookUpInode(ctx, lookupOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "StatObject")),
		2)

	// Trigger another StatObject via GetInodeAttributes to verify stat count increments.
	err = server.GetInodeAttributes(ctx, &fuseops.GetInodeAttributesOp{Inode: lookupOp.Entry.Child})
	require.NoError(t, err)
	waitForMetricsProcessing()

	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "StatObject")),
		3) // Previously 2, now incremented by 1
}

// TestGCSMetrics_RequestCount_CreateObject validates the "gcs/request_count" metric for CreateObject calls.
//
// Expected Behavior:
//   - CreateFile alone creates a file handle and potentially a temporary object in the GCS bucket.
//   - The actual upload (CreateObject GCS call) happens when the file is synced or closed.
//   - We verify that "gcs/request_count" with "gcs_method=CreateObject" is incremented by 1 after the SyncFile operation.
func TestGCSMetrics_RequestCount_CreateObject(t *testing.T) {
	ctx := context.Background()
	_, server, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, defaultServerConfigParams())
	server = wrappers.WithMonitoring(server, mh)
	fileName := "new_file.txt"

	// CreateFile -> CreateObject
	createOp := &fuseops.CreateFileOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
		Mode:   0644,
	}
	err := server.CreateFile(ctx, createOp)
	require.NoError(t, err)
	// Sync or Close to trigger upload to GCS
	syncOp := &fuseops.SyncFileOp{
		Inode:  createOp.Entry.Child,
		Handle: createOp.Handle,
	}
	err = server.SyncFile(ctx, syncOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "CreateObject")),
		1)
}

// TestGCSMetrics_RequestCount_CreateFile_ZonalBucket validates the GCS API calls made during
// CreateFile on a zonal (rapid) bucket with streaming writes enabled and metadata cache disabled.
//
// Expected Behavior:
//   - CreateFile initializes a local file inode and buffered write handler without syncing to GCS
//     (stub creation is deferred until the first write/truncate/sync/flush).
//   - Fetching attributes for the newly created inode skips the clobbered check, so 0 GCS API calls
//     are made during CreateFile and no object exists on GCS yet.
func TestGCSMetrics_RequestCount_CreateFile_ZonalBucket(t *testing.T) {
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableStreamingWrites = true
	bucket, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, true)
	server = wrappers.WithMonitoring(server, mh)

	fileName := "new_zonal_file.txt"
	createOp := &fuseops.CreateFileOp{
		Parent:    fuseops.RootInodeID,
		Name:      fileName,
		Mode:      0644,
		OpenFlags: syscall.O_WRONLY | syscall.O_CREAT | syscall.O_TRUNC,
	}
	err := server.CreateFile(ctx, createOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	// Verify 0 GCS API calls are made across all methods during CreateFile.
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(), 0, metrics.Subset())

	// Verify no object stub was created on GCS yet.
	_, _, err = bucket.StatObject(ctx, &gcs.StatObjectRequest{Name: fileName})
	var notFoundErr *gcs.NotFoundError
	assert.True(t, errors.As(err, &notFoundErr), "expected object not found on GCS after CreateFile, got: %v", err)
}

// TestGCSMetrics_RequestCount_DeferredSync_ZonalBucket validates that after CreateFile on a
// zonal (rapid) bucket, the deferred stub sync is triggered once on the first write or truncate
// and is not repeated on subsequent writes.
func TestGCSMetrics_RequestCount_DeferredSync_ZonalBucket(t *testing.T) {
	newZonalFS := func(t *testing.T) (context.Context, gcs.Bucket, fuseutil.FileSystem, *metric.ManualReader) {
		t.Helper()
		ctx := context.Background()
		params := defaultServerConfigParams()
		params.enableStreamingWrites = true
		bucket, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, true)
		server = wrappers.WithMonitoring(server, mh)
		return ctx, bucket, server, reader
	}

	t.Run("WriteFile", func(t *testing.T) {
		ctx, bucket, server, reader := newZonalFS(t)
		fileName := "deferred_write.txt"

		createOp := &fuseops.CreateFileOp{
			Parent:    fuseops.RootInodeID,
			Name:      fileName,
			Mode:      0644,
			OpenFlags: syscall.O_WRONLY | syscall.O_CREAT | syscall.O_TRUNC,
		}
		require.NoError(t, server.CreateFile(ctx, createOp))

		// First WriteFile triggers deferred sync (CreateObjectChunkWriter + FlushPendingWrites).
		require.NoError(t, server.WriteFile(ctx, &fuseops.WriteFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
			Offset: 0,
			Data:   []byte("hello"),
		}))
		waitForMetricsProcessing()

		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(), 2, metrics.Subset())
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "CreateObjectChunkWriter")), 1)
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "FlushPendingWrites")), 1)

		// Second WriteFile must not re-trigger sync since the inode is no longer local.
		require.NoError(t, server.WriteFile(ctx, &fuseops.WriteFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
			Offset: 5,
			Data:   []byte(" world"),
		}))
		waitForMetricsProcessing()

		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(), 2, metrics.Subset())

		// FlushFile finalizes and persists all written bytes.
		require.NoError(t, server.FlushFile(ctx, &fuseops.FlushFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
		}))
		content, err := storageutil.ReadObject(ctx, bucket, fileName)
		require.NoError(t, err)
		assert.Equal(t, "hello world", string(content))
	})

	t.Run("Truncate", func(t *testing.T) {
		ctx, bucket, server, reader := newZonalFS(t)
		fileName := "deferred_truncate.txt"

		createOp := &fuseops.CreateFileOp{
			Parent:    fuseops.RootInodeID,
			Name:      fileName,
			Mode:      0644,
			OpenFlags: syscall.O_WRONLY | syscall.O_CREAT | syscall.O_TRUNC,
		}
		require.NoError(t, server.CreateFile(ctx, createOp))

		// Truncating before any write triggers deferred sync.
		newSize := uint64(10)
		require.NoError(t, server.SetInodeAttributes(ctx, &fuseops.SetInodeAttributesOp{
			Inode: createOp.Entry.Child,
			Size:  &newSize,
		}))
		waitForMetricsProcessing()

		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "CreateObjectChunkWriter")), 1)
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "FlushPendingWrites")), 1)

		require.NoError(t, server.FlushFile(ctx, &fuseops.FlushFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
		}))
		content, err := storageutil.ReadObject(ctx, bucket, fileName)
		require.NoError(t, err)
		assert.Len(t, content, int(newSize))
	})
}

// TestGCSMetrics_RequestCount_CreateFile_RegionalBucket validates the GCS API calls made during
// CreateFile on a regional bucket with streaming writes enabled and metadata cache disabled.
//
// Expected Behavior:
//   - CreateFile initializes a local file inode and buffered write handler without uploading to GCS.
//   - Fetching attributes for the newly created inode skips the clobbered check, so 0 GCS API calls
//     are made during CreateFile.
func TestGCSMetrics_RequestCount_CreateFile_RegionalBucket(t *testing.T) {
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableStreamingWrites = true
	_, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, false)
	server = wrappers.WithMonitoring(server, mh)

	createOp := &fuseops.CreateFileOp{
		Parent: fuseops.RootInodeID,
		Name:   "new_regional_file.txt",
		Mode:   0644,
	}
	err := server.CreateFile(ctx, createOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	// Verify 0 GCS API calls are made across all methods.
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(), 0, metrics.Subset())
}

// TestGCSMetrics_RequestLatencies validates the "gcs/request_latencies" histogram metric.
//
// Expected Behavior:
//   - Similar to TestGCSMetrics_RequestCount_StatObject, this operation triggers 2 StatObject calls.
//   - We verify that the "gcs/request_latencies" histogram with "gcs_method=StatObject" has recorded 2 events.
//   - This test ensures that latency tracking is active for GCS requests.
func TestGCSMetrics_RequestLatencies(t *testing.T) {
	ctx := context.Background()
	bucket, server, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, defaultServerConfigParams())
	server = wrappers.WithMonitoring(server, mh)
	fileName := "test.txt"
	createWithContents(ctx, t, bucket, fileName, "test")
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}

	err := server.LookUpInode(ctx, lookupOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	metrics.VerifyHistogramMetric(t, ctx, reader, "gcs/request_latencies",
		attribute.NewSet(attribute.String("gcs_method", "StatObject")),
		2)
}

// TestGCSMetrics_DownloadBytesCount_Explicit validates the "gcs/download_bytes_count" metric.
//
// Expected Behavior:
//   - With buffered reading enabled, the file content is downloaded from GCS.
//   - The length of the downloaded content (len("1234567890") = 10 bytes) should be recorded.
//   - We verify that "gcs/download_bytes_count" with "read_type=Buffered" equals the file size.
//   - This confirms that payload bytes from GCS response bodies are correctly counted.
func TestGCSMetrics_DownloadBytesCount_Explicit(t *testing.T) {
	// Explicitly test gcs/download_bytes_count using monitored bucket.
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableBufferedRead = true
	bucket, server, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, params)
	server = wrappers.WithMonitoring(server, mh)
	fileName := "test.txt"
	content := "1234567890"
	createWithContents(ctx, t, bucket, fileName, content)
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}
	err := server.LookUpInode(ctx, lookupOp)
	require.NoError(t, err)
	openOp := &fuseops.OpenFileOp{
		Inode: lookupOp.Entry.Child,
	}
	err = server.OpenFile(ctx, openOp)
	require.NoError(t, err)

	readOp := &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}

	err = server.ReadFile(ctx, readOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/download_bytes_count",
		attribute.NewSet(attribute.String("read_type", string(metrics.ReadTypeBufferedAttr))),
		int64(len(content)))
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_bytes_count",
		attribute.NewSet(),
		int64(len(content)))
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "opened")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "closed")),
		1)
}

// TestGCSMetrics_With_FileCache validates GCS metrics behavior when file cache is enabled.
//
// Expected Behavior:
// 1. First Read (Cache Miss):
//   - The file content is not in cache, so it must be downloaded from GCS.
//   - File cache always uses "Sequential" read type for downloading.
//   - "gcs/download_bytes_count" with "read_type=Sequential" should equal the file size.
//
// 2. Second Read (Cache Hit):
//   - The file content is served from the local file cache.
//   - No further GCS downloads should occur.
//   - The "gcs/download_bytes_count" metric should remain unchanged.
func TestGCSMetrics_WithFileCache(t *testing.T) {
	// TestGCSMetrics_WithFileCache verifies metrics when reading a file with file cache enabled.
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableFileCache = true
	bucket, server, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, params)
	server = wrappers.WithMonitoring(server, mh)
	fileName := "file_cache_miss.txt"
	content := "file_cache_content"
	createWithContents(ctx, t, bucket, fileName, content)
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}

	err := server.LookUpInode(ctx, lookupOp)
	require.NoError(t, err)
	openOp := &fuseops.OpenFileOp{
		Inode: lookupOp.Entry.Child,
	}
	err = server.OpenFile(ctx, openOp)
	require.NoError(t, err)
	readOp := &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}
	err = server.ReadFile(ctx, readOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	// Expect download bytes from GCS
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/download_bytes_count",
		attribute.NewSet(attribute.String("read_type", "Sequential")), // File cache uses sequential read
		int64(len(content)))
	// gcs/read_count - Sequential
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_count",
		attribute.NewSet(attribute.String("read_type", "Sequential")),
		1)
	// gcs/reader_count - opened
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "opened")),
		1)
	// gcs/reader_count - closed
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "closed")),
		1)
	// gcs/read_bytes_count - 0 attributes
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_bytes_count",
		attribute.NewSet(),
		int64(len(content)))

	// Second Read - Should hit cache
	readOp2 := &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}
	err = server.ReadFile(ctx, readOp2)
	require.NoError(t, err)
	waitForMetricsProcessing()

	// Count should still be the same (no new GCS downloads)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/download_bytes_count",
		attribute.NewSet(attribute.String("read_type", "Sequential")),
		int64(len(content)))
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_count",
		attribute.NewSet(attribute.String("read_type", "Sequential")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "opened")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/reader_count",
		attribute.NewSet(attribute.String("io_method", "closed")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_bytes_count",
		attribute.NewSet(),
		int64(len(content)))
}

// TestGCSMetrics_ParallelDownloads validates GCS metrics when parallel downloads are enabled.
//
// Expected Behavior:
//   - With parallel downloads enabled, large files are downloaded in chunks in parallel.
//   - We verify that "gcs/download_bytes_count" matches the file size.
//   - We verify that "gcs/read_count" reflects the number of chunks downloaded (since each chunk triggers a GCS read).
func TestGCSMetrics_ParallelDownloads(t *testing.T) {
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableFileCache = true
	params.enableParallelDownloads = true
	// Enable blocking for parallel downloads to prevent fallback to GCS.
	// Without this, the read operation might not wait for the async download to complete,
	// triggering a redundant sequential GCS read and doubling the read metrics.
	params.enableParallelDownloadsBlocking = true
	bucket, server, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, params)
	server = wrappers.WithMonitoring(server, mh)
	// Create a file larger than the chunk size (1MB) to trigger parallel downloads.
	// 5MB file, 1MB chunks -> 5 chunks.
	fileSize := 5 * 1024 * 1024
	fileName := "parallel_download.txt"
	content := string(make([]byte, fileSize))
	createWithContents(ctx, t, bucket, fileName, content)
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}
	err := server.LookUpInode(ctx, lookupOp)
	require.NoError(t, err)

	openOp := &fuseops.OpenFileOp{
		Inode: lookupOp.Entry.Child,
	}
	err = server.OpenFile(ctx, openOp)
	require.NoError(t, err)
	readOp := &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, fileSize),
	}
	err = server.ReadFile(ctx, readOp)
	require.NoError(t, err)
	waitForMetricsProcessing()

	// Verify download bytes count
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/download_bytes_count",
		attribute.NewSet(attribute.String("read_type", "Parallel")),
		int64(fileSize))
	// Verify read count.
	// With parallel downloads and 1MB chunks, a 5MB file should trigger 5 GCS reads (one per chunk).
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_count",
		attribute.NewSet(attribute.String("read_type", "Parallel")),
		5)
	// Verify request count for NewReader (which corresponds to GetObject requests).
	// Parallel downloads trigger multiple NewReader calls (one per chunk).
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "NewReader")),
		5)
	// Verify read bytes count
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/read_bytes_count",
		attribute.NewSet(),
		int64(fileSize))
}

// TestGCSMetrics_RetryCount validates the "gcs/retry_count" metric.
func TestGCSMetrics_RetryCount(t *testing.T) {
	ctx := context.Background()
	_, _, mh, reader := createTestFileSystemWithMonitoredBucket(ctx, t, defaultServerConfigParams())

	// Simulate a retryable error (e.g. 429)
	var err error = &googleapi.Error{Code: 429}
	shouldRetry := storageutil.ShouldRetryWithMonitoringAndRetryContext(ctx, err, nil, mh)
	require.True(t, shouldRetry)

	waitForMetricsProcessing()

	// Verify gcs/retry_count with retry_error_category="OTHER_ERRORS"
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/retry_count",
		attribute.NewSet(attribute.String("retry_error_category", "OTHER_ERRORS")),
		1)

	// Simulate a DeadlineExceeded error (Stalled Read)
	err = context.DeadlineExceeded
	shouldRetry = storageutil.ShouldRetryWithMonitoringAndRetryContext(ctx, err, nil, mh)
	require.True(t, shouldRetry)

	waitForMetricsProcessing()

	// Verify gcs/retry_count with retry_error_category="STALLED_READ_REQUEST"
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/retry_count",
		attribute.NewSet(attribute.String("retry_error_category", "STALLED_READ_REQUEST")),
		1)
}

type fakeBucketManagerForShortCircuit struct {
	bucket  gcs.Bucket
	tempDir string
}

func (bm *fakeBucketManagerForShortCircuit) SetUpBucket(ctx context.Context, name string, _ bool, _ metrics.MetricHandle) (gcsx.SyncerBucket, error) {
	return gcsx.NewSyncerBucket(0, 120, 10, bm.tempDir, gcsx.NewContentTypeBucket(bm.bucket), false), nil
}
func (bm *fakeBucketManagerForShortCircuit) ShutDown() {}

// TestGCSMetrics_RequestCount_NegativeCachingShortCircuit validates that when negative entry caching is enabled,
// repeated lookups for non-existent files short-circuit in memory and do not emit redundant backend GCS requests.
func TestGCSMetrics_RequestCount_NegativeCachingShortCircuit(t *testing.T) {
	ctx := context.Background()
	origProvider := otel.GetMeterProvider()
	t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	otel.SetMeterProvider(provider)
	mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
	require.NoError(t, err, "metrics.NewOTelMetrics")
	bucketName := "test-bucket"
	rawBucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, gcs.BucketType{Hierarchical: false})
	monitoringInnerBucket := monitor.NewMonitoringBucket(rawBucket, mh)
	lruCache := lru.NewCache(1024 * 1024)
	statCacheView := metadata.NewStatCacheBucketView(lruCache, "")
	cachedOuterBucket := caching.NewFastStatBucket(
		time.Minute,
		statCacheView,
		timeutil.RealClock(),
		monitoringInnerBucket,
		time.Minute,
		true, // isTypeCacheDeprecated
		true, // implicitDir
		false,
	)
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
		BucketName:   bucketName,
		BucketManager: &fakeBucketManagerForShortCircuit{
			bucket:  cachedOuterBucket,
			tempDir: t.TempDir(),
		},
		ImplicitDirectories: true,
	}
	server, err := fs.NewFileSystem(ctx, serverCfg)
	require.NoError(t, err, "NewFileSystem")
	lookupOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   "missing_file",
	}

	// First Lookup - Cache Miss
	_ = server.LookUpInode(ctx, lookupOp)
	waitForMetricsProcessing()

	// Probing a missing file checks file (StatObject) and then implicit dir (ListObjects)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "StatObject")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "ListObjects")),
		1)

	// Second Lookup - Negative Cache Hit
	_ = server.LookUpInode(ctx, lookupOp)
	waitForMetricsProcessing()

	// StatObject is short-circuited (remains 1), and ListObjects is also short-circuited (remains 1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "StatObject")),
		1)
	metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
		attribute.NewSet(attribute.String("gcs_method", "ListObjects")),
		1)
}
