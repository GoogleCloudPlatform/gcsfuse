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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testPoolBlockSizeBytes = 4096
	hugeBlockSizeBytes     = 1 << 60 // Exceeds user virtual address space (including LA57) so mmap fails deterministically.
)

func newTestBudget(initialBytes int64) *atomic.Int64 {
	b := &atomic.Int64{}
	b.Store(initialBytes)
	return b
}

func newTestMmapBufferPool(t *testing.T, blockSizeBytes int64, maxBlocksPerFile int64, budget *atomic.Int64) *MmapBufferPool {
	t.Helper()
	pool, err := NewMmapBufferPool(blockSizeBytes, maxBlocksPerFile, budget)
	require.NoError(t, err)
	t.Cleanup(pool.Destroy)
	return pool
}

func TestNewMmapBufferPool_InvalidConfig(t *testing.T) {
	validBudget := newTestBudget(4 * testPoolBlockSizeBytes)
	testCases := []struct {
		name             string
		blockSizeBytes   int64
		maxBlocksPerFile int64
		budget           *atomic.Int64
	}{
		{
			name:             "zero_block_size",
			blockSizeBytes:   0,
			maxBlocksPerFile: 4,
			budget:           validBudget,
		},
		{
			name:             "negative_block_size",
			blockSizeBytes:   -1,
			maxBlocksPerFile: 4,
			budget:           validBudget,
		},
		{
			name:             "zero_max_blocks_per_file",
			blockSizeBytes:   testPoolBlockSizeBytes,
			maxBlocksPerFile: 0,
			budget:           validBudget,
		},
		{
			name:             "negative_max_blocks_per_file",
			blockSizeBytes:   testPoolBlockSizeBytes,
			maxBlocksPerFile: -1,
			budget:           validBudget,
		},
		{
			name:             "nil_global_byte_budget",
			blockSizeBytes:   testPoolBlockSizeBytes,
			maxBlocksPerFile: 4,
			budget:           nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pool, err := NewMmapBufferPool(tc.blockSizeBytes, tc.maxBlocksPerFile, tc.budget)

			require.Error(t, err)
			assert.Nil(t, pool)
		})
	}
}

func TestMmapBufferPool_Get_AllocatesFromMmap(t *testing.T) {
	testCases := []struct {
		name                string
		initialBudget       int64
		expectedFinalBudget int64
	}{
		{
			name:                "within_budget",
			initialBudget:       2 * testPoolBlockSizeBytes,
			expectedFinalBudget: testPoolBlockSizeBytes,
		},
		{
			name:                "overcommits_when_budget_exhausted",
			initialBudget:       0,
			expectedFinalBudget: -testPoolBlockSizeBytes,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			budget := newTestBudget(tc.initialBudget)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

			buf, err := pool.Get(testPoolBlockSizeBytes)

			require.NoError(t, err)
			defer pool.Put(buf)
			require.Len(t, buf, testPoolBlockSizeBytes)
			assert.Equal(t, testPoolBlockSizeBytes, cap(buf))
			assert.Equal(t, tc.expectedFinalBudget, budget.Load())
		})
	}
}

func TestMmapBufferPool_Get_ReusesCachedBlock(t *testing.T) {
	budget := newTestBudget(2 * testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	seedBuf, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	seedPtr := &seedBuf[0]
	pool.Put(seedBuf)

	reused, err := pool.Get(testPoolBlockSizeBytes)

	require.NoError(t, err)
	defer pool.Put(reused)
	require.Len(t, reused, testPoolBlockSizeBytes)
	assert.Same(t, seedPtr, &reused[0])
	assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
	assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_Get_AnyPositiveSizeReturnsBlock(t *testing.T) {
	testCases := []struct {
		name    string
		reqSize int
	}{
		{
			name:    "smaller_size",
			reqSize: testPoolBlockSizeBytes / 2,
		},
		{
			name:    "larger_size",
			reqSize: testPoolBlockSizeBytes * 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			budget := newTestBudget(2 * testPoolBlockSizeBytes)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

			buf, err := pool.Get(tc.reqSize)

			require.NoError(t, err)
			defer pool.Put(buf)
			require.Len(t, buf, testPoolBlockSizeBytes)
			assert.Equal(t, testPoolBlockSizeBytes, cap(buf))
			assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
			assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
		})
	}
}

func TestMmapBufferPool_Get_InvalidSizeReturnsError(t *testing.T) {
	testCases := []struct {
		name string
		size int
	}{
		{name: "zero", size: 0},
		{name: "negative", size: -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			budget := newTestBudget(2 * testPoolBlockSizeBytes)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
			cached, err := pool.Get(testPoolBlockSizeBytes)
			require.NoError(t, err)
			pool.Put(cached)

			buf, err := pool.Get(tc.size)

			require.Error(t, err)
			assert.Nil(t, buf)
			assert.Equal(t, 1, len(pool.freeBlocksCh))
			assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
		})
	}
}

