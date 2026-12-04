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

	storagev2 "cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v3/cfg"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/cache/lru"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v3/metrics"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/mem"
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

type pinnedFakeMRD struct {
	gcs.MultiRangeDownloader
	addFn func(output io.Writer, offset, length int64, callback func(int64, int64, error))
}

func (m *pinnedFakeMRD) Add(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
	m.addFn(output, offset, length, callback)
}

func (m *pinnedFakeMRD) Close() error      { return nil }
func (m *pinnedFakeMRD) Wait()             {}
func (m *pinnedFakeMRD) Error() error      { return nil }
func (m *pinnedFakeMRD) GetHandle() []byte { return nil }

func writeZeroCopy(output io.Writer, pool mem.BufferPool, rawBuf *[]byte, slice []byte) (int, error) {
	buf := mem.NewBuffer(rawBuf, pool)
	defer buf.Free()
	if zcw, ok := output.(storagev2.ZeroCopyWriter); ok {
		return zcw.WriteZeroCopy(slice, buf)
	}
	return output.Write(slice)
}

func (t *KernelMRDReaderTest) TestReadAt_PartialShortReadWithPinnedBuffer_OutOfRangeRetryPreservesPrefix() {
	outOfRangeErr := status.Error(codes.OutOfRange, "out of range")
	pool := mem.DefaultBufferPool()
	rawBuf := pool.Get(2048)
	copy((*rawBuf)[:6], "hello ")
	pinnedSlice := (*rawBuf)[:6]

	firstMRD := &pinnedFakeMRD{
		addFn: func(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
			n, _ := writeZeroCopy(output, pool, rawBuf, pinnedSlice)
			callback(offset, int64(n), outOfRangeErr)
		},
	}
	secondMRD := fake.NewFakeMultiRangeDownloader(t.object, []byte("hello world"))
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(firstMRD, nil).Once()
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(secondMRD, nil).Once()

	buf := make([]byte, 11)
	resp, err := t.reader.ReadAt(context.Background(), &gcsx.ReadRequest{
		Buffer: buf,
		Offset: 0,
	})

	assert.NoError(t.T(), err)
	assert.Equal(t.T(), 11, resp.Size)
	assert.Equal(t.T(), "hello world", string(buf))
	t.bucket.AssertExpectations(t.T())
}

func (t *KernelMRDReaderTest) TestReadAt_ConcurrentFirstReads_IncrementRefCountOnceBeforeReadsProceed() {
	data := bytes.Repeat([]byte("R"), 64*1024)
	mrd := &pinnedFakeMRD{
		addFn: func(output io.Writer, offset, length int64, callback func(int64, int64, error)) {
			assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount(), "IncrementRefCount must complete before any concurrent reader enters MRD")
			assert.True(t.T(), t.reader.mrdInstanceInUse.Load())
			n, _ := output.Write(data[offset : offset+length])
			callback(offset, int64(n), nil)
		},
	}
	t.bucket.On("NewMultiRangeDownloader", mock.Anything, mock.Anything).Return(mrd, nil).Once()

	const numReaders = 16
	startBarrier := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(numReaders)
	for i := range numReaders {
		go func(idx int) {
			defer wg.Done()
			<-startBarrier
			buf := make([]byte, 1024)
			resp, err := t.reader.ReadAt(context.Background(), &gcsx.ReadRequest{
				Buffer: buf,
				Offset: int64(idx * 1024),
			})
			assert.NoError(t.T(), err)
			assert.Equal(t.T(), 1024, resp.Size)
			if resp.Callback != nil {
				resp.Callback()
			}
		}(i)
	}
	close(startBarrier)
	wg.Wait()

	assert.Equal(t.T(), int64(1), t.mrdInstance.RefCount())
	t.reader.Destroy()
	assert.Equal(t.T(), int64(0), t.mrdInstance.RefCount())
	assert.False(t.T(), t.reader.mrdInstanceInUse.Load())
}
