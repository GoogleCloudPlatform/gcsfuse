// Copyright 2024 Google LLC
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
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const outOfCapacityError string = "received data more than capacity of the block"

type MemoryBlockTest struct {
	suite.Suite
}

func TestMemoryBlockTestSuite(t *testing.T) {
	suite.Run(t, new(MemoryBlockTest))
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWrite() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)

	assert.Nil(testSuite.T(), err)
	assert.Equal(testSuite.T(), len(content), n)
	assert.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err := io.ReadAll(mb)
	assert.Nil(testSuite.T(), err)
	assert.Equal(testSuite.T(), content, output)
	assert.Equal(testSuite.T(), int64(2), mb.Size())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteWithDataGreaterThanCapacity() {
	mb, err := createBlock(1)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)

	assert.NotNil(testSuite.T(), err)
	assert.Equal(testSuite.T(), 0, n)
	assert.EqualError(testSuite.T(), err, outOfCapacityError)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteWithMultipleWrites() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	n, err := mb.Write([]byte("hi"))
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 2, n)
	n, err = mb.Write([]byte("hello"))
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 5, n)

	assert.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err := io.ReadAll(mb)
	assert.Nil(testSuite.T(), err)
	assert.Equal(testSuite.T(), []byte("hihello"), output)
	assert.Equal(testSuite.T(), int64(7), mb.Size())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteWith2ndWriteBeyondCapacity() {
	mb, err := createBlock(2)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 2, n)
	n, err = mb.Write(content)

	assert.NotNil(testSuite.T(), err)
	assert.Equal(testSuite.T(), 0, n)
	assert.EqualError(testSuite.T(), err, outOfCapacityError)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockReuse() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 2, n)
	require.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err := io.ReadAll(mb)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), content, output)
	require.Equal(testSuite.T(), int64(2), mb.Size())

	mb.Reuse()

	assert.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err = io.ReadAll(mb)
	assert.Nil(testSuite.T(), err)
	assert.Empty(testSuite.T(), output)
	assert.Equal(testSuite.T(), int64(0), mb.Size())
}

// Other cases for Size are covered as part of write tests.
func (testSuite *MemoryBlockTest) TestMemoryBlockSizeForEmptyBlock() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)

	assert.Equal(testSuite.T(), int64(0), mb.Size())
}

// Other cases for reader are covered as part of write tests.
func (testSuite *MemoryBlockTest) TestMemoryBlockReaderForEmptyBlock() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)

	assert.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err := io.ReadAll(mb)
	assert.Nil(testSuite.T(), err)
	assert.Empty(testSuite.T(), output)
	assert.Equal(testSuite.T(), int64(0), mb.Size())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockDeAllocate() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 2, n)
	require.Equal(testSuite.T(), int64(0), mb.(*memoryBlock).readSeek)
	output, err := io.ReadAll(mb)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), content, output)
	require.Equal(testSuite.T(), int64(2), mb.Size())

	err = mb.Deallocate()

	assert.Nil(testSuite.T(), err)
	assert.Nil(testSuite.T(), mb.(*memoryBlock).buffer)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockCap() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)

	assert.Equal(testSuite.T(), int64(12), mb.Cap())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockCapAfterWrite() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hi")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 2, n)

	assert.Equal(testSuite.T(), int64(12), mb.Cap())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockReadSuccess() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hello world")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), len(content), n)
	readBuffer := make([]byte, 5)

	n, err = mb.Read(readBuffer)

	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), 5, n)
	assert.Equal(testSuite.T(), "hello", string(readBuffer))
}

func (testSuite *MemoryBlockTest) TestMemoryBlockReadWithReadBufferMoreThanBlockSize() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hello world")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), len(content), n)
	readBuffer := make([]byte, 20)

	n, err = mb.Read(readBuffer)

	require.Error(testSuite.T(), io.EOF, err)
	require.Equal(testSuite.T(), 11, n) // Read should return all bytes written.
}

