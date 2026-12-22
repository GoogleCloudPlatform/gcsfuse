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

package file_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/data"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/file"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fileIngestRecorder struct {
	metrics.MetricHandle
	ingest int64
	calls  int
}

func newFileIngestRecorder() *fileIngestRecorder {
	return &fileIngestRecorder{MetricHandle: metrics.NewNoopMetrics()}
}

func (r *fileIngestRecorder) FileCacheIngestBytesCount(inc int64) {
	r.ingest += inc
	r.calls++
}

func makeFileInfo(name string, size uint64, offset uint64) data.FileInfo {
	return data.NewFileInfo(data.FileInfoKey{BucketName: "b", ObjectName: name}, 1, size, offset, false, nil, 1)
}

func makeKey(t *testing.T, name string) string {
	t.Helper()
	k, err := (data.FileInfoKey{BucketName: "b", ObjectName: name}).Key()
	require.NoError(t, err)
	return k
}

func presentFileCacheSize(c *lru.Cache, keys []string) int64 {
	var total int64
	for _, k := range keys {
		if v := c.LookUpWithoutChangingOrder(k); v != nil {
			total += int64(v.Size())
		}
	}
	return total
}

func TestFileInfoCacheMetrics_FileCacheIngestBytesCount(t *testing.T) {
	t.Run("insert and replace count new entry sizes; eviction, erase, swap, and zero-byte do not", func(t *testing.T) {
		r := newFileIngestRecorder()
		cache := lru.NewCache(1000, file.FileInfoCacheMetrics(r))

		_, err := cache.Insert(makeKey(t, "zero"), makeFileInfo("zero", 0, 0))
		require.NoError(t, err)
		assert.Zero(t, r.ingest)
		assert.Zero(t, r.calls)

		kA := makeKey(t, "a")
		_, err = cache.Insert(kA, makeFileInfo("a", 400, 0))
		require.NoError(t, err)
		assert.Equal(t, int64(400), r.ingest)

		// Download progress swap must not count as new ingest.
		require.NoError(t, cache.UpdateWithoutChangingOrder(kA, makeFileInfo("a", 400, 200)))
		assert.Equal(t, int64(400), r.ingest)

		// Replace counts the new entry size (+300).
		_, err = cache.Insert(kA, makeFileInfo("a", 300, 0))
		require.NoError(t, err)
		assert.Equal(t, int64(700), r.ingest)

		// Eviction of "a" does not decrement or add ingest; inserting "b" adds 800.
		_, err = cache.Insert(makeKey(t, "b"), makeFileInfo("b", 800, 0))
		require.NoError(t, err)
		assert.Equal(t, int64(1500), r.ingest)

		// Erase does not change ingest.
		cache.Erase(makeKey(t, "b"))
		assert.Equal(t, int64(1500), r.ingest)
	})

	t.Run("sparse growth via UpdateSize adds growth bytes to ingest", func(t *testing.T) {
		r := newFileIngestRecorder()
		cache := lru.NewCache(1<<20, file.FileInfoCacheMetrics(r))
		k := makeKey(t, "sparse")
		brm := data.NewByteRangeMap(100, 1000)

		_, err := cache.Insert(k, data.NewFileInfo(data.FileInfoKey{BucketName: "b", ObjectName: "sparse"}, 1, 1000, ^uint64(0), true, brm, 1))
		require.NoError(t, err)
		assert.Zero(t, r.ingest)

		added := brm.AddRange(0, 200)
		require.NoError(t, cache.UpdateSize(k, added))
		assert.Equal(t, int64(200), r.ingest)
	})

	t.Run("nil MetricHandle is safe", func(t *testing.T) {
		cache := lru.NewCache(1000, file.FileInfoCacheMetrics(nil))
		k := makeKey(t, "a")
		_, err := cache.Insert(k, makeFileInfo("a", 128, 0))
		require.NoError(t, err)
		assert.NotNil(t, cache.LookUp(k))
	})

	t.Run("randomized operations keep ingest >= current cached size", func(t *testing.T) {
		r := newFileIngestRecorder()
		cache := lru.NewCache(2000, file.FileInfoCacheMetrics(r))
		keys := make([]string, 15)
		for i := range keys {
			keys[i] = makeKey(t, fmt.Sprintf("f-%d", i))
		}
		rnd := rand.New(rand.NewSource(12))
		for i := range 2000 {
			idx := rnd.Intn(len(keys))
			k := keys[idx]
			name := fmt.Sprintf("f-%d", idx)
			switch rnd.Intn(4) {
			case 0, 1:
				_, err := cache.Insert(k, makeFileInfo(name, uint64(rnd.Intn(500)), 0))
				require.NoError(t, err)
			case 2:
				cache.Erase(k)
			case 3:
				if v := cache.LookUpWithoutChangingOrder(k); v != nil {
					fi := v.(data.FileInfo)
					fi.Offset = uint64(i)
					require.NoError(t, cache.UpdateWithoutChangingOrder(k, fi))
				}
			}
			require.GreaterOrEqual(t, r.ingest, presentFileCacheSize(cache, keys))
		}
	})
}