func TestMmapBufferPool_Get_MmapFailureRestoresBudget(t *testing.T) {
	const initialBudget = int64(2 * hugeBlockSizeBytes)
	budget := newTestBudget(initialBudget)
	pool := newTestMmapBufferPool(t, hugeBlockSizeBytes, 2, budget)

	buf, err := pool.Get(hugeBlockSizeBytes)

	require.Error(t, err)
	assert.Nil(t, buf)
	assert.ErrorContains(t, err, "mmap error")
	assert.Equal(t, initialBudget, budget.Load())
	assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_TryGet_AllocatesWhenBudgetSufficient(t *testing.T) {
	budget := newTestBudget(testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

	buf, ok, err := pool.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	require.True(t, ok)
	defer pool.Put(buf)
	require.Len(t, buf, testPoolBlockSizeBytes)
	assert.Equal(t, testPoolBlockSizeBytes, cap(buf))
	assert.Equal(t, int64(0), budget.Load())
	assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_TryGet_ReturnsFalseWhenBudgetInsufficient(t *testing.T) {
	const initialBudget = int64(testPoolBlockSizeBytes - 1)
	budget := newTestBudget(initialBudget)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

	buf, ok, err := pool.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, buf)
	assert.Equal(t, initialBudget, budget.Load())
	assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_TryGet_ReturnsFalseWhenPerWriterLimitReached(t *testing.T) {
	budget := newTestBudget(4 * testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	buf1, ok, err := pool.TryGet(testPoolBlockSizeBytes)
	require.NoError(t, err)
	require.True(t, ok)
	defer pool.Put(buf1)
	buf2, ok, err := pool.TryGet(testPoolBlockSizeBytes)
	require.NoError(t, err)
	require.True(t, ok)
	defer pool.Put(buf2)

	buf3, ok, err := pool.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, buf3)
	assert.Equal(t, int64(2), pool.allocatedBlocks.Load())
	assert.Equal(t, int64(2*testPoolBlockSizeBytes), budget.Load())
}

func TestMmapBufferPool_TryGet_ReusesCachedBlockWhenLimitsReached(t *testing.T) {
	budget := newTestBudget(testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 1, budget)
	seedBuf, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	seedPtr := &seedBuf[0]
	pool.Put(seedBuf)

	reused, ok, err := pool.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	require.True(t, ok)
	defer pool.Put(reused)
	require.Len(t, reused, testPoolBlockSizeBytes)
	assert.Same(t, seedPtr, &reused[0])
	assert.Equal(t, int64(0), budget.Load())
	assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_TryGet_AnyPositiveSizeReturnsBlock(t *testing.T) {
	testCases := []struct {
		name    string
		reqSize int
	}{
		{
			name:    "smaller_size",
			reqSize: testPoolBlockSizeBytes / 2,
		},
		{
			name:    "larger_size",
			reqSize: testPoolBlockSizeBytes * 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			budget := newTestBudget(2 * testPoolBlockSizeBytes)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

			buf, ok, err := pool.TryGet(tc.reqSize)

			require.NoError(t, err)
			require.True(t, ok)
			defer pool.Put(buf)
			require.Len(t, buf, testPoolBlockSizeBytes)
			assert.Equal(t, testPoolBlockSizeBytes, cap(buf))
			assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
			assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
		})
	}
}

func TestMmapBufferPool_TryGet_InvalidSizeReturnsError(t *testing.T) {
	testCases := []struct {
		name string
		size int
	}{
		{name: "zero", size: 0},
		{name: "negative", size: -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			budget := newTestBudget(2 * testPoolBlockSizeBytes)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
			cached, err := pool.Get(testPoolBlockSizeBytes)
			require.NoError(t, err)
			pool.Put(cached)

			buf, ok, err := pool.TryGet(tc.size)

			require.Error(t, err)
			assert.False(t, ok)
			assert.Nil(t, buf)
			assert.Equal(t, 1, len(pool.freeBlocksCh))
			assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
		})
	}
}

func TestMmapBufferPool_TryGet_MmapFailureRestoresBudget(t *testing.T) {
	const initialBudget = int64(2 * hugeBlockSizeBytes)
	budget := newTestBudget(initialBudget)
	pool := newTestMmapBufferPool(t, hugeBlockSizeBytes, 2, budget)

	buf, ok, err := pool.TryGet(hugeBlockSizeBytes)

	require.Error(t, err)
	assert.False(t, ok)
	assert.Nil(t, buf)
	assert.ErrorContains(t, err, "mmap error")
	assert.Equal(t, initialBudget, budget.Load())
	assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_Put_CachesBlock(t *testing.T) {
	budget := newTestBudget(2 * testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	buf, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)

	pool.Put(buf)

	assert.Equal(t, 1, len(pool.freeBlocksCh))
	assert.Equal(t, int64(testPoolBlockSizeBytes), budget.Load())
	assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
}

func TestMmapBufferPool_Put_UnmapsWhenFreeChannelIsFull(t *testing.T) {
	budget := newTestBudget(3 * testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 1, budget)
	buf1, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	buf2, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	pool.Put(buf1)

	pool.Put(buf2)

	assert.Equal(t, 1, len(pool.freeBlocksCh))
	assert.Equal(t, int64(1), pool.allocatedBlocks.Load())
	assert.Equal(t, int64(2*testPoolBlockSizeBytes), budget.Load())
}

func TestMmapBufferPool_Put_RestoresSliceLength(t *testing.T) {
	budget := newTestBudget(2 * testPoolBlockSizeBytes)
	pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	buf, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	bufPtr := &buf[0]
	pool.Put(buf[:5])

	reused, err := pool.Get(testPoolBlockSizeBytes)

	require.NoError(t, err)
	defer pool.Put(reused)
	require.Len(t, reused, testPoolBlockSizeBytes)
	assert.Same(t, bufPtr, &reused[0])
}

func TestMmapBufferPool_Put_DoesNotCacheUnexpectedCapacity(t *testing.T) {
	testCases := []struct {
		name string
		buf  []byte
	}{
		{name: "nil_slice", buf: nil},
		{name: "mismatched_capacity", buf: make([]byte, 2*testPoolBlockSizeBytes)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			const initialBudget = int64(2 * testPoolBlockSizeBytes)
			budget := newTestBudget(initialBudget)
			pool := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

			pool.Put(tc.buf)

			assert.Equal(t, 0, len(pool.freeBlocksCh))
			assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
			assert.Equal(t, initialBudget, budget.Load())
		})
	}
}

func TestMmapBufferPool_Destroy_DrainsCachedBlocksAndIsIdempotent(t *testing.T) {
	const initialBudget = int64(4 * testPoolBlockSizeBytes)
	budget := newTestBudget(initialBudget)
	pool, err := NewMmapBufferPool(testPoolBlockSizeBytes, 3, budget)
	require.NoError(t, err)
	buf1, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	buf2, err := pool.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	pool.Put(buf1)
	pool.Put(buf2)

	pool.Destroy()
	pool.Destroy()

	assert.Equal(t, 0, len(pool.freeBlocksCh))
	assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
	assert.Equal(t, initialBudget, budget.Load())
}

func TestMmapBufferPool_ConcurrentAccessConservesGlobalBudget(t *testing.T) {
	const (
		initialBudget    = int64(2 * testPoolBlockSizeBytes)
		numWorkers       = 4
		maxBlocksPerFile = 2
		iterations       = 20
	)
	budget := newTestBudget(initialBudget)
	pool, err := NewMmapBufferPool(testPoolBlockSizeBytes, maxBlocksPerFile, budget)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for workerID := range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iterations {
				if workerID == 0 {
					buf, err := pool.Get(testPoolBlockSizeBytes)
					if !assert.NoError(t, err) {
						return
					}
					pool.Put(buf)
				} else {
					buf, ok, err := pool.TryGet(testPoolBlockSizeBytes)
					if !assert.NoError(t, err) {
						return
					}
					if ok {
						pool.Put(buf)
					}
				}
			}
		}()
	}
	wg.Wait()
	pool.Destroy()

	assert.Equal(t, 0, len(pool.freeBlocksCh))
	assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
	assert.Equal(t, initialBudget, budget.Load())
}

