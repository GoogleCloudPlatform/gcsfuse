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

	"github.com/jacobsa/fuse"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

const metadataCacheIngestBytesCount = "metadata_cache/ingest_bytes_count"

func metadataCacheIngestBytes(ctx context.Context, t *testing.T, reader *metric.ManualReader) (positive, negative int64) {
	t.Helper()
	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &rm))
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != metadataCacheIngestBytesCount {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			require.True(t, ok, "%s is a %T, not a Sum[int64]", metadataCacheIngestBytesCount, m.Data)
			require.True(t, sum.IsMonotonic, "%s must be a monotonic counter", metadataCacheIngestBytesCount)
			for _, dp := range sum.DataPoints {
				status, _ := dp.Attributes.Value("entry_status")
				switch status.AsString() {
				case "positive":
					positive = dp.Value
				case "negative":
					negative = dp.Value
				default:
					t.Errorf("unexpected entry_status %q", status.AsString())
				}
			}
		}
	}
	return positive, negative
}

func TestMetadataCacheIngestBytesCount_EndToEndScenarios(t *testing.T) {
	ctx := context.Background()

	t.Run("Empty cache starts at zero", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)

		positive, negative := metadataCacheIngestBytes(ctx, t, env.reader)

		assert.Zero(t, positive)
		assert.Zero(t, negative)
	})

	t.Run("Lookup of nonexistent file ingests negative entries", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)

		_, err := env.lookUp(ctx, fuseops.RootInodeID, "nonexistent.txt")

		require.Equal(t, fuse.ENOENT, err)
		positive, negative := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Zero(t, positive)
		assert.Positive(t, negative)
	})

	t.Run("Lookup of existing file ingests positive entry and cache hit does not", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)
		env.putObject(ctx, t, "file.txt")

		_, err := env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		posAfterFirst, negAfterFirst := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Positive(t, posAfterFirst)

		// Second lookup hits cache; ingest must stay identical.
		_, err = env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		posAfterHit, negAfterHit := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Equal(t, posAfterFirst, posAfterHit)
		assert.Equal(t, negAfterFirst, negAfterHit)
	})

	t.Run("TTL expiration and re-lookup ingests again", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)
		env.putObject(ctx, t, "file.txt")

		_, err := env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		posFirst, _ := metadataCacheIngestBytes(ctx, t, env.reader)

		env.clock.AdvanceTime(env.ttl + time.Second)
		_, err = env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)

		posSecond, _ := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Equal(t, 2*posFirst, posSecond)
	})

	t.Run("Unlink ingests negative entries", func(t *testing.T) {
		env := newMetadataCacheTestEnv(ctx, t)
		env.putObject(ctx, t, "file.txt")
		_, err := env.lookUp(ctx, fuseops.RootInodeID, "file.txt")
		require.NoError(t, err)
		_, negBefore := metadataCacheIngestBytes(ctx, t, env.reader)

		err = env.server.Unlink(ctx, &fuseops.UnlinkOp{Parent: fuseops.RootInodeID, Name: "file.txt"})
		require.NoError(t, err)

		_, negAfter := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Greater(t, negAfter, negBefore)
	})
}

func TestMetadataCacheIngestBytesCount_HNSBucketScenarios(t *testing.T) {
	ctx := context.Background()

	t.Run("MkDir ingests a positive folder entry", func(t *testing.T) {
		env := newProductionLikeMetadataCacheFS(ctx, t, metadataCacheFSOptions{
			ttl: metadataCacheTTL, negativeTTL: metadataCacheTTL, hierarchical: true,
		})

		env.mkDir(ctx, t, fuseops.RootInodeID, "new_dir")

		positive, negative := metadataCacheIngestBytes(ctx, t, env.reader)
		assert.Positive(t, positive)
		assert.Zero(t, negative)
	})
}
