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

package kernel_readers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/buffer"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type KernelMRDReaderTest struct {
	suite.Suite
	object      *gcs.MinObject
	bucket      *storage.TestifyMockBucket
	cache       *lru.Cache
	inodeID     fuseops.InodeID
	config      *cfg.Config
	mrdInstance *gcsx.MrdInstance
	reader      *KernelMRDReader
}

func TestKernelMRDReaderTestSuite(t *testing.T) {
	suite.Run(t, new(KernelMRDReaderTest))
}

func (t *KernelMRDReaderTest) SetupTest() {
	t.object = &gcs.MinObject{
		Name:       "foo",
		Size:       1024 * gcsx.MiB,
		Generation: 1234,
	}
	t.bucket = new(storage.TestifyMockBucket)
	t.cache = lru.NewCache(2)
	t.inodeID = 100
	t.config = &cfg.Config{Mrd: cfg.MrdConfig{PoolSize: 1}}

	t.mrdInstance = gcsx.NewMrdInstance(t.object, t.bucket, t.cache, t.inodeID, t.config)
	t.reader = NewKernelMRDReader(t.mrdInstance, metrics.NewNoopMetrics())
}

func (t *KernelMRDReaderTest) TestNewKernelMRDReader() {
	assert.NotNil(t.T(), t.reader)
	assert.Equal(t.T(), t.mrdInstance, t.reader.mrdInstance)
}

func (t *KernelMRDReaderTest) TestReadAt_EmptyBuffer() {
	req := &gcsx.ReadRequest{
		Buffer: []byte{},
		Offset: 0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), 0, resp.Size)
}

func (t *KernelMRDReaderTest) TestReadAt_Success() {
	data := []byte("hello world")
	fakeMRD := fake.NewFakeMultiRangeDownloader(t.object, data)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	req := &gcsx.ReadRequest{
		Buffer: make([]byte, 5),
		Offset: 0,
	}
	// Verify initial refCount
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), 5, resp.Size)
	assert.Equal(t.T(), "hello", string(req.Buffer))
	// Verify refCount incremented
	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
}

func (t *KernelMRDReaderTest) TestReadAt_MultipleCalls() {
	data := []byte("hello world")
	fakeMRD := fake.NewFakeMultiRangeDownloader(t.object, data)
	// Expect NewMultiRangeDownloader only once because subsequent reads reuse the instance/pool
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	req := &gcsx.ReadRequest{
		Buffer: make([]byte, 5),
		Offset: 0,
	}

	// First call
	_, err := t.reader.ReadAt(context.Background(), req)
	assert.NoError(t.T(), err)

	// Second call
	_, err = t.reader.ReadAt(context.Background(), req)
	assert.NoError(t.T(), err)

	// Verify refCount is still 1
	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
}

func (t *KernelMRDReaderTest) TestReadAt_NilMrdInstance() {
	t.reader.mrdInstance = nil
	req := &gcsx.ReadRequest{
		Buffer: make([]byte, 5),
		Offset: 0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.Error(t.T(), err)
	assert.Contains(t.T(), err.Error(), "mrdInstance is nil")
	assert.Equal(t.T(), 0, resp.Size)
}

func (t *KernelMRDReaderTest) TestReadAt_ShortRead_NoRetry() {
	data := []byte("hello world")
	// MRD returns short read.
	fakeMRD := fake.NewFakeMultiRangeDownloaderWithShortRead(t.object, data)
	// Expectation:
	// 1. Read calls ensureMRDPool -> NewMRDPool -> NewMultiRangeDownloader. Returns fakeMRD.
	// 2. Read returns short read.
	// 3. isShortRead returns false because err is nil.
	// 4. ReadAt returns the short read without retrying.
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	buf := make([]byte, len(data))
	req := &gcsx.ReadRequest{Buffer: buf, Offset: 0}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), 5, resp.Size) // Short read size
	assert.Equal(t.T(), "hello", string(buf[:5]))
	// Verify refCount incremented (only once)
	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_OutOfRange_TriggersRetry() {
	data := []byte("hello world")
	// First MRD returns OutOfRange error.
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	fakeMRD1 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, outOfRangeErr)
	// Second MRD returns full read.
	fakeMRD2 := fake.NewFakeMultiRangeDownloader(t.object, data)
	// Expectation:
	// 1. Initial Read calls ensureMRDPool -> NewMRDPool -> NewMultiRangeDownloader. Returns fakeMRD1.
	// 2. Read returns OutOfRange. isShortRead detects this as recoverable.
	// 3. ReadAt calls RecreateMRD -> NewMRDPool -> NewMultiRangeDownloader. Returns fakeMRD2.
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD2, nil).Once()
	// Create the ReadRequest.
	buf := make([]byte, len(data))
	req := &gcsx.ReadRequest{
		Buffer: buf,
		Offset: 0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), len(data), resp.Size)
	assert.Equal(t.T(), string(data), string(buf))
	// Verify refCount incremented
	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_OutOfRange_RetryFails() {
	// First MRD returns OutOfRange error.
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	fakeMRD1 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, outOfRangeErr)
	// Second MRD returns Internal error.
	retryErr := status.Error(codes.Internal, "Internal error")
	fakeMRD2 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, retryErr)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD2, nil).Once()
	// Create the ReadRequest.
	buf := make([]byte, 10)
	req := &gcsx.ReadRequest{
		Buffer: buf,
		Offset: 0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	// Should return the error from the retry.
	assert.ErrorIs(t.T(), err, retryErr)
	assert.Equal(t.T(), 0, resp.Size)
	t.bucket.AssertExpectations(t.T())
}

