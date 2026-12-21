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

package block

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"time"

	"cloud.google.com/go/storage/experimental"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"golang.org/x/time/rate"
)

const sizeMismatchLogInterval = 10 * time.Second

// sizeMismatchLogLimiter rate-limits Get size-mismatch warnings across all
// MmapBufferPool instances in the mount process to at most one per
// sizeMismatchLogInterval.
var sizeMismatchLogLimiter = rate.NewLimiter(rate.Every(sizeMismatchLogInterval), 1)

var _ experimental.BufferPool = (*MmapBufferPool)(nil)

// MmapBufferPool is an mmap-backed implementation of experimental.BufferPool.
//
// Each Go SDK storage.Writer gets its own MmapBufferPool with a bounded block
// cache (capacity maxBlocksPerFile) enforced on TryGet while sharing the
// mount-wide globalByteBudget across active uploads. Concurrent Get, TryGet,
// and Put calls are safe without a mutex. Callers must always invoke
// Writer.Close or Writer.Abort before Destroy on every path (including Write
// errors and context cancellation).
type MmapBufferPool struct {
	blockSizeBytes   int64
	maxBlocksPerFile int64
	allocatedBlocks  atomic.Int64
	globalByteBudget *atomic.Int64
	freeBlocksCh     chan []byte
}

// NewMmapBufferPool creates an MmapBufferPool that caches up to
// maxBlocksPerFile blocks of blockSizeBytes bytes, enforces maxBlocksPerFile
// on TryGet, and tracks allocations against globalByteBudget.
func NewMmapBufferPool(blockSizeBytes int64, maxBlocksPerFile int64, globalByteBudget *atomic.Int64) (*MmapBufferPool, error) {
	if blockSizeBytes <= 0 || maxBlocksPerFile <= 0 {
		return nil, fmt.Errorf("invalid configuration for MmapBufferPool, blockSizeBytes: %d, maxBlocksPerFile: %d", blockSizeBytes, maxBlocksPerFile)
	}
	if globalByteBudget == nil {
		return nil, fmt.Errorf("invalid configuration for MmapBufferPool: globalByteBudget must not be nil")
	}
	return &MmapBufferPool{
		blockSizeBytes:   blockSizeBytes,
		maxBlocksPerFile: maxBlocksPerFile,
		globalByteBudget: globalByteBudget,
		freeBlocksCh:     make(chan []byte, maxBlocksPerFile),
	}, nil
}

// Get always returns a blockSizeBytes slice for any size > 0 (reusing a cached
// block or allocating via mmap), regardless of maxBlocksPerFile or
// globalByteBudget, so a writer never deadlocks or fails to make forward
// progress. Any size > 0 is accepted rather than requiring
// size == blockSizeBytes because the Go SDK's parallelWriter trims larger
// buffers to the remaining part size and uses multiple blocks for larger parts
// (avoiding upload failures if the server ever assigns a different PartSize).
func (p *MmapBufferPool) Get(size int) ([]byte, error) {
	if size <= 0 {
		return nil, fmt.Errorf("MmapBufferPool.Get: invalid size %d", size)
	}
	if int64(size) != p.blockSizeBytes && sizeMismatchLogLimiter.Allow() {
		logger.Warnf("MmapBufferPool.Get: requested size %d differs from pool block size %d, returning %d-byte block", size, p.blockSizeBytes, p.blockSizeBytes)
	}

	select {
	case buf := <-p.freeBlocksCh:
		return buf, nil
	default:
	}

	p.allocatedBlocks.Add(1)
	p.globalByteBudget.Add(-p.blockSizeBytes)
	return p.mmapBlock()
}

// TryGet returns a blockSizeBytes slice for any size > 0 by reusing a cached
// block or allocating via mmap only when fewer than maxBlocksPerFile blocks are
// allocated for this writer and at least blockSizeBytes remain in
// globalByteBudget, throttling concurrency when either limit is reached. As
// with Get, any size > 0 is accepted because the Go SDK trims larger buffers
// and handles multi-block parts.
func (p *MmapBufferPool) TryGet(size int) ([]byte, bool, error) {
	if size <= 0 {
		return nil, false, fmt.Errorf("MmapBufferPool.TryGet: invalid size %d", size)
	}

	select {
	case buf := <-p.freeBlocksCh:
		return buf, true, nil
	default:
	}

	if !p.tryReserveBlock() {
		return nil, false, nil
	}

	buf, err := p.mmapBlock()
	if err != nil {
		return nil, false, err
	}
	return buf, true, nil
}

// Put restores buf to its full capacity and caches it in freeBlocksCh via a
// non-blocking send for reuse until Destroy is called (avoiding per-segment
// mmap/munmap thrashing under memory pressure). Buffers with unexpected
// capacity are logged, unmapped, and released without caching. If freeBlocksCh
// is full, Put unmaps the block and releases its budget.
func (p *MmapBufferPool) Put(buf []byte) {
	if int64(cap(buf)) != p.blockSizeBytes {
		logger.Warnf("MmapBufferPool.Put: unexpected buffer capacity %d (expected %d)", cap(buf), p.blockSizeBytes)
		p.unmapAndRelease(buf)
		return
	}
	buf = buf[:cap(buf)]
	select {
	case p.freeBlocksCh <- buf:
	default:
		// In normal operation this won't happen since Get only allocates once
		// for the first block and TryGet enforces maxBlocksPerFile; unmap as a
		// fallback if Get ever overcommits beyond maxBlocksPerFile.
		p.unmapAndRelease(buf)
	}
}

// Destroy unmaps all cached blocks and returns their bytes to globalByteBudget.
// Must be called only after Writer.Close or Writer.Abort returns (even on Write
// errors or context cancellation). Safe to call multiple times.
func (p *MmapBufferPool) Destroy() {
	for {
		select {
		case buf := <-p.freeBlocksCh:
			p.unmapAndRelease(buf)
		default:
			if remaining := p.allocatedBlocks.Load(); remaining != 0 {
				logger.Warnf("MmapBufferPool.Destroy: %d block(s) still allocated", remaining)
			}
			return
		}
	}
}

func (p *MmapBufferPool) unmapAndRelease(buf []byte) {
	if err := syscall.Munmap(buf[:cap(buf)]); err != nil {
		logger.Errorf("MmapBufferPool: munmap error: %v", err)
		return
	}
	p.allocatedBlocks.Add(-1)
	p.globalByteBudget.Add(int64(cap(buf)))
}

func (p *MmapBufferPool) tryReserveBlock() bool {
	for {
		cur := p.allocatedBlocks.Load()
		if cur >= p.maxBlocksPerFile {
			return false
		}
		if p.allocatedBlocks.CompareAndSwap(cur, cur+1) {
			break
		}
	}

	for {
		cur := p.globalByteBudget.Load()
		if cur < p.blockSizeBytes {
			p.allocatedBlocks.Add(-1)
			return false
		}
		if p.globalByteBudget.CompareAndSwap(cur, cur-p.blockSizeBytes) {
			return true
		}
	}
}

func (p *MmapBufferPool) mmapBlock() ([]byte, error) {
	prot, flags := syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE
	buf, err := syscall.Mmap(-1, 0, int(p.blockSizeBytes), prot, flags)
	if err != nil {
		p.allocatedBlocks.Add(-1)
		remaining := p.globalByteBudget.Add(p.blockSizeBytes)
		logger.Errorf("MmapBufferPool: mmap failed (%d bytes): %v (remaining budget: %d bytes)", p.blockSizeBytes, err, remaining)
		return nil, fmt.Errorf("mmap error: %w", err)
	}
	return buf, nil
}
