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
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/monitor"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/streamingwrites"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"golang.org/x/sync/semaphore"
)

func TestGcsUploadBytesCount_EndToEnd(t *testing.T) {
	ctx := context.Background()

	t.Run("staged write counts uploaded bytes on sync", func(t *testing.T) {
		params := defaultServerConfigParams()
		params.enableStreamingWrites = false
		_, server, _, reader := createTestFileSystemWithMetrics(ctx, t, params, false)

		createOp := &fuseops.CreateFileOp{Parent: fuseops.RootInodeID, Name: "staged.txt", Mode: 0644}
		require.NoError(t, server.CreateFile(ctx, createOp))

		payload := []byte(strings.Repeat("staged-data-", 100))
		require.NoError(t, server.WriteFile(ctx, &fuseops.WriteFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
			Offset: 0,
			Data:   payload,
		}))
		waitForMetricsProcessing()
		// Before Sync/Flush, staged bytes are only on local disk.
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/upload_bytes_count", attribute.NewSet(), int64(0))

		require.NoError(t, server.SyncFile(ctx, &fuseops.SyncFileOp{Inode: createOp.Entry.Child, Handle: createOp.Handle}))
		waitForMetricsProcessing()
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/upload_bytes_count", attribute.NewSet(), int64(len(payload)))
	})

	t.Run("streaming write on regional bucket counts uploaded bytes", func(t *testing.T) {
		params := defaultServerConfigParams()
		params.enableStreamingWrites = true
		_, server, _, reader := createTestFileSystemWithMetrics(ctx, t, params, false)

		createOp := &fuseops.CreateFileOp{Parent: fuseops.RootInodeID, Name: "streaming.txt", Mode: 0644}
		require.NoError(t, server.CreateFile(ctx, createOp))

		payload := []byte(strings.Repeat("streaming-data-", 200))
		require.NoError(t, server.WriteFile(ctx, &fuseops.WriteFileOp{
			Inode:  createOp.Entry.Child,
			Handle: createOp.Handle,
			Offset: 0,
			Data:   payload,
		}))
		require.NoError(t, server.FlushFile(ctx, &fuseops.FlushFileOp{Inode: createOp.Entry.Child, Handle: createOp.Handle}))
		waitForMetricsProcessing()
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/upload_bytes_count", attribute.NewSet(), int64(len(payload)))
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "FinalizeUpload")),
			int64(1))
	})

	t.Run("streaming write on zonal bucket counts uploaded bytes", func(t *testing.T) {
		origProvider := otel.GetMeterProvider()
		t.Cleanup(func() { otel.SetMeterProvider(origProvider) })
		reader := metric.NewManualReader()
		provider := metric.NewMeterProvider(metric.WithReader(reader))
		otel.SetMeterProvider(provider)

		mh, err := metrics.NewOTelMetrics(ctx, 1, 100)
		require.NoError(t, err)
		rawBucket := fake.NewFakeBucket(timeutil.RealClock(), "zonal-bucket", gcs.BucketType{Zonal: true})
		initial := "initial-"
		obj, err := storageutil.CreateObject(ctx, rawBucket, "zonal.txt", []byte(initial))
		require.NoError(t, err)

		monitoredBucket := monitor.NewMonitoringBucket(rawBucket, mh)
		wh, err := streamingwrites.NewWriteHandler(&streamingwrites.CreateWriteHandlerRequest{
			Object:             obj,
			ObjectName:         "zonal.txt",
			Bucket:             monitoredBucket,
			BlockSize:          1 << 20,
			MaxBlocksPerFile:   10,
			GlobalMaxBlocksSem: semaphore.NewWeighted(10),
			TraceHandle:        tracing.NewNoopTracer(),
		})
		require.NoError(t, err)

		payload := []byte(strings.Repeat("zonal-data-", 150))
		require.NoError(t, wh.Write(ctx, payload, int64(len(initial))))
		minObj, err := wh.Sync(ctx)
		require.NoError(t, err)
		require.Equal(t, uint64(len(initial)+len(payload)), minObj.Size)

		waitForMetricsProcessing()
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/upload_bytes_count", attribute.NewSet(), int64(len(payload)))
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "CreateAppendableObjectWriter")),
			int64(1))
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/request_count",
			attribute.NewSet(attribute.String("gcs_method", "FlushPendingWrites")),
			int64(1))
	})

	t.Run("reads and metadata ops do not increment gcs/upload_bytes_count", func(t *testing.T) {
		params := defaultServerConfigParams()
		bucket, server, _, reader := createTestFileSystemWithMonitoredBucket(ctx, t, params)
		content := "readonly content"
		createWithContents(ctx, t, bucket, "readonly.txt", content)

		lookupOp := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "readonly.txt"}
		require.NoError(t, server.LookUpInode(ctx, lookupOp))
		openOp := &fuseops.OpenFileOp{Inode: lookupOp.Entry.Child}
		require.NoError(t, server.OpenFile(ctx, openOp))
		require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
			Inode:  lookupOp.Entry.Child,
			Handle: openOp.Handle,
			Offset: 0,
			Dst:    make([]byte, len(content)),
		}))
		waitForMetricsProcessing()
		metrics.VerifyCounterMetric(t, ctx, reader, "gcs/upload_bytes_count", attribute.NewSet(), int64(0))
	})
}
