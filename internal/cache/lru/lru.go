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

package lru

import (
	"container/list"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/locker"
)

// Predefined errors returned by the Cache.
var (
	ErrInvalidEntrySize       = errors.New("size of the entry is more than the cache's maxSize")
	ErrInvalidEntry           = errors.New("nil values are not supported")
	ErrInvalidUpdateEntrySize = errors.New("size of entry to be updated is not same as existing size")
	ErrEntryNotExist          = errors.New("entry with given key does not exist")
)

// Cache is a LRU cache for any lru.ValueType indexed by string keys.
// That means entry's value should be a lru.ValueType.
type Cache struct {
	/////////////////////////
	// Constant data
	/////////////////////////

	// INVARIANT: maxSize > 0
	maxSize uint64

	// Notified of every value entering or leaving the cache, if not nil.
	sizeObserver SizeObserver

	/////////////////////////
	// Mutable state
	/////////////////////////

	// Sum of entry.Value.Size() of all the entries in the cache.
	currentSize uint64

	// List of cache entries, with least recently used at the tail.
	//
	// INVARIANT: currentSize <= maxSize
	// INVARIANT: Each element is of type entry
	entries list.List

	// Index of elements by name.
	//
	// INVARIANT: For each k, v: v.Value.(entry).Key == k
	// INVARIANT: Contains all and only the elements of entries
	index map[string]*list.Element

	// All public methods of this Cache uses this RW mutex based locker while
	// accessing/updating Cache's data.
	mu locker.RWLocker
}

type ValueType interface {
	Size() uint64
}

// ChangeKind classifies a SizeObserver notification by why the entry changed.
type ChangeKind uint8

const (
	// Unknown is the default zero value for ChangeKind and is never emitted.
	Unknown ChangeKind = iota
	// Insert notifies that a new key entered the cache (delta = +size, >= 0).
	Insert
	// Grow notifies that an existing entry grew in place via UpdateSize (delta = +sizeDelta, >= 0).
	Grow
	// Evict notifies that an entry was evicted to stay within maxSize (delta = -size, <= 0).
	Evict
	// Erase notifies that an entry was removed via Erase or EraseEntriesWithGivenPrefix,
	// e.g., caller-initiated invalidation or TTL expiry (delta = -size, <= 0).
	Erase
	// Replace notifies that Insert overwrote an existing key. It is emitted twice:
	// first for the displaced value (delta = -oldSize, <= 0) and then for the new
	// value (delta = +newSize, >= 0), so the net delta is newSize - oldSize (which
	// may be positive, negative, or zero).
	Replace
	// Swap notifies an in-place value replacement of equal size via
	// UpdateWithoutChangingOrder. It is emitted twice: first for the old value
	// (delta = -size, <= 0) and then for the new value (delta = +size, >= 0).
	Swap
)

// SizeObserver is notified of every change to the contents of a Cache: with
// delta >= 0 when a value enters or grows in the cache, and with delta <= 0 when
// it leaves it, whether erased, evicted, replaced by an Insert of the same key,
// or swapped via UpdateWithoutChangingOrder.
// Overwrites (Replace) and equal-size swaps (Swap) emit two notifications:
// first the old value with -oldSize, then the new value with +newSize, so
// observers can account size per value (e.g., across status transitions).
// size is the one the cache accounts for the value, captured when the value
// was inserted (and updated by UpdateSize), so the deltas always add up to the
// cache's current size.
//
// It is called with the cache's lock held: it must be fast, must not block and
// must not call into the cache.
type SizeObserver func(value ValueType, delta int64, kind ChangeKind)

// Option configures a Cache when it is created.
type Option func(*Cache)

// WithSizeObserver makes the cache notify o of every change to its contents.
func WithSizeObserver(o SizeObserver) Option {
	return func(c *Cache) {
		c.sizeObserver = o
	}
}

type entry struct {
	Key   string
	Value ValueType
	size  uint64
}

// NewCache returns the reference of cache object by initialising the cache with
// the supplied maxSize, which must be greater than zero.
func NewCache(maxSize uint64, opts ...Option) *Cache {
	c := &Cache{
		maxSize: maxSize,
		index:   make(map[string]*list.Element),
	}
	for _, opt := range opts {
		opt(c)
	}

	// Set up invariant checking.
	c.mu = locker.NewRW("LRUCache", c.checkInvariants)
	return c
}

