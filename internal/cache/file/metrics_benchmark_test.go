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
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/data"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/file"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
)

func runFileCacheBenchWithHandles(b *testing.B, capacity uint64, bench func(b *testing.B, cache *lru.Cache)) {
	otelHandle, err := metrics.NewOTelMetrics(context.Background(), 1, 100)
	if err != nil {
		b.Fatal(err)
	}
	handles := []struct {
		name string
		opt  lru.Option
	}{
		{"none", func(*lru.Cache) {}},
		{"noop", file.FileInfoCacheMetrics(metrics.NewNoopMetrics())},
		{"otel", file.FileInfoCacheMetrics(otelHandle)},
	}
	for _, h := range handles {
		b.Run("handle="+h.name, func(b *testing.B) {
			b.ReportAllocs()
			bench(b, lru.NewCache(capacity, h.opt))
		})
	}
}

func benchFileKeys(n int) []string {
	keys := make([]string, n)
	for i := range n {
		keys[i] = fmt.Sprintf("b12345obj-%d", i)
	}
	return keys
}

func benchFileInfos(n int) []data.FileInfo {
	infos := make([]data.FileInfo, n)
	for i := range n {
		infos[i] = data.NewFileInfo(data.FileInfoKey{BucketName: "b", ObjectName: fmt.Sprintf("obj-%d", i)}, 1, 4096, 0, false, nil, 4096)
	}
	return infos
}

func BenchmarkFileCacheMetrics_InsertWithEviction(b *testing.B) {
	keys := benchFileKeys(50000)
	infos := benchFileInfos(50000)
	runFileCacheBenchWithHandles(b, 1000*4096, func(b *testing.B, cache *lru.Cache) {
		i := 0
		for b.Loop() {
			idx := i % len(keys)
			_, _ = cache.Insert(keys[idx], infos[idx])
			i++
		}
	})
}

func BenchmarkFileCacheMetrics_UpdateWithoutChangingOrder(b *testing.B) {
	keys := benchFileKeys(10000)
	infos := benchFileInfos(10000)
	runFileCacheBenchWithHandles(b, 128<<20, func(b *testing.B, cache *lru.Cache) {
		for i := range keys {
			_, _ = cache.Insert(keys[i], infos[i])
		}
		i := 0
		for b.Loop() {
			idx := i % len(keys)
			_ = cache.UpdateWithoutChangingOrder(keys[idx], infos[idx])
			i++
		}
	})
}

func BenchmarkFileCacheMetrics_InsertErase(b *testing.B) {
	keys := benchFileKeys(10000)
	infos := benchFileInfos(10000)
	runFileCacheBenchWithHandles(b, 128<<20, func(b *testing.B, cache *lru.Cache) {
		i := 0
		for b.Loop() {
			idx := i % len(keys)
			_, _ = cache.Insert(keys[idx], infos[idx])
			cache.Erase(keys[idx])
			i++
		}
	})
}

func BenchmarkFileCacheMetrics_UpdateSize(b *testing.B) {
	key := "b12345sparse"
	fi := data.NewFileInfo(data.FileInfoKey{BucketName: "b", ObjectName: "sparse"}, 1, 1<<30, ^uint64(0), true, data.NewByteRangeMap(4096, 1<<30), 4096)
	runFileCacheBenchWithHandles(b, 1<<40, func(b *testing.B, cache *lru.Cache) {
		_, _ = cache.Insert(key, fi)
		for b.Loop() {
			_ = cache.UpdateSize(key, 4096)
		}
	})
}

func BenchmarkFileCacheMetrics_ParallelMixed(b *testing.B) {
	keys := benchFileKeys(10000)
	infos := benchFileInfos(10000)
	runFileCacheBenchWithHandles(b, 2000*4096, func(b *testing.B, cache *lru.Cache) {
		b.RunParallel(func(pb *testing.PB) {
			r := rand.New(rand.NewSource(rand.Int63()))
			for pb.Next() {
				idx := r.Intn(len(keys))
				switch op := r.Intn(100); {
				case op < 20:
					_, _ = cache.Insert(keys[idx], infos[idx])
				case op < 60:
					_ = cache.LookUpWithoutChangingOrder(keys[idx])
				case op < 90:
					_ = cache.UpdateWithoutChangingOrder(keys[idx], infos[idx])
				default:
					cache.Erase(keys[idx])
				}
			}
		})
	})
}
