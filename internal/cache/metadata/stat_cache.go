// Copyright 2023 Google LLC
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

package metadata

import (
	"math"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
)

// 9223372036 is math.MaxInt64 / 1,000,000,000 (max seconds representable in nanoseconds)
const maxSeconds int64 = int64(math.MaxInt64 / time.Second)

// A cache mapping from name to most recent known record for the object of that
// name. External synchronization must be provided.
type StatCache interface {
	// Insert an entry for the given object record.
	//
	// In order to help cope with caching of arbitrarily out of date (i.e.
	// inconsistent) object listings, entry will not replace any positive entry
	// with a newer generation number, or with an equivalent generation number
	// but newer metadata generation number. We have no choice, however, but to
	// replace negative entries.
	//
	// The entry will expire after the supplied time.
	Insert(m *gcs.MinObject, expiration time.Time)

	InsertImplicitDir(objectName string, expiration time.Time)

	// Set up a negative entry for the given name, indicating that the name
	// doesn't exist. Overwrite any existing entry for the name, positive or
	// negative.
	AddNegativeEntry(name string, expiration time.Time)

	// Erase the entry for the given object name, if any.
	Erase(name string)

	// Return the current object entry for the given name, or nil if there is a negative
	// entry. Return hit == false when there is neither a positive nor a negative
	// entry, or the entry has expired according to the supplied current time.
	LookUp(name string, now time.Time) (hit bool, m *gcs.MinObject)

	// LookUpDetail returns the current object entry along with entry status and lookup detail.
	LookUpDetail(name string, now time.Time) (hit bool, m *gcs.MinObject, entryStatus metrics.EntryStatus, detail metrics.LookupDetail)

	// Insert an entry for the given folder resource.
	//
	// In order to help cope with caching of arbitrarily out of date (i.e.
	// inconsistent) object listings, entry will not replace any positive entry
	// with a newer meta generation number.
	//
	// The entry will expire after the supplied time.
	InsertFolder(f *gcs.Folder, expiration time.Time)

	// Return the current folder entry for the given name, or nil if there is a negative
	// entry. Return hit == false when there is neither a positive nor a negative
	// entry, or the entry has expired according to the supplied current time.
	LookUpFolder(folderName string, now time.Time) (bool, *gcs.Folder)

	// LookUpFolderDetail returns the current folder entry along with entry status and lookup detail.
	LookUpFolderDetail(folderName string, now time.Time) (bool, *gcs.Folder, metrics.EntryStatus, metrics.LookupDetail)

	// Set up a negative entry for the given folder name, indicating that the name
	// doesn't exist. Overwrite any existing entry for the name, positive or
	// negative.
	AddNegativeEntryForFolder(folderName string, expiration time.Time)

	// Invalidate cache for all the entries with given prefix
	// e.g. If cache contains below objects
	// a
	// a/b
	// a/d/c
	// d
	// Then it will invalidate entries a, a/b, a/d/c
	// Entry d will remain in cache.
	EraseEntriesWithGivenPrefix(prefix string)
}

// NewSharedStatCache returns the LRU cache, of maxSize bytes, that backs the
// stat caches of all the buckets of a mount: see NewStatCacheBucketView.
//
// It keeps metadata_cache/size and metadata_cache/evict_bytes_count up to date:
// every entry that enters or leaves the cache updates metadata_cache/size, and
// evictions (capacity) or erasures/expirations (invalidation) increment
// metadata_cache/evict_bytes_count for its entry_status and evict_reason.
// Overwrites (Replace) are not counted. Recording runs under the cache's lock
// with no allocations. A nil metricHandle records nothing.
func NewSharedStatCache(maxSize uint64, metricHandle metrics.MetricHandle) *lru.Cache {
	if metricHandle == nil {
		return lru.NewCache(maxSize)
	}
	return lru.NewCache(maxSize, lru.WithSizeObserver(func(v lru.ValueType, delta int64, kind lru.ChangeKind) {
		if e, ok := v.(entry); ok {
			status := e.status()
			metricHandle.MetadataCacheSize(delta, status)
			switch kind {
			case lru.Evict:
				metricHandle.MetadataCacheEvictBytesCount(-delta, status, metrics.EvictReasonCapacityAttr)
			case lru.Erase:
				metricHandle.MetadataCacheEvictBytesCount(-delta, status, metrics.EvictReasonInvalidationAttr)
			}
		}
	}))
}

// Create a new bucket-view to the passed shared-cache object.
// For dynamic-mount (mount for multiple buckets), pass bn as bucket-name.
// For static-mout (mount for single bucket), pass bn as "".
func NewStatCacheBucketView(sc *lru.Cache, bn string) StatCache {
	return &statCacheBucketView{
		sharedCache: sc,
		bucketName:  bn,
	}
}

