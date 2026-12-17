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
	"strings"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/metadata"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ingestRecorder struct {
	metrics.MetricHandle
	posSize, negSize       int64
	posIngest, negIngest   int64
	otherSize, otherIngest int64
}

func newIngestRecorder() *ingestRecorder {
	return &ingestRecorder{MetricHandle: metrics.NewNoopMetrics()}
}

func (r *ingestRecorder) MetadataCacheSize(inc int64, entryStatus metrics.EntryStatus) {
	switch entryStatus {
	case metrics.EntryStatusPositiveAttr:
		r.posSize += inc
	case metrics.EntryStatusNegativeAttr:
		r.negSize += inc
	default:
		r.otherSize += inc
	}
}

func (r *ingestRecorder) MetadataCacheIngestBytesCount(inc int64, entryStatus metrics.EntryStatus) {
	switch entryStatus {
	case metrics.EntryStatusPositiveAttr:
		r.posIngest += inc
	case metrics.EntryStatusNegativeAttr:
		r.negIngest += inc
	default:
		r.otherIngest += inc
	}
}

func TestNewSharedStatCache_RecordsIngestBytesCount(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	past := now.Add(-time.Second)
	object := func(name string, generation int64) *gcs.MinObject {
		return &gcs.MinObject{Name: name, Generation: generation, MetaGeneration: 1, Size: 10}
	}
	bigObject := func(name string, generation int64) *gcs.MinObject {
		o := object(name, generation)
		o.Metadata = map[string]string{"key": strings.Repeat("v", 100)}
		return o
	}

	t.Run("positive object, implicit dir, and folder inserts", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 1), later)
		sc.InsertImplicitDir("d/", later)
		sc.InsertFolder(&gcs.Folder{Name: "f/"}, later)

		assert.Equal(t, sizeOf(t, shared, "a", "d/", "f/"), r.posIngest)
		assert.Zero(t, r.negIngest)
		assert.Zero(t, r.otherIngest)
	})

	t.Run("negative object and folder inserts", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.AddNegativeEntry("missing", later)
		sc.AddNegativeEntryForFolder("missing-dir/", later)

		assert.Zero(t, r.posIngest)
		assert.Equal(t, sizeOf(t, shared, "missing", "missing-dir/"), r.negIngest)
		assert.Zero(t, r.otherIngest)
	})

	t.Run("overwriting an existing entry counts new entry size", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 1), later)
		firstSize := r.posIngest
		require.Positive(t, firstSize)

		sc.Insert(bigObject("a", 2), later)
		secondSize := sizeOf(t, shared, "a")
		assert.Equal(t, firstSize+secondSize, r.posIngest)

		// Overwrite positive with negative: negative ingest gains neg entry's size.
		sc.AddNegativeEntry("a", later)
		negSize := sizeOf(t, shared, "a")
		assert.Equal(t, negSize, r.negIngest)
		assert.Equal(t, firstSize+secondSize, r.posIngest)
	})

	t.Run("skipped stale generation and implicit dir do not count ingest", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(1<<20, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 2), later)
		sc.Insert(bigObject("d/", 1), later)
		before := r.posIngest

		// Older generation does not replace.
		sc.Insert(bigObject("a", 1), later)
		// Implicit dir does not replace explicit object.
		sc.InsertImplicitDir("d/", later)

		assert.Equal(t, before, r.posIngest)
	})

	t.Run("erases, expirations, capacity evictions, and look-up hits do not count ingest", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(3*cfg.AverageSizeOfPositiveStatCacheEntry, r)
		sc := metadata.NewStatCacheBucketView(shared, "")

		sc.Insert(object("a", 1), past)
		sc.AddNegativeEntry("b", past)
		sc.Insert(object("c", 1), later)
		posAfterInserts := r.posIngest
		negAfterInserts := r.negIngest

		// Look-up hit on c and expired erasures on a, b.
		hit, _ := sc.LookUp("c", now)
		require.True(t, hit)
		sc.LookUp("a", now)
		sc.LookUp("b", now)
		sc.Erase("c")

		assert.Equal(t, posAfterInserts, r.posIngest)
		assert.Equal(t, negAfterInserts, r.negIngest)

		// Capacity eviction triggered by inserting several entries.
		for i := range 10 {
			sc.Insert(object(fmt.Sprintf("evict-%d", i), 1), later)
		}
		// Only positive inserts contribute; negative did not change during evictions.
		assert.Equal(t, negAfterInserts, r.negIngest)
		assert.Greater(t, r.posIngest, posAfterInserts)
	})

	t.Run("multi-bucket ingest stays >= current size across random ops", func(t *testing.T) {
		r := newIngestRecorder()
		shared := metadata.NewSharedStatCache(20*cfg.AverageSizeOfPositiveStatCacheEntry, r)
		views := []metadata.StatCache{
			metadata.NewStatCacheBucketView(shared, "b1"),
			metadata.NewStatCacheBucketView(shared, "b2"),
		}
		rnd := rand.New(rand.NewSource(42))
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
			assert.GreaterOrEqual(t, r.posIngest, r.posSize)
			assert.GreaterOrEqual(t, r.negIngest, r.negSize)
		}
		assert.Zero(t, r.otherIngest)
	})
}