func TestMmapBufferPool_MultiplePools_TryGetThrottledWhenBudgetExhausted(t *testing.T) {
	budget := newTestBudget(testPoolBlockSizeBytes)
	pool1 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	pool2 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	p1Buf, err := pool1.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	defer pool1.Put(p1Buf)

	p2Buf, ok, err := pool2.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, p2Buf)
	assert.Equal(t, int64(0), budget.Load())
}

func TestMmapBufferPool_MultiplePools_GetOvercommitsWhenBudgetExhausted(t *testing.T) {
	budget := newTestBudget(0)
	pool1 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	pool2 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)

	p1Buf, err1 := pool1.Get(testPoolBlockSizeBytes)
	p2Buf, err2 := pool2.Get(testPoolBlockSizeBytes)

	require.NoError(t, err1)
	require.NoError(t, err2)
	defer pool1.Put(p1Buf)
	defer pool2.Put(p2Buf)
	require.Len(t, p1Buf, testPoolBlockSizeBytes)
	require.Len(t, p2Buf, testPoolBlockSizeBytes)
	assert.Equal(t, int64(-2*testPoolBlockSizeBytes), budget.Load())
}

func TestMmapBufferPool_MultiplePools_DestroyReleasesBudgetForOtherPool(t *testing.T) {
	budget := newTestBudget(testPoolBlockSizeBytes)
	pool1 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	pool2 := newTestMmapBufferPool(t, testPoolBlockSizeBytes, 2, budget)
	p1Buf, err := pool1.Get(testPoolBlockSizeBytes)
	require.NoError(t, err)
	pool1.Put(p1Buf)

	pool1.Destroy()
	p2Buf, ok, err := pool2.TryGet(testPoolBlockSizeBytes)

	require.NoError(t, err)
	require.True(t, ok)
	defer pool2.Put(p2Buf)
	assert.Equal(t, int64(0), budget.Load())
}