func TestIsShortRead(t *testing.T) {
	testCases := []struct {
		name       string
		bytesRead  int
		bufferSize int
		err        error
		expected   bool
	}{
		{
			name:       "Full read, no error",
			bytesRead:  10,
			bufferSize: 10,
			err:        nil,
			expected:   false,
		},
		{
			name:       "Full read, error",
			bytesRead:  10,
			bufferSize: 10,
			err:        errors.New("error"),
			expected:   false,
		},
		{
			name:       "Short read, no error",
			bytesRead:  5,
			bufferSize: 10,
			err:        nil,
			expected:   false,
		},
		{
			name:       "Short read, OutOfRange",
			bytesRead:  0,
			bufferSize: 10,
			err:        status.Error(codes.OutOfRange, "out of range"),
			expected:   true,
		},
		{
			name:       "Short read, Wrapped OutOfRange",
			bytesRead:  0,
			bufferSize: 10,
			err:        fmt.Errorf("wrapped: %w", status.Error(codes.OutOfRange, "out of range")),
			expected:   true,
		},
		{
			name:       "Short read, Internal error",
			bytesRead:  5,
			bufferSize: 10,
			err:        status.Error(codes.Internal, "internal error"),
			expected:   false,
		},
		{
			name:       "Short read, Generic error",
			bytesRead:  5,
			bufferSize: 10,
			err:        errors.New("generic error"),
			expected:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, isShortRead(tc.bytesRead, tc.bufferSize, tc.err))
		})
	}
}

func (t *KernelMRDReaderTest) TestDestroy() {
	// Setup state where refCount is incremented
	t.reader.mrdInstanceInUse.Store(true)
	t.mrdInstance.IncrementRefCount()

	t.reader.Destroy()

	assert.Nil(t.T(), t.reader.mrdInstance)
	assert.False(t.T(), t.reader.mrdInstanceInUse.Load())
	// Verify refCount decremented
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())
	// Verify that calling Destroy again doesn't panic
	t.reader.Destroy()
}

func (t *KernelMRDReaderTest) TestReadAt_RecreateMRDFails_RetriesWithOldMRD() {
	// First MRD returns OutOfRange error.
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	fakeMRD1 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, outOfRangeErr)
	// Expectation:
	// 1. Initial Read calls ensureMRDPool -> NewMRDPool -> NewMultiRangeDownloader. Returns fakeMRD1.
	// 2. Read returns OutOfRange.
	// 3. ReadAt calls RecreateMRD -> NewMRDPool -> NewMultiRangeDownloader. Returns ERROR.
	// 4. ReadAt logs warning and retries with existing pool (fakeMRD1).
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(nil, errors.New("recreate failed")).Once()
	buf := make([]byte, 10)
	req := &gcsx.ReadRequest{
		Buffer: buf,
		Offset: 0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	// Assert
	// We verify that we didn't get the "recreate failed" error.
	assert.ErrorIs(t.T(), err, outOfRangeErr)
	assert.NotEqual(t.T(), "recreate failed", err.Error())
	// We expect 0 bytes to be read as OutOfRange returns 0 bytes.
	assert.Equal(t.T(), 0, resp.Size)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestDestroy_NoReadAt() {
	// Check initial refCount
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())
	// Capture logs
	var buf bytes.Buffer
	logger.SetOutput(&buf)
	defer logger.SetOutput(os.Stdout)

	// Act
	t.reader.Destroy()

	// Assert
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())
	assert.NotContains(t.T(), buf.String(), "MrdInstance::DecrementRefCount: Refcount cannot be negative")
}