// NewCacheWithOptions returns a Cache instance initialized with the
// supplied maxSize and lock options.
func NewCacheWithOptions(maxSize uint64, lockOpts locker.Options, opts ...Option) *Cache {
	c := &Cache{
		maxSize: maxSize,
		index:   make(map[string]*list.Element),
	}
	for _, opt := range opts {
		opt(c)
	}

	c.mu = locker.NewRWWithOptions("LRUCache", c.checkInvariants, lockOpts)
	return c
}

// notifySizeChange tells the size observer, if any, that value entered or grew
// (delta >= 0) or left (delta <= 0) the cache.
//
// LOCKS_REQUIRED(c.mu)
func (c *Cache) notifySizeChange(value ValueType, delta int64, kind ChangeKind) {
	if c.sizeObserver != nil {
		c.sizeObserver(value, delta, kind)
	}
}

// checkInvariants panic if any internal invariants have been violated.
func (c *Cache) checkInvariants() {
	// INVARIANT: maxSize > 0
	if !(c.maxSize > 0) {
		panic(fmt.Sprintf("Invalid maxSize: %v", c.maxSize))
	}

	// INVARIANT: currentSize <= maxSize
	if !(c.currentSize <= c.maxSize) {
		panic(fmt.Sprintf("CurrentSize %v over maxSize %v", c.currentSize, c.maxSize))
	}

	// INVARIANT: Each element is of type entry and sum of entry sizes matches currentSize
	var sumSize uint64
	for e := c.entries.Front(); e != nil; e = e.Next() {
		ent, ok := e.Value.(entry)
		if !ok {
			panic(fmt.Sprintf("Unexpected element type: %v", reflect.TypeOf(e.Value)))
		}
		sumSize += ent.size
	}

	if sumSize != c.currentSize {
		panic(fmt.Sprintf("Size mismatch: sum of entry sizes %v vs currentSize %v", sumSize, c.currentSize))
	}

	// INVARIANT: For each k, v: v.Value.(entry).Key == k
	// INVARIANT: Contains all and only the elements of entries
	if c.entries.Len() != len(c.index) {
		panic(fmt.Sprintf(
			"Length mismatch: %v vs. %v",
			c.entries.Len(),
			len(c.index)))
	}

	for e := c.entries.Front(); e != nil; e = e.Next() {
		if c.index[e.Value.(entry).Key] != e {
			panic(fmt.Sprintf("Mismatch for key %v", e.Value.(entry).Key))
		}
	}
}

func (c *Cache) evictOne() ValueType {
	e := c.entries.Back()
	key := e.Value.(entry).Key

	evictedEntry := e.Value.(entry)
	c.currentSize -= evictedEntry.size

	c.entries.Remove(e)
	delete(c.index, key)
	c.notifySizeChange(evictedEntry.Value, -int64(evictedEntry.size), Evict)

	return evictedEntry.Value
}

////////////////////////////////////////////////////////////////////////
// Cache interface
////////////////////////////////////////////////////////////////////////

