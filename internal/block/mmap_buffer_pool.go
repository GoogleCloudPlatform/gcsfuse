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
)

const throttleLogInterval = 10 * time.Second

var _ experimental.BufferPool = (*MmapBufferPool)(nil)

// MmapBufferPool is an mmap-backed implementation of experimental.BufferPool.
//
// Each Go SDK storage.Writer gets its own MmapBufferPool while sharing the
// mount-wide globalByteBudget and lastThrottleLogUnixNano across active
// uploads. Concurrent Get, TryGet, and Put calls are safe without a mutex.
// Callers must always invoke Writer.Close or Writer.Abort before Destroy on
// every path (including Write errors and context cancellation).
type MmapBufferPool struct {
	blockSizeBytes          int
	globalByteBudget        *atomic.Int64
	freeBlocksCh            chan []byte
	lastThrottleLogUnixNano *atomic.Int64
}

// NewMmapBufferPool creates an MmapBufferPool that caches up to
// maxBlocksPerFile free blocks (the per-writer concurrency bound enforced by
// the Go SDK), tracks allocations against globalByteBudget, and rate-limits
// mount-wide TryGet throttling logs via lastThrottleLogUnixNano.
func NewMmapBufferPool(blockSizeBytes int, maxBlocksPerFile int, globalByteBudget *atomic.Int64, lastThrottleLogUnixNano *atomic.Int64) (*MmapBufferPool, error) {
	if blockSizeBytes <= 0 || maxBlocksPerFile <= 0 {
		return nil, fmt.Errorf("invalid configuration for MmapBufferPool, blockSizeBytes: %d, maxBlocksPerFile: %d", blockSizeBytes, maxBlocksPerFile)
	}
	if globalByteBudget == nil {
		return nil, fmt.Errorf("invalid configuration for MmapBufferPool: globalByteBudget must not be nil")
	}
	if lastThrottleLogUnixNano == nil {
		return nil, fmt.Errorf("invalid configuration for MmapBufferPool: lastThrottleLogUnixNano must not be nil")
	}
	return &MmapBufferPool{
		blockSizeBytes:          blockSizeBytes,
		globalByteBudget:        globalByteBudget,
		freeBlocksCh:            make(chan []byte, maxBlocksPerFile),
		lastThrottleLogUnixNano: lastThrottleLogUnixNano,
	}, nil
}

// Get always returns a blockSizeBytes slice for any maxSize > 0 (reusing a
// cached block or allocating via mmap), even if globalByteBudget goes
// negative, so a writer never deadlocks.
func (p *MmapBufferPool) Get(maxSize int) ([]byte, error) {
	if maxSize <= 0 {
		return nil, fmt.Errorf("MmapBufferPool.Get: invalid maxSize %d", maxSize)
	}

	select {
	case buf := <-p.freeBlocksCh:
		return buf, nil
	default:
	}

	blockBytes := int64(p.blockSizeBytes)
	p.globalByteBudget.Add(-blockBytes)
	buf, err := mmapBytes(p.blockSizeBytes)
	if err != nil {
		remaining := p.globalByteBudget.Add(blockBytes)
		logger.Errorf("MmapBufferPool.Get: mmap failed (%d bytes): %v (remaining budget: %d bytes)", p.blockSizeBytes, err, remaining)
		return nil, err
	}
	return buf, nil
}

// TryGet returns a blockSizeBytes slice for any maxSize > 0 by reusing a
// cached block or allocating via mmap only when at least blockSizeBytes remain
// in globalByteBudget, throttling concurrency when the global memory limit is
// reached.
func (p *MmapBufferPool) TryGet(maxSize int) ([]byte, bool, error) {
	if maxSize <= 0 {
		return nil, false, fmt.Errorf("MmapBufferPool.TryGet: invalid maxSize %d", maxSize)
	}

	select {
	case buf := <-p.freeBlocksCh:
		return buf, true, nil
	default:
	}

	if !p.tryReserveBudget() {
		p.logThrottled()
		return nil, false, nil
	}

	buf, err := mmapBytes(p.blockSizeBytes)
	if err != nil {
		remaining := p.globalByteBudget.Add(int64(p.blockSizeBytes))
		logger.Errorf("MmapBufferPool.TryGet: mmap failed (%d bytes): %v (remaining budget: %d bytes)", p.blockSizeBytes, err, remaining)
		return nil, false, err
	}
	return buf, true, nil
}

// Put restores buf to full block length and caches it in freeBlocksCh via a
// non-blocking send for reuse until Destroy is called (avoiding per-segment
// mmap/munmap thrashing under memory pressure). If freeBlocksCh is full, Put
// logs a warning and immediately unmaps the block. Buffers with unexpected
// capacity are logged and ignored.
func (p *MmapBufferPool) Put(buf []byte) {
	if cap(buf) != p.blockSizeBytes {
		logger.Warnf("MmapBufferPool.Put: ignoring buffer with unexpected capacity %d (expected %d)", cap(buf), p.blockSizeBytes)
		return
	}

	buf = buf[:p.blockSizeBytes]
	select {
	case p.freeBlocksCh <- buf:
	default:
		logger.Warnf("MmapBufferPool.Put: freeBlocksCh full (capacity %d), unmapping block", cap(p.freeBlocksCh))
		p.unmapAndRelease(buf)
	}
}

// Destroy drains freeBlocksCh, unmaps all cached blocks, and returns their
// bytes to globalByteBudget. Writer.Close and Writer.Abort guarantee all
// in-flight blocks are returned via Put before returning, so callers must
// always invoke Close or Abort before Destroy on every path (including Write
// errors and context cancellation). Safe to call multiple times.
func (p *MmapBufferPool) Destroy() {
	for {
		select {
		case buf := <-p.freeBlocksCh:
			p.unmapAndRelease(buf)
		default:
			return
		}
	}
}

func (p *MmapBufferPool) unmapAndRelease(buf []byte) {
	if err := syscall.Munmap(buf[:cap(buf)]); err != nil {
		logger.Errorf("MmapBufferPool: munmap error: %v", err)
		return
	}
	p.globalByteBudget.Add(int64(p.blockSizeBytes))
}

func (p *MmapBufferPool) tryReserveBudget() bool {
	blockBytes := int64(p.blockSizeBytes)
	for {
		cur := p.globalByteBudget.Load()
		if cur < blockBytes {
			return false
		}
		if p.globalByteBudget.CompareAndSwap(cur, cur-blockBytes) {
			return true
		}
	}
}

func (p *MmapBufferPool) logThrottled() {
	now := time.Now().UnixNano()
	last := p.lastThrottleLogUnixNano.Load()
	if now-last >= int64(throttleLogInterval) && p.lastThrottleLogUnixNano.CompareAndSwap(last, now) {
		logger.Warnf("MmapBufferPool.TryGet: global memory budget exhausted (remaining: %d bytes), throttling parallel upload concurrency", p.globalByteBudget.Load())
	}
}

func mmapBytes(size int) ([]byte, error) {
	prot, flags := syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE
	buf, err := syscall.Mmap(-1, 0, size, prot, flags)
	if err != nil {
		return nil, fmt.Errorf("mmap error: %w", err)
	}
	return buf, nil
}
