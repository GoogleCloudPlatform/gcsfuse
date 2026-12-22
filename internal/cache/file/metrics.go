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

package file

import (
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
)

// FileInfoCacheMetrics returns an lru.Option that records bytes removed from
// fileInfoCache by reason (capacity vs invalidation) into
// file_cache/evict_bytes_count. Overwrites and swaps are not counted. A nil
// MetricHandle records nothing.
func FileInfoCacheMetrics(mh metrics.MetricHandle) lru.Option {
	if mh == nil {
		return func(*lru.Cache) {}
	}
	return lru.WithSizeObserver(func(_ lru.ValueType, delta int64, kind lru.ChangeKind) {
		if delta == 0 {
			return
		}
		switch kind {
		case lru.Evict:
			mh.FileCacheEvictBytesCount(-delta, metrics.EvictReasonCapacityAttr)
		case lru.Erase:
			mh.FileCacheEvictBytesCount(-delta, metrics.EvictReasonInvalidationAttr)
		}
	})
}
