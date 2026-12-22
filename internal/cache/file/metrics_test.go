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

type fileEvictRecorder struct {
	metrics.MetricHandle
	capacity     int64
	invalidation int64
	other        int64
	calls        int
}

func newFileEvictRecorder() *fileEvictRecorder {
	return &fileEvictRecorder{MetricHandle: metrics.NewNoopMetrics()}
}

func (r *fileEvictRecorder) FileCacheEvictBytesCount(inc int64, evictReason metrics.EvictReason) {
	switch evictReason {
	case metrics.EvictReasonCapacityAttr:
		r.capacity += inc
	case metrics.EvictReasonInvalidationAttr:
		r.invalidation += inc
	default:
		r.other += inc
	}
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

func TestFileInfoCacheMetrics_FileCacheEvictBytesCount(t *testing.T) {
	t.Run("capacity eviction, explicit invalidation, replace, swap, grow, and zero-byte entry", func(t *testing.T) {
		r := newFileEvictRecorder()
		cache := lru.NewCache(1000, file.FileInfoCacheMetrics(r))

		_, err := cache.Insert(makeKey(t, "zero"), makeFileInfo("zero", 0, 0))
		require.NoError(t, err)
		cache.Erase(makeKey(t, "zero"))
		assert.Zero(t, r.calls)

		kA := makeKey(t, "a")
		_, err = cache.Insert(kA, makeFileInfo("a", 400, 0))
		require.NoError(t, err)

		// Download progress swap and replace must not record evictions.
		require.NoError(t, cache.UpdateWithoutChangingOrder(kA, makeFileInfo("a", 400, 100)))
		_, err = cache.Insert(kA, makeFileInfo("a", 300, 0))
		require.NoError(t, err)
		assert.Zero(t, r.capacity)
		assert.Zero(t, r.invalidation)

		// Capacity eviction of "a" (300 bytes) when "b" (800 bytes) is inserted.
		_, err = cache.Insert(makeKey(t, "b"), makeFileInfo("b", 800, 0))
		require.NoError(t, err)
		assert.Equal(t, int64(300), r.capacity)
		assert.Zero(t, r.invalidation)

		// Invalidation of "b" (800 bytes).
		cache.Erase(makeKey(t, "b"))
		assert.Equal(t, int64(300), r.capacity)
		assert.Equal(t, int64(800), r.invalidation)
		assert.Zero(t, r.other)
	})

	t.Run("nil MetricHandle is safe", func(t *testing.T) {
		cache := lru.NewCache(1000, file.FileInfoCacheMetrics(nil))
		k := makeKey(t, "a")
		_, err := cache.Insert(k, makeFileInfo("a", 128, 0))
		require.NoError(t, err)
		cache.Erase(k)
	})

	t.Run("randomized operations exercise capacity and invalidation with no unexpected reasons", func(t *testing.T) {
		r := newFileEvictRecorder()
		cache := lru.NewCache(1500, file.FileInfoCacheMetrics(r))
		keys := make([]string, 15)
		for i := range keys {
			keys[i] = makeKey(t, fmt.Sprintf("f-%d", i))
		}
		rnd := rand.New(rand.NewSource(13))
		for range 1000 {
			idx := rnd.Intn(len(keys))
			k := keys[idx]
			name := fmt.Sprintf("f-%d", idx)
			if rnd.Intn(3) == 0 {
				cache.Erase(k)
			} else {
				_, err := cache.Insert(k, makeFileInfo(name, uint64(100+rnd.Intn(400)), 0))
				require.NoError(t, err)
			}
		}
		assert.Positive(t, r.capacity)
		assert.Positive(t, r.invalidation)
		assert.Zero(t, r.other)
	})
}