func (testSuite *MemoryBlockTest) TestMemoryBlockReadSeekBeyondEnd() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hello world")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), len(content), n)
	readBuffer := make([]byte, 12)
	mb.(*memoryBlock).readSeek = 13 // Set readSeek to a position beyond the end of the block.

	n, err = mb.Read(readBuffer)

	require.Equal(testSuite.T(), io.EOF, err)
	require.Equal(testSuite.T(), 0, n)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockReadFailure() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	readBuffer := make([]byte, 5)
	mb.(*memoryBlock).readSeek = -1 // Simulate an invalid readSeek position.
	require.Nil(testSuite.T(), err)

	n, err := mb.Read(readBuffer)

	require.Equal(testSuite.T(), errors.New("readSeek -1 is less than start offset 0"), err)
	require.Equal(testSuite.T(), 0, n) // Read should return 0 bytes read.
}

func (testSuite *MemoryBlockTest) TestMemoryBlockSeek() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	content := []byte("hello world")
	n, err := mb.Write(content)
	require.Nil(testSuite.T(), err)
	require.Equal(testSuite.T(), len(content), n)

	tests := []struct {
		whence         int
		offset         int64
		expectedOutput string
		expectedOffset int64
	}{
		{io.SeekStart, 0, "hello", 0},   // After this, readSeek = 5
		{io.SeekCurrent, 1, "world", 6}, // After this readSeek = 11
		{io.SeekEnd, -6, " worl", 5},
	}

	for _, tt := range tests {
		testSuite.T().Run(fmt.Sprintf("whence=%d, offset=%d, expectedOutput:%s", tt.whence, tt.offset, tt.expectedOutput), func(t *testing.T) {
			offset, err := mb.Seek(tt.offset, tt.whence)

			require.Nil(t, err)
			require.Equal(t, tt.expectedOffset, offset)
			readBuffer := make([]byte, 5)
			n, err = mb.Read(readBuffer)
			require.Condition(t, func() bool {
				return err == nil || errors.Is(err, io.EOF)
			}, "Read err can be nil or io.EOF")
			require.Equal(t, 5, n)
			assert.Equal(t, tt.expectedOutput, string(readBuffer))
		})
	}
}

func (testSuite *MemoryBlockTest) TestMemoryBlockSeekInvalidWhence() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	_, err = mb.Write([]byte("hello"))
	require.Nil(testSuite.T(), err)

	_, err = mb.Seek(0, 4)

	assert.ErrorContains(testSuite.T(), err, "invalid whence value")
}

func (testSuite *MemoryBlockTest) TestMemoryBlockSeekOutOfBounds() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	_, err = mb.Write([]byte("hello"))
	require.Nil(testSuite.T(), err)

	tests := []struct {
		name   string
		offset int64
		whence int
	}{
		{"SeekStartNegative", -1, io.SeekStart},
		{"SeekStartBeyondEnd", 6, io.SeekStart},
		{"SeekCurrentNegative", -1, io.SeekCurrent},
		{"SeekCurrentBeyondEnd", 6, io.SeekCurrent},
		{"SeekEndNegative", -6, io.SeekEnd},
		{"SeekEndBeyondEnd", 1, io.SeekEnd},
	}

	for _, tt := range tests {
		testSuite.T().Run(tt.name, func(t *testing.T) {
			// Reset readSeek to 0 before each test case
			_, _ = mb.Seek(0, io.SeekStart)

			_, err := mb.Seek(tt.offset, tt.whence)

			assert.ErrorContains(t, err, "out of bounds")
		})
	}
}

func (testSuite *MemoryBlockTest) TestMemoryBlockDoubleDeallocate() {
	mb, err := createBlock(12)
	require.Nil(testSuite.T(), err)
	err = mb.Deallocate()
	require.Nil(testSuite.T(), err)

	err = mb.Deallocate()

	assert.ErrorContains(testSuite.T(), err, "invalid buffer")
}

type recordingWriter struct {
	buf        bytes.Buffer
	writeCalls int
	shortCount int
	err        error
}