// statCacheBucketView is a special type of StatCache which
// shares its underlying cache map object with other
// statCacheBucketView objects (for dynamically mounts) through
// a specific bucket-name. It does so by prepending its
// bucket-name to its entry keys to make them unique
// to it.
type statCacheBucketView struct {
	sharedCache *lru.Cache
	// bucketName is the unique identifier for this
	// statCache object among all statCache objects
	// using the same shared lru.Cache object.
	// It can be empty ("").
	bucketName string
}

// An entry in the cache, pairing an object with the expiration time for the
// entry. Nil object means negative entry.
type entry struct {
	m          *gcs.MinObject
	f          *gcs.Folder
	expiration int64
	// Set to true only for implicit directory entries. This flag will always remain false for negative entries and explicit objects.
	implicitDir bool
}

// Size returns the approximate memory-size (resident set size) of the receiver entry.
// It estimates the memory consumption on the heap and converts it to an estimated RSS:
//  1. util.UnsafeSizeOf(&e): The base size of the entry struct itself.
//  2. gcs.NestedSizeOfGcsMinObject(e.m): The deep size of the gcs.MinObject, if present.
//  3. gcs.NestedSizeOfGcsFolder(e.f): The deep size of the gcs.Folder, if present.
//  4. A fixed 515-byte constant is added for positive MinObject entries. Because
//     unsafe.Sizeof and NestedSizeOfGcsMinObject do not account for hidden allocations
//     in nested structures (like maps, slices, linked-lists etc.), this constant
//     was deduced from benchmark runs to approximate actual memory utilization.
//  5. The final heap size is multiplied by util.HeapSizeToRssConversionFactor to
//     estimate the Resident Set Size (RSS).
func (e entry) Size() uint64 {
	size := uint64(util.UnsafeSizeOf(&e) + gcs.NestedSizeOfGcsMinObject(e.m))
	if e.m != nil {
		size += 515
	}

	if e.f != nil {
		size += uint64(gcs.NestedSizeOfGcsFolder(e.f))
	}

	// Convert heap-size to RSS (resident set size).
	size = uint64(math.Ceil(util.HeapSizeToRssConversionFactor * float64(size)))

	return size
}

// status returns whether e is a positive entry, recording an object, a folder
// or an implicit directory, or a negative one, recording that the name does
// not exist. It is fixed for the lifetime of e.
func (e entry) status() metrics.EntryStatus {
	if e.m == nil && e.f == nil && !e.implicitDir {
		return metrics.EntryStatusNegativeAttr
	}
	return metrics.EntryStatusPositiveAttr
}

// timeToUnixNano safely converts a time.Time to Unix nanoseconds.
// It prevents int64 overflow for dates beyond the year 2262, returning
// math.MaxInt64 instead, which safely mimics "never expire".
func timeToUnixNano(t time.Time) int64 {
	if t.IsZero() {
		return math.MinInt64
	}

	unixSecs := t.Unix()
	if unixSecs >= maxSeconds {
		return math.MaxInt64
	}
	if unixSecs <= -maxSeconds {
		return math.MinInt64
	}

	return t.UnixNano()
}

// Should the supplied object for a new positive entry replace the given
// existing entry?
func shouldReplace(m *gcs.MinObject, existing entry) bool {
	// Negative entries should always be replaced with positive entries.
	if existing.m == nil {
		return true
	}

	// Compare first on generation.
	if m.Generation != existing.m.Generation {
		return m.Generation > existing.m.Generation
	}

	// Break ties on metadata generation.
	if m.MetaGeneration != existing.m.MetaGeneration {
		return m.MetaGeneration > existing.m.MetaGeneration
	}

	// Break ties on object size.
	// Because objects in zonal buckets can be appended without altering their
	// generation or metageneration, the following case applies exclusively to
	// zonal buckets.
	if m.Size < existing.m.Size {
		// We ignore m.Size < existing.m.Size case as little staleness is expected
		// on the GCS object's size.
		return false
	}

	// Break ties by preferring fresher entries.
	return true
}

func (sc *statCacheBucketView) key(objectName string) string {
	// path.Join(sc.bucketName, objectName) does not work
	// because that normalizes the trailing "/"
	// which breaks functionality by removing
	// differentiation between files and directories.
	if sc.bucketName != "" {
		return sc.bucketName + "/" + objectName
	}
	return objectName
}

func (sc *statCacheBucketView) Insert(m *gcs.MinObject, expiration time.Time) {
	name := sc.key(m.Name)

	// Is there already a better entry?
	if existing := sc.sharedCache.LookUp(name); existing != nil {
		if !shouldReplace(m, existing.(entry)) {
			return
		}
	}

	// Insert an entry.
	e := entry{
		m:          m,
		expiration: timeToUnixNano(expiration),
	}

	if _, err := sc.sharedCache.Insert(name, e); err != nil {
		panic(err)
	}
}