func (t *KernelMRDReaderTest) TestReadAt_ContextCanceled() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := &gcsx.ReadRequest{
		Buffer: make([]byte, 10),
		Offset: 0,
	}
	// Use sleep to ensure context cancellation is detected before read completes
	fakeMRD := fake.NewFakeMultiRangeDownloaderWithSleep(t.object, []byte("data"), 100*time.Millisecond)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()

	resp, err := t.reader.ReadAt(ctx, req)

	assert.ErrorIs(t.T(), err, context.Canceled)
	assert.Equal(t.T(), 0, resp.Size)
}

// scriptedMRD delegates Add calls to a custom function for testing edge cases
// such as partial writes followed by OutOfRange or mid-flight cancellation.
type scriptedMRD struct {
	addFn func(output io.Writer, offset, length int64, callback func(int64, int64, error))
	wg    sync.WaitGroup
}

func (m *scriptedMRD) Add(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		m.addFn(output, offset, length, callback)
	}()
}

func (m *scriptedMRD) Close() error      { m.wg.Wait(); return nil }
func (m *scriptedMRD) Wait()             { m.wg.Wait() }
func (m *scriptedMRD) Error() error      { return nil }
func (m *scriptedMRD) GetHandle() []byte { return nil }

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_ZeroSize() {
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 8}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       0,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), 0, resp.Size)
	assert.Nil(t.T(), resp.Data)
	assert.Nil(t.T(), resp.Callback)
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())
	assert.Equal(t.T(), 0, pool.Idx)
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_Success() {
	data := []byte("abcdefghijklmno")
	fakeMRD := fake.NewFakeMultiRangeDownloader(t.object, data)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	pool := &buffer.FakeBufferPool{
		Buffers: [][]byte{
			make([]byte, 3),
			make([]byte, 2),
			make([]byte, 4),
		},
	}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     2,
		Size:       9,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	require.NoError(t.T(), err)
	assert.Equal(t.T(), 9, resp.Size)
	require.Len(t.T(), resp.Data, 3)
	assert.Equal(t.T(), "cde", string(resp.Data[0]))
	assert.Equal(t.T(), "fg", string(resp.Data[1]))
	assert.Equal(t.T(), "hijk", string(resp.Data[2]))
	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
	require.NotNil(t.T(), resp.Callback)
	resp.Callback()
	assert.Len(t.T(), pool.PutBuffers, 3)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_MultiMiB_FixedSizePool() {
	const readSize = 3*gcsx.MiB + 512*1024
	data := bytes.Repeat([]byte("0123456789abcdef"), readSize/16)
	fakeMRD := fake.NewFakeMultiRangeDownloader(t.object, data)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	pool := buffer.NewFixedSizePool()
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       readSize,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	require.NoError(t.T(), err)
	assert.Equal(t.T(), readSize, resp.Size)
	require.Len(t.T(), resp.Data, 4)
	assert.Len(t.T(), resp.Data[0], gcsx.MiB)
	assert.Len(t.T(), resp.Data[1], gcsx.MiB)
	assert.Len(t.T(), resp.Data[2], gcsx.MiB)
	assert.Len(t.T(), resp.Data[3], 512*1024)
	assert.Equal(t.T(), data, bytes.Join(resp.Data, nil))
	require.NotNil(t.T(), resp.Callback)
	resp.Callback()
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_PartialReadAtEOF() {
	data := []byte("0123456789") // 10 bytes
	fakeMRD := fake.NewFakeMultiRangeDownloader(t.object, data)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD, nil).Once()
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 4}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       100, // Larger than object size
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	require.NoError(t.T(), err)
	assert.Equal(t.T(), len(data), resp.Size)
	assert.Equal(t.T(), data, bytes.Join(resp.Data, nil))
	// Only 3 buffers (12 bytes) needed for 10 bytes, not 25 buffers for 100 bytes.
	assert.Len(t.T(), resp.Data, 3)
	require.NotNil(t.T(), resp.Callback)
	resp.Callback()
	assert.Len(t.T(), pool.PutBuffers, 3)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_OutOfRange_FullRetry() {
	data := []byte("hello world")
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	fakeMRD1 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, outOfRangeErr)
	fakeMRD2 := fake.NewFakeMultiRangeDownloader(t.object, data)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD2, nil).Once()
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 4}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       int64(len(data)),
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	require.NoError(t.T(), err)
	assert.Equal(t.T(), len(data), resp.Size)
	assert.Equal(t.T(), data, bytes.Join(resp.Data, nil))
	require.NotNil(t.T(), resp.Callback)
	resp.Callback()
	assert.Len(t.T(), pool.PutBuffers, 3)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_OutOfRange_PartialThenRetryAppends() {
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	// First MRD writes first 5 bytes ("hello") then fails with OutOfRange.
	mrd1 := &scriptedMRD{
		addFn: func(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
			assert.Equal(t.T(), int64(0), offset)
			assert.Equal(t.T(), int64(11), length)
			n, writeErr := output.Write([]byte("hello"))
			assert.NoError(t.T(), writeErr)
			callback(offset, int64(n), outOfRangeErr)
		},
	}
	// Second MRD serves the remaining 6 bytes (" world") starting at offset 5.
	mrd2 := &scriptedMRD{
		addFn: func(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
			assert.Equal(t.T(), int64(5), offset)
			assert.Equal(t.T(), int64(6), length)
			n, writeErr := output.Write([]byte(" world"))
			assert.NoError(t.T(), writeErr)
			callback(offset, int64(n), nil)
		},
	}
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(mrd1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(mrd2, nil).Once()
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 4}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       11,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	require.NoError(t.T(), err)
	assert.Equal(t.T(), 11, resp.Size)
	assert.Equal(t.T(), "hello world", string(bytes.Join(resp.Data, nil)))
	require.NotNil(t.T(), resp.Callback)
	resp.Callback()
	assert.Len(t.T(), pool.PutBuffers, 3)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_OutOfRange_RetryFails_ReleasesBuffers() {
	outOfRangeErr := status.Error(codes.OutOfRange, "Out of range")
	retryErr := status.Error(codes.Internal, "Internal error")
	// First MRD writes 5 bytes (allocating 2 pooled buffers of size 4) before OutOfRange.
	mrd1 := &scriptedMRD{
		addFn: func(output io.Writer, offset, _ int64, callback func(int64, int64, error)) {
			n, writeErr := output.Write([]byte("hello"))
			assert.NoError(t.T(), writeErr)
			callback(offset, int64(n), outOfRangeErr)
		},
	}
	fakeMRD2 := fake.NewFakeMultiRangeDownloaderWithSleepAndDefaultError(t.object, []byte{}, 0, retryErr)
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(mrd1, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(fakeMRD2, nil).Once()
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 4}
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       10,
	}

	resp, err := t.reader.ReadAt(context.Background(), req)

	assert.ErrorIs(t.T(), err, retryErr)
	assert.Equal(t.T(), 0, resp.Size)
	assert.Nil(t.T(), resp.Data)
	assert.Nil(t.T(), resp.Callback)
	// Buffers allocated during the first partial attempt must be released back to the pool.
	assert.Len(t.T(), pool.PutBuffers, 2)
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_BufferPool_ContextCanceledMidFlight_ReleasesBuffersSafely() {
	chunk1Written := make(chan struct{})
	releaseChunk2 := make(chan struct{})
	chunk2Done := make(chan error, 1)
	mrd := &scriptedMRD{
		addFn: func(output io.Writer, offset, _ int64, callback func(int64, int64, error)) {
			n1, err := output.Write([]byte("first"))
			close(chunk1Written)
			if err != nil {
				chunk2Done <- err
				callback(offset, int64(n1), err)
				return
			}
			<-releaseChunk2
			n2, err := output.Write([]byte("second-chunk"))
			chunk2Done <- err
			callback(offset, int64(n1+n2), err)
		},
	}
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(mrd, nil).Once()
	pool := &buffer.FakeBufferPool{DefaultBufferSize: 4}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-chunk1Written
		cancel()
	}()
	req := &gcsx.ReadRequest{
		BufferPool: pool,
		Offset:     0,
		Size:       20,
	}

	resp, err := t.reader.ReadAt(ctx, req)

	assert.ErrorIs(t.T(), err, context.Canceled)
	assert.Equal(t.T(), 0, resp.Size)
	assert.Nil(t.T(), resp.Data)
	assert.Nil(t.T(), resp.Callback)
	// Buffers from chunk1 must already be returned to the pool.
	require.Len(t.T(), pool.PutBuffers, 2)
	// Mutate recycled buffers concurrently while chunk2 attempts to write;
	// under -race, any late write into the pooled buffers would fail.
	close(releaseChunk2)
	for _, recycled := range pool.PutBuffers {
		for i := range recycled {
			recycled[i] = 'Z'
		}
	}
	assert.ErrorIs(t.T(), <-chunk2Done, context.Canceled)
	mrd.Wait()
	for _, recycled := range pool.PutBuffers {
		assert.Equal(t.T(), bytes.Repeat([]byte{'Z'}, len(recycled)), recycled)
	}
}
