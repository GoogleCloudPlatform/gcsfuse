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

	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/wrappers"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

const fileCacheIngestBytesCountMetric = "file_cache/ingest_bytes_count"

func readFileCacheIngestMetric(ctx context.Context, t *testing.T, reader *metric.ManualReader) int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	var val int64
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != fileCacheIngestBytesCountMetric {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			require.True(t, ok, "%s is a %T, not a Sum[int64]", fileCacheIngestBytesCountMetric, m.Data)
			require.True(t, sum.IsMonotonic, "%s must be a monotonic counter", fileCacheIngestBytesCountMetric)
			for _, dp := range sum.DataPoints {
				val += dp.Value
			}
		}
	}
	return val
}

func TestFileCacheIngest_EndToEnd(t *testing.T) {
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableFileCache = true
	bucket, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, false)
	server = wrappers.WithMonitoring(server, mh)

	// Starts at 0.
	assert.Zero(t, readFileCacheIngestMetric(ctx, t, reader))

	// First read admits the file into cache and increments ingest.
	content := strings.Repeat("file-cache-ingest-", 500)
	createWithContents(ctx, t, bucket, "ingest.txt", content)

	lookupOp := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "ingest.txt"}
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

	afterFirst := readFileCacheIngestMetric(ctx, t, reader)
	assert.GreaterOrEqual(t, afterFirst, int64(len(content)))

	// Cache hit must not add ingest.
	require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}))
	waitForMetricsProcessing()
	assert.Equal(t, afterFirst, readFileCacheIngestMetric(ctx, t, reader))

	// Re-creating after unlink and reading again increments ingest once more.
	require.NoError(t, server.ReleaseFileHandle(ctx, &fuseops.ReleaseFileHandleOp{Handle: openOp.Handle}))
	require.NoError(t, server.Unlink(ctx, &fuseops.UnlinkOp{Parent: fuseops.RootInodeID, Name: "ingest.txt"}))
	createWithContents(ctx, t, bucket, "ingest.txt", content)

	lookupOp2 := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "ingest.txt"}
	require.NoError(t, server.LookUpInode(ctx, lookupOp2))
	openOp2 := &fuseops.OpenFileOp{Inode: lookupOp2.Entry.Child}
	require.NoError(t, server.OpenFile(ctx, openOp2))
	require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
		Inode:  lookupOp2.Entry.Child,
		Handle: openOp2.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}))
	waitForMetricsProcessing()
	assert.Equal(t, 2*afterFirst, readFileCacheIngestMetric(ctx, t, reader))
}