func (rw *recordingWriter) Write(p []byte) (int, error) {
	rw.writeCalls++
	if rw.shortCount > 0 && rw.shortCount < len(p) {
		n, _ := rw.buf.Write(p[:rw.shortCount])
		return n, rw.err
	}
	if rw.err != nil {
		return 0, rw.err
	}
	return rw.buf.Write(p)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteToSingleCallViaIOCopy() {
	// Use a payload larger than io.Copy's 32 KiB bounce buffer to verify
	// io.Copy dispatches to memoryBlock.WriteTo in a single Write call.
	const payloadSize = 128 * 1024
	mb, err := createBlock(payloadSize)
	require.NoError(testSuite.T(), err)
	defer func() { _ = mb.Deallocate() }()
	payload := bytes.Repeat([]byte("abcd"), payloadSize/4)
	n, err := mb.Write(payload)
	require.NoError(testSuite.T(), err)
	require.Equal(testSuite.T(), payloadSize, n)

	rw := &recordingWriter{}
	written, err := io.Copy(rw, mb)

	require.NoError(testSuite.T(), err)
	assert.Equal(testSuite.T(), int64(payloadSize), written)
	assert.Equal(testSuite.T(), 1, rw.writeCalls)
	assert.Equal(testSuite.T(), payload, rw.buf.Bytes())
	assert.Equal(testSuite.T(), int64(payloadSize), mb.(*memoryBlock).readSeek)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteToAfterSeek() {
	mb, err := createBlock(16)
	require.NoError(testSuite.T(), err)
	defer func() { _ = mb.Deallocate() }()
	_, err = mb.Write([]byte("hello world"))
	require.NoError(testSuite.T(), err)
	_, err = mb.Seek(6, io.SeekStart)
	require.NoError(testSuite.T(), err)

	rw := &recordingWriter{}
	written, err := io.Copy(rw, mb)

	require.NoError(testSuite.T(), err)
	assert.Equal(testSuite.T(), int64(5), written)
	assert.Equal(testSuite.T(), 1, rw.writeCalls)
	assert.Equal(testSuite.T(), "world", rw.buf.String())
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteToEmptyAndEOF() {
	mb, err := createBlock(16)
	require.NoError(testSuite.T(), err)
	defer func() { _ = mb.Deallocate() }()

	rw := &recordingWriter{}
	written, err := mb.(*memoryBlock).WriteTo(rw)

	require.NoError(testSuite.T(), err)
	assert.Equal(testSuite.T(), int64(0), written)
	assert.Equal(testSuite.T(), 0, rw.writeCalls)
}

func (testSuite *MemoryBlockTest) TestMemoryBlockWriteToErrors() {
	testSuite.T().Run("NegativeReadSeek", func(t *testing.T) {
		mb, err := createBlock(16)
		require.NoError(t, err)
		defer func() { _ = mb.Deallocate() }()
		mb.(*memoryBlock).readSeek = -1

		rw := &recordingWriter{}
		written, err := mb.(*memoryBlock).WriteTo(rw)

		assert.EqualError(t, err, "readSeek -1 is less than start offset 0")
		assert.Equal(t, int64(0), written)
		assert.Equal(t, 0, rw.writeCalls)
	})

	testSuite.T().Run("ShortWrite", func(t *testing.T) {
		mb, err := createBlock(16)
		require.NoError(t, err)
		defer func() { _ = mb.Deallocate() }()
		_, err = mb.Write([]byte("hello world"))
		require.NoError(t, err)

		rw := &recordingWriter{shortCount: 5}
		written, err := mb.(*memoryBlock).WriteTo(rw)

		assert.ErrorIs(t, err, io.ErrShortWrite)
		assert.Equal(t, int64(5), written)
		assert.Equal(t, int64(5), mb.(*memoryBlock).readSeek)
	})

	testSuite.T().Run("WriterError", func(t *testing.T) {
		mb, err := createBlock(16)
		require.NoError(t, err)
		defer func() { _ = mb.Deallocate() }()
		_, err = mb.Write([]byte("hello"))
		require.NoError(t, err)

		writeErr := errors.New("boom")
		rw := &recordingWriter{err: writeErr}
		written, err := mb.(*memoryBlock).WriteTo(rw)

		assert.ErrorIs(t, err, writeErr)
		assert.Equal(t, int64(0), written)
	})
}