func (sc *statCacheBucketView) InsertImplicitDir(objectName string, expiration time.Time) {
	name := sc.key(objectName)

	// Is there already a better entry?
	if existing := sc.sharedCache.LookUp(name); existing != nil {
		e := existing.(entry)
		// The ListObjects response handles directories in two ways:
		// 1. 'MinObject' returns explicit directory objects containing full metadata.
		// 2. 'CollapseRun' generates placeholders for these same directories; if no
		//    explicit object exists, it treats them as "implicit" (inferred).
		//
		// We attempt to create implicit directories for all entries in 'CollapseRun'.
		// However, since 'ListObject' returns explicit directories in the 'MinObject'
		// list as well, this could result in redundant implicit entries for
		// every explicit directory already processed.
		//
		// To prevent this, we check if an entry with the same name already exists
		// with non-nil metadata. If metadata is present, we skip the implicit
		// creation to avoid overwriting a real, explicit object with an inferred
		// placeholder (which would lack metadata and have 'Generation 0').
		if e.m != nil {
			return
		}
	}

	// Insert an entry.
	e := entry{
		implicitDir: true,
		expiration:  timeToUnixNano(expiration),
	}

	if _, err := sc.sharedCache.Insert(name, e); err != nil {
		logger.Errorf("Failed to insert implicit dir stat cache entry for %q: %v", name, err)
	}
}

func (sc *statCacheBucketView) AddNegativeEntry(objectName string, expiration time.Time) {
	name := sc.key(objectName)

	// Insert a negative entry.
	e := entry{
		m:          nil,
		expiration: timeToUnixNano(expiration),
	}

	if _, err := sc.sharedCache.Insert(name, e); err != nil {
		panic(err)
	}
}

func (sc *statCacheBucketView) AddNegativeEntryForFolder(folderName string, expiration time.Time) {
	name := sc.key(folderName)

	// Insert a negative entry.
	e := entry{
		f:          nil,
		expiration: timeToUnixNano(expiration),
	}

	if _, err := sc.sharedCache.Insert(name, e); err != nil {
		panic(err)
	}
}

func (sc *statCacheBucketView) Erase(objectName string) {
	name := sc.key(objectName)
	sc.sharedCache.Erase(name)
}

func (sc *statCacheBucketView) LookUp(
	objectName string,
	now time.Time) (bool, *gcs.MinObject) {
	hit, m, _, _ := sc.LookUpDetail(objectName, now)
	return hit, m
}

func (sc *statCacheBucketView) LookUpDetail(
	objectName string,
	now time.Time) (bool, *gcs.MinObject, metrics.EntryStatus, metrics.LookupDetail) {
	// Look up in the LRU cache.
	hit, entry, entryStatus, detail := sc.sharedCacheLookupDetail(objectName, now)
	if hit {
		if entry.implicitDir {
			return true, &gcs.MinObject{Name: objectName}, entryStatus, detail
		}
		return hit, entry.m, entryStatus, detail
	}

	return false, nil, entryStatus, detail
}

func (sc *statCacheBucketView) LookUpFolder(
	folderName string,
	now time.Time) (bool, *gcs.Folder) {
	hit, f, _, _ := sc.LookUpFolderDetail(folderName, now)
	return hit, f
}

func (sc *statCacheBucketView) LookUpFolderDetail(
	folderName string,
	now time.Time) (bool, *gcs.Folder, metrics.EntryStatus, metrics.LookupDetail) {
	// Look up in the LRU cache.
	hit, entry, entryStatus, detail := sc.sharedCacheLookupDetail(folderName, now)
	if hit {
		return hit, entry.f, entryStatus, detail
	}

	return false, nil, entryStatus, detail
}

func (sc *statCacheBucketView) sharedCacheLookupDetail(key string, now time.Time) (bool, *entry, metrics.EntryStatus, metrics.LookupDetail) {
	value := sc.sharedCache.LookUp(sc.key(key))
	if value == nil {
		return false, nil, metrics.EntryStatusAttr, metrics.LookupDetailNotFoundAttr
	}

	e := value.(entry)
	entryStatus := e.status()

	// Has this entry expired?
	nowNano := timeToUnixNano(now)

	if e.expiration < nowNano {
		sc.Erase(key)
		return false, nil, entryStatus, metrics.LookupDetailTtlExpiredAttr
	}

	return true, &e, entryStatus, metrics.LookupDetailFoundAttr
}

func (sc *statCacheBucketView) InsertFolder(f *gcs.Folder, expiration time.Time) {
	name := sc.key(f.Name)

	e := entry{
		f:          f,
		expiration: timeToUnixNano(expiration),
	}

	if _, err := sc.sharedCache.Insert(name, e); err != nil {
		panic(err)
	}
}

// Invalidate cache for all the entries with given prefix.
func (sc *statCacheBucketView) EraseEntriesWithGivenPrefix(prefix string) {
	prefix = sc.key(prefix)
	sc.sharedCache.EraseEntriesWithGivenPrefix(prefix)
}
