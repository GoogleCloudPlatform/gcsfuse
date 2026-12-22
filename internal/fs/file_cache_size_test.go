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

const fileCacheSizeMetric = "file_cache/size"

func readFileCacheSizeMetric(ctx context.Context, t *testing.T, reader *metric.ManualReader) int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	found := false
	var val int64
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != fileCacheSizeMetric {
				continue
			}
			found = true
			sum, ok := m.Data.(metricdata.Sum[int64])
			require.True(t, ok, "%s is a %T, not a Sum[int64]", fileCacheSizeMetric, m.Data)
			require.False(t, sum.IsMonotonic, "%s must be an up-down counter", fileCacheSizeMetric)
			for _, dp := range sum.DataPoints {
				val += dp.Value
			}
		}
	}
	require.True(t, found, "metric %s not found", fileCacheSizeMetric)
	return val
}

func TestFileCacheSize_EndToEnd(t *testing.T) {
	ctx := context.Background()
	params := defaultServerConfigParams()
	params.enableFileCache = true
	bucket, server, mh, reader := createTestFileSystemWithMetrics(ctx, t, params, false)
	server = wrappers.WithMonitoring(server, mh)

	// Starts at zero when cache is empty.
	assert.Zero(t, readFileCacheSizeMetric(ctx, t, reader))

	// Reading a file admits it into file cache and increases file_cache/size.
	content := strings.Repeat("file-cache-size-", 500)
	createWithContents(ctx, t, bucket, "cached.txt", content)

	lookupOp := &fuseops.LookUpInodeOp{Parent: fuseops.RootInodeID, Name: "cached.txt"}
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

	sizeAfterFirstRead := readFileCacheSizeMetric(ctx, t, reader)
	assert.GreaterOrEqual(t, sizeAfterFirstRead, int64(len(content)))

	// Cache hit must keep file_cache/size unchanged.
	require.NoError(t, server.ReadFile(ctx, &fuseops.ReadFileOp{
		Inode:  lookupOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Dst:    make([]byte, len(content)),
	}))
	waitForMetricsProcessing()
	assert.Equal(t, sizeAfterFirstRead, readFileCacheSizeMetric(ctx, t, reader))

	// Unlinking the file invalidates its cache entry and drops file_cache/size back to 0.
	require.NoError(t, server.Unlink(ctx, &fuseops.UnlinkOp{Parent: fuseops.RootInodeID, Name: "cached.txt"}))
	waitForMetricsProcessing()
	assert.Zero(t, readFileCacheSizeMetric(ctx, t, reader))
}