// Insert the supplied value into the cache, overwriting any previous entry for
// the given key. The value must be non-nil.
// Also returns a slice of ValueType evicted by the new inserted entry.
func (c *Cache) Insert(
	key string,
	value ValueType) ([]ValueType, error) {
	if value == nil {
		return nil, ErrInvalidEntry
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	valueSize := value.Size()
	if valueSize > c.maxSize {
		return nil, ErrInvalidEntrySize
	}

	kind := Insert
	e, ok := c.index[key]
	if ok {
		// Update an entry if already exist.
		kind = Replace
		replaced := e.Value.(entry)
		c.currentSize -= replaced.size
		c.currentSize += valueSize
		e.Value = entry{key, value, valueSize}
		c.entries.MoveToFront(e)
		c.notifySizeChange(replaced.Value, -int64(replaced.size), Replace)
	} else {
		// Add the entry if already doesn't exist.
		e := c.entries.PushFront(entry{key, value, valueSize})
		c.index[key] = e
		c.currentSize += valueSize
	}
	c.notifySizeChange(value, int64(valueSize), kind)

	var evictedValues []ValueType
	// Evict until we're at or below maxSize.
	for c.currentSize > c.maxSize {
		evictedValues = append(evictedValues, c.evictOne())
	}

	return evictedValues, nil
}

// eraseInternal removes any entry for the supplied key from the cache without acquiring locks.
// It returns the value of the erased key, or nil if not present.
// LOCKS_REQUIRED(c.mu)
func (c *Cache) eraseInternal(key string) (value ValueType) {
	e, ok := c.index[key]
	if !ok {
		return
	}

	deletedEntry := e.Value.(entry)
	c.currentSize -= deletedEntry.size

	delete(c.index, key)
	c.entries.Remove(e)
	c.notifySizeChange(deletedEntry.Value, -int64(deletedEntry.size), Erase)

	return deletedEntry.Value
}

// eraseKeys removes a list of keys from the cache.
func (c *Cache) eraseKeys(keys []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, key := range keys {
		c.eraseInternal(key)
	}
}

// Erase any entry for the supplied key, also returns the value of erased key.
func (c *Cache) Erase(key string) (value ValueType) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.eraseInternal(key)
}

// LookUp a previously-inserted value for the given key. Return nil if no
// value is present.
func (c *Cache) LookUp(key string) (value ValueType) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Consult the index.
	e, ok := c.index[key]
	if !ok {
		return
	}
	// This is now the most recently used entry.
	c.entries.MoveToFront(e)

	// Return the value.
	return e.Value.(entry).Value
}

// LookUpWithoutChangingOrder looks up previously-inserted value for a given key
// without changing the order of entries in the cache. Return nil if no value
// is present.
//
// Note: Because this look up doesn't change the order, it only acquires and
// releases read lock.
func (c *Cache) LookUpWithoutChangingOrder(key string) (value ValueType) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Consult the index.
	e, ok := c.index[key]
	if !ok {
		return
	}

	// Return the value.
	return e.Value.(entry).Value
}

// UpdateWithoutChangingOrder updates entry with the given key in cache with
// given value without changing order of entries in cache, returning error if an
// entry with given key doesn't exist. Also, the size of value for entry
// shouldn't be updated with this method (use c.Insert for updating size).
func (c *Cache) UpdateWithoutChangingOrder(
	key string,
	value ValueType) error {
	if value == nil {
		return ErrInvalidEntry
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.index[key]
	if !ok {
		return ErrEntryNotExist
	}

	ent := e.Value.(entry)
	if value.Size() != ent.size {
		return ErrInvalidUpdateEntrySize
	}

	e.Value = entry{key, value, ent.size}
	c.index[key] = e
	// The size stays the same, but the value it is accounted to changes.
	c.notifySizeChange(ent.Value, -int64(ent.size), Swap)
	c.notifySizeChange(value, int64(ent.size), Swap)

	return nil
}

// UpdateSize updates the currentSize accounting when an entry's size has changed.
// This is needed for entries whose size grows incrementally (e.g., sparse files).
// Eviction is deferred until the next Insert() call.
// The entry's order in the LRU is not changed.
func (c *Cache) UpdateSize(key string, sizeDelta uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.index[key]
	if !ok {
		return ErrEntryNotExist
	}

	ent := e.Value.(entry)
	ent.size += sizeDelta
	e.Value = ent

	// Update currentSize accounting
	// Note: This may temporarily violate currentSize <= maxSize invariant
	// Eviction will happen on the next Insert() call
	c.currentSize += sizeDelta
	c.notifySizeChange(ent.Value, int64(sizeDelta), Grow)

	return nil
}

func (c *Cache) EraseEntriesWithGivenPrefix(prefix string) {
	c.mu.RLock()
	var keysToDelete []string
	for key := range c.index {
		if strings.HasPrefix(key, prefix) {
			keysToDelete = append(keysToDelete, key)
		}
	}
	c.mu.RUnlock()

	if len(keysToDelete) > 0 {
		c.eraseKeys(keysToDelete)
	}
}
