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

package metadata_test

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/metadata"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type evictRecorder struct {
	metrics.MetricHandle
	posSize, negSize int64
	posCap, negCap   int64
	posInv, negInv   int64
	other            int64
}

func newEvictRecorder() *evictRecorder {
	return &evictRecorder{MetricHandle: metrics.NewNoopMetrics()}
}

func (r *evictRecorder) MetadataCacheSize(inc int64, entryStatus metrics.EntryStatus) {
	switch entryStatus {
	case metrics.EntryStatusPositiveAttr:
		r.posSize += inc
	case metrics.EntryStatusNegativeAttr:
		r.negSize += inc
	default:
		r.other += inc
	}
}

func (r *evictRecorder) MetadataCacheEvictBytesCount(inc int64, entryStatus metrics.EntryStatus, evictReason metrics.EvictReason) {
	switch {
	case entryStatus == metrics.EntryStatusPositiveAttr && evictReason == metrics.EvictReasonCapacityAttr:
		r.posCap += inc
	case entryStatus == metrics.EntryStatusNegativeAttr && evictReason == metrics.EvictReasonCapacityAttr:
		r.negCap += inc
	case entryStatus == metrics.EntryStatusPositiveAttr && evictReason == metrics.EvictReasonInvalidationAttr:
		r.posInv += inc
	case entryStatus == metrics.EntryStatusNegativeAttr && evictReason == metrics.EvictReasonInvalidationAttr:
		r.negInv += inc
	default:
		r.other += inc
	}
}

func TestNewSharedStatCache_RecordsEvictBytesCount(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	past := now.Add(-time.Second)
	object := func(name string, generation int64) *gcs.MinObject {
		return &gcs.MinObject{Name: name, Generation: generation, MetaGeneration: 1, Size: 10}
	}

	t.Run("capacity eviction records capacity reason by entry_status", func(t *testing.T) {
		r := newEvictRecorder()
		shared := metadata.NewSharedStatCache(3*cfg.AverageSizeOfPositiveStatCacheEntry, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("pos-1", 1), later)
		posSize := r.posSize
		sc.AddNegativeEntry("neg-1", later)
		negSize := r.negSize

		// Fill cache until both initial entries are evicted for capacity.
		for i := range 20 {
			sc.Insert(object(fmt.Sprintf("fill-%d", i), 1), later)
		}

		assert.GreaterOrEqual(t, r.posCap, posSize)
		assert.Equal(t, negSize, r.negCap)
		assert.Zero(t, r.posInv)
		assert.Zero(t, r.negInv)
		assert.Zero(t, r.other)
	})

	t.Run("explicit erase and prefix erase record invalidation", func(t *testing.T) {
		r := newEvictRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 1), later)
		sc.AddNegativeEntry("b", later)
		sc.InsertImplicitDir("dir/c/", later)
		sc.AddNegativeEntry("dir/d", later)
		expectedPos := r.posSize
		expectedNeg := r.negSize

		sc.Erase("a")
		sc.Erase("b")
		sc.EraseEntriesWithGivenPrefix("dir/")

		assert.Equal(t, expectedPos, r.posInv)
		assert.Equal(t, expectedNeg, r.negInv)
		assert.Zero(t, r.posCap)
		assert.Zero(t, r.negCap)
		assert.Zero(t, r.posSize)
		assert.Zero(t, r.negSize)
	})

	t.Run("TTL expiration records invalidation", func(t *testing.T) {
		r := newEvictRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("pos", 1), past)
		sc.AddNegativeEntry("neg", past)
		sc.InsertFolder(&gcs.Folder{Name: "fld/"}, past)
		expectedPos := r.posSize
		expectedNeg := r.negSize

		sc.LookUp("pos", now)
		sc.LookUp("neg", now)
		sc.LookUpFolder("fld/", now)

		assert.Equal(t, expectedPos, r.posInv)
		assert.Equal(t, expectedNeg, r.negInv)
		assert.Zero(t, r.posCap)
		assert.Zero(t, r.negCap)
	})

	t.Run("overwrite replace and look-up hit do not count as eviction", func(t *testing.T) {
		r := newEvictRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 1), later)
		sc.Insert(object("a", 2), later)
		sc.AddNegativeEntry("a", later)
		sc.Insert(object("a", 3), later)
		hit, _ := sc.LookUp("a", now)
		require.True(t, hit)

		assert.Zero(t, r.posCap)
		assert.Zero(t, r.negCap)
		assert.Zero(t, r.posInv)
		assert.Zero(t, r.negInv)
		assert.Zero(t, r.other)
	})

	t.Run("multi-bucket randomized ops maintain size and eviction invariants", func(t *testing.T) {
		r := newEvictRecorder()
		shared := metadata.NewSharedStatCache(15*cfg.AverageSizeOfPositiveStatCacheEntry, r)
		views := []metadata.StatCache{
			metadata.NewStatCacheBucketView(shared, "b1"),
			metadata.NewStatCacheBucketView(shared, "b2"),
		}
		rnd := rand.New(rand.NewSource(7))
		var gen int64
		for range 1000 {
			sc := views[rnd.Intn(len(views))]
			name := fmt.Sprintf("k-%d", rnd.Intn(30))
			switch rnd.Intn(3) {
			case 0:
				gen++
				sc.Insert(object(name, gen), later)
			case 1:
				sc.AddNegativeEntry(name, later)
			case 2:
				sc.Erase(name)
			}
		}
		assert.Positive(t, r.posCap)
		assert.Positive(t, r.posInv)
		assert.Zero(t, r.other)
	})
}