func TestMmapBufferPool_MultiplePools_ConcurrentTryGetConservesGlobalBudget(t *testing.T) {
	const (
		initialBudget    = int64(2 * testPoolBlockSizeBytes)
		numPools         = 4
		maxBlocksPerFile = 2
		iterations       = 20
	)
	budget := newTestBudget(initialBudget)
	pools := make([]*MmapBufferPool, numPools)
	for i := range numPools {
		pools[i] = newTestMmapBufferPool(t, testPoolBlockSizeBytes, maxBlocksPerFile, budget)
	}

	var wg sync.WaitGroup
	for _, pool := range pools {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iterations {
				buf, ok, err := pool.TryGet(testPoolBlockSizeBytes)
				if !assert.NoError(t, err) {
					return
				}
				assert.GreaterOrEqual(t, budget.Load(), int64(0))
				assert.LessOrEqual(t, pool.allocatedBlocks.Load(), int64(maxBlocksPerFile))
				if ok {
					pool.Put(buf)
					pool.Destroy()
				}
			}
		}()
	}
	wg.Wait()

	for _, pool := range pools {
		assert.Equal(t, 0, len(pool.freeBlocksCh))
		assert.Equal(t, int64(0), pool.allocatedBlocks.Load())
	}
	assert.Equal(t, initialBudget, budget.Load())
}
