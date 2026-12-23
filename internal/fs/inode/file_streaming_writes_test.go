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

package inode

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/contentcache"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/gcsfuse_errors"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/streamingwrites"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/operations"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/syncutil"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"golang.org/x/sync/semaphore"
)

const localFile = "local"
const emptyGCSFile = "emptyGCS"

////////////////////////////////////////////////////////////////////////
// Boilerplate
////////////////////////////////////////////////////////////////////////

type FileStreamingWritesCommon struct {
	suite.Suite
	ctx        context.Context
	bucket     gcs.Bucket
	clock      timeutil.SimulatedClock
	backingObj *gcs.MinObject
	in         *FileInode
	writeCtx   *WriteContext
}
type FileStreamingWritesTest struct {
	FileStreamingWritesCommon
}

type FileStreamingWritesZonalBucketTest struct {
	FileStreamingWritesCommon
}

// //////////////////////////////////////////////////////////////////////
// Helper
// //////////////////////////////////////////////////////////////////////

func (t *FileStreamingWritesCommon) createStreamingWriteHandler() {
	// Initialize streaming write handler for local inode created above.
	initialized, err := t.in.InitStreamingWriteHandlerIfEligible(t.ctx, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	assert.True(t.T(), initialized)
	assert.NotNil(t.T(), t.in.streamingWriteHandler)
}

func (t *FileStreamingWritesCommon) setupTest() {
	// Enabling invariant check for all tests.
	syncutil.EnableInvariantChecking()
	t.ctx = context.Background()
	// Create the inode.
	t.createInode(localFile)
}

func (t *FileStreamingWritesZonalBucketTest) SetupTest() {
	t.clock.SetTime(time.Date(2012, 8, 15, 22, 56, 0, 0, time.Local))
	t.bucket = fake.NewFakeBucket(&t.clock, "some_bucket", gcs.BucketType{Zonal: true})
	t.setupTest()
}

func (t *FileStreamingWritesTest) SetupTest() {
	t.clock.SetTime(time.Date(2012, 8, 15, 22, 56, 0, 0, time.Local))
	t.bucket = fake.NewFakeBucket(&t.clock, "some_bucket", gcs.BucketType{Zonal: false})
	t.setupTest()
}

func (t *FileStreamingWritesCommon) TearDownTest() {
	t.in.Unlock()
}

func (t *FileStreamingWritesTest) SetupSubTest() {
	t.SetupTest()
}

func (t *FileStreamingWritesCommon) createInode(fileType string) {
	if fileType != emptyGCSFile && fileType != localFile {
		t.T().Errorf("fileType should be either local or empty")
	}

	name := NewFileName(
		NewRootName(""),
		fileName,
	)
	syncerBucket := gcsx.NewSyncerBucket(
		/*appendThreshold=*/ 1,
		chunkRetryDeadlineSecs,
		chunkTransferTimeoutSecs,
		".gcsfuse_tmp/",
		t.bucket,
		false)

	isLocal := false
	if fileType == localFile {
		t.backingObj = nil
		isLocal = true
	}

	if fileType == emptyGCSFile {
		object, err := storageutil.CreateObject(
			t.ctx,
			t.bucket,
			fileName,
			[]byte{})
		t.backingObj = storageutil.ConvertObjToMinObject(object)

		assert.Nil(t.T(), err)
	}

	t.writeCtx = &WriteContext{
		Config: &cfg.Config{Write: cfg.WriteConfig{
			MaxBlocksPerFile:      5,
			BlockSizeMb:           1,
			EnableStreamingWrites: true,
			GlobalMaxBlocks:       10,
		}},
		GlobalMaxBlocksSem: semaphore.NewWeighted(10),
		TraceHandle:        tracing.NewNoopTracer(),
		MetricHandle:       metrics.NewNoopMetrics(),
	}

	t.in = NewFileInode(
		fileInodeID,
		name,
		t.backingObj,
		&syncerBucket,
		false, // localFileCache
		contentcache.New("", &t.clock),
		&t.clock,
		isLocal,
		t.writeCtx.Config,
		t.writeCtx.GlobalMaxBlocksSem,
		nil,
		t.writeCtx.TraceHandle,
		t.writeCtx.MetricHandle)

	t.in.Lock()
}

////////////////////////////////////////////////////////////////////////
// Common Tests
////////////////////////////////////////////////////////////////////////

func (t *FileStreamingWritesCommon) TestIsUsingStreamingWriteHandler() {
	assert.False(t.T(), t.in.IsUsingStreamingWriteHandler())
	t.createStreamingWriteHandler()
	assert.True(t.T(), t.in.IsUsingStreamingWriteHandler())
}

func (t *FileStreamingWritesCommon) TestflushUsingStreamingWriteHandlerOnZeroSizeRecreatesStreamingWriteHandlerOnInitAgain() {
	t.createStreamingWriteHandler()
	err := t.in.flushUsingStreamingWriteHandler(context.Background())
	require.NoError(t.T(), err)
	assert.Nil(t.T(), t.in.streamingWriteHandler)

	initialized, err := t.in.InitStreamingWriteHandlerIfEligible(t.ctx, WriteMode, t.writeCtx)

	require.NoError(t.T(), err)
	assert.True(t.T(), initialized)
	assert.NotNil(t.T(), t.in.streamingWriteHandler)
}

func (t *FileStreamingWritesCommon) TestflushUsingStreamingWriteHandlerOnNonZeroSizeDoesNotRecreatesStreamingWriteHandlerOnInitAgain() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("foobar"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	err = t.in.flushUsingStreamingWriteHandler(context.Background())
	require.NoError(t.T(), err)
	assert.Nil(t.T(), t.in.streamingWriteHandler)

	initialized, err := t.in.InitStreamingWriteHandlerIfEligible(t.ctx, WriteMode, t.writeCtx)

	require.NoError(t.T(), err)
	assert.False(t.T(), initialized)
	assert.Nil(t.T(), t.in.streamingWriteHandler)
}

func (t *FileStreamingWritesCommon) TestTruncateNegative() {
	// Truncate neagtive.
	gcsSynced, err := t.in.Truncate(t.ctx, -1, t.writeCtx)

	require.Error(t.T(), err)
	assert.False(t.T(), gcsSynced)
}

////////////////////////////////////////////////////////////////////////
// Tests (Zonal Bucket)
////////////////////////////////////////////////////////////////////////

func TestFileStreamingWritesWithZonalBucketTestSuite(t *testing.T) {
	suite.Run(t, new(FileStreamingWritesZonalBucketTest))
}

func (t *FileStreamingWritesZonalBucketTest) TestSourceGenerationIsAuthoritativeReturnsTrueForZonalBuckets() {
	assert.True(t.T(), t.in.SourceGenerationIsAuthoritative())
}

func (t *FileStreamingWritesZonalBucketTest) TestSourceGenerationIsAuthoritativeReturnsTrueAfterWriteForZonalBuckets() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.True(t.T(), t.in.SourceGenerationIsAuthoritative())
}

func (t *FileStreamingWritesZonalBucketTest) TestSyncPendingStreamingWritesForZonalBucketsPromotesInodeToNonLocal() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("pizza"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	require.False(t.T(), gcsSynced)

	gcsSynced, err = t.in.SyncPendingStreamingWrites(context.Background())

	require.NoError(t.T(), err)
	assert.True(t.T(), gcsSynced)
	assert.False(t.T(), t.in.IsLocal())
	content, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
	require.NoError(t.T(), err)
	assert.Equal(t.T(), "pizza", string(content))
}

func (t *FileStreamingWritesZonalBucketTest) TestSyncPendingStreamingWritesForZonalBucketsUpdatesSrcSize() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("foobar"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Equal(t.T(), uint64(0), t.in.src.Size)

	gcsSynced, err = t.in.SyncPendingStreamingWrites(context.Background())

	require.NoError(t.T(), err)
	assert.True(t.T(), gcsSynced)
	assert.Equal(t.T(), uint64(6), t.in.src.Size)
}

////////////////////////////////////////////////////////////////////////
// Tests (Parallel Upload Write Strategy)
////////////////////////////////////////////////////////////////////////

type FileStreamingWritesParallelUploadTest struct {
	FileStreamingWritesCommon
}

func TestFileStreamingWritesParallelUploadTestSuite(t *testing.T) {
	suite.Run(t, new(FileStreamingWritesParallelUploadTest))
}

func (t *FileStreamingWritesParallelUploadTest) SetupTest() {
	t.clock.SetTime(time.Date(2012, 8, 15, 22, 56, 0, 0, time.Local))
	bucketType := gcs.BucketType{RCU: true}.WithRapidWriteStrategy(cfg.RapidWriteStrategyExperimentalParallelUploads)
	t.bucket = fake.NewFakeBucket(&t.clock, "some_bucket", bucketType)
	t.setupTest()
}

func (t *FileStreamingWritesParallelUploadTest) SetupSubTest() {
	t.SetupTest()
}

func (t *FileStreamingWritesParallelUploadTest) TestSourceGenerationIsAuthoritativeReturnsFalseAfterWrite() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	require.False(t.T(), gcsSynced)

	authoritative := t.in.SourceGenerationIsAuthoritative()

	assert.False(t.T(), authoritative)
}

func (t *FileStreamingWritesParallelUploadTest) TestSyncPendingStreamingWritesDoesNotPromoteInode() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("pizza"), 0, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	require.False(t.T(), gcsSynced)

	gcsSynced, err = t.in.SyncPendingStreamingWrites(t.ctx)

	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.True(t.T(), t.in.IsLocal())
	_, err = storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
	var notFoundErr *gcs.NotFoundError
	assert.ErrorAs(t.T(), err, &notFoundErr)
}

func (t *FileStreamingWritesParallelUploadTest) TestFlushUsingStreamingWriteHandlerFinalizesObject() {
	testCases := []struct {
		name    string
		isLocal bool
	}{
		{
			name:    "LocalFile",
			isLocal: true,
		},
		{
			name:    "EmptyGCSFile",
			isLocal: false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func() {
			if !tc.isLocal {
				t.createInode(emptyGCSFile)
			}
			t.createStreamingWriteHandler()
			gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
			require.NoError(t.T(), err)
			require.False(t.T(), gcsSynced)

			err = t.in.flushUsingStreamingWriteHandler(t.ctx)

			require.NoError(t.T(), err)
			assert.Nil(t.T(), t.in.streamingWriteHandler)
			assert.False(t.T(), t.in.IsLocal())
			assert.Equal(t.T(), uint64(4), t.in.src.Size)
			content, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
			require.NoError(t.T(), err)
			assert.Equal(t.T(), "taco", string(content))
		})
	}
}

// //////////////////////////////////////////////////////////////////////
// Tests (Non Zonal Bucket)
// //////////////////////////////////////////////////////////////////////

func TestFileStreamingWritesTestSuite(t *testing.T) {
	suite.Run(t, new(FileStreamingWritesTest))
}

func (t *FileStreamingWritesTest) TestSourceGenerationIsAuthoritativeReturnsTrueForNonZonalBuckets() {
	assert.True(t.T(), t.in.SourceGenerationIsAuthoritative())
}

func (t *FileStreamingWritesTest) TestSourceGenerationIsAuthoritativeReturnsFalseAfterWriteForNonZonalBuckets() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)

	assert.False(t.T(), t.in.SourceGenerationIsAuthoritative())
}

func (t *FileStreamingWritesTest) TestSyncPendingStreamingWritesForNonZonalBucketsDoesNotPromoteInodeToNonLocal() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)

	gcsSynced, err = t.in.SyncPendingStreamingWrites(context.Background())

	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.True(t.T(), t.in.IsLocal())
	operations.ValidateObjectNotFoundErr(t.ctx, t.T(), t.bucket, t.in.Name().GcsObjectName())
}

func (t *FileStreamingWritesTest) TestSyncPendingStreamingWritesForNonZonalBucketsDoesNotUpdateSrcSize() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("foobar"), 0, WriteMode, t.writeCtx)
	assert.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Equal(t.T(), uint64(0), t.in.src.Size)

	gcsSynced, err = t.in.SyncPendingStreamingWrites(context.Background())

	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Equal(t.T(), uint64(0), t.in.src.Size)
}

func (t *FileStreamingWritesTest) TestOutOfOrderWritesToLocalFileFallBackToTempFile() {
	testCases := []struct {
		name            string
		offset          int64
		expectedContent string
	}{
		{
			name:            "ahead_of_current_offset",
			offset:          5,
			expectedContent: "taco\x00hello",
		},
		{
			name:            "zero_offset",
			offset:          0,
			expectedContent: "hello",
		},
		{
			name:            "before_current_offset",
			offset:          2,
			expectedContent: "tahello",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func() {
			t.createStreamingWriteHandler()
			assert.True(t.T(), t.in.IsLocal())
			createTime := t.clock.Now()
			t.clock.AdvanceTime(15 * time.Minute)
			// Sequential Write at offset 0
			gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 0, WriteMode, t.writeCtx)
			require.Nil(t.T(), err)
			assert.False(t.T(), gcsSynced)
			require.NotNil(t.T(), t.in.streamingWriteHandler)
			// validate attributes.
			size, mtime, _, err := t.in.Attributes(t.ctx, true)
			require.Nil(t.T(), err)
			assert.WithinDuration(t.T(), mtime, createTime, 0)
			assert.Equal(t.T(), uint64(4), size)

			// Out of order write.
			writeTime := t.clock.Now()
			gcsSynced, err = t.in.Write(t.ctx, []byte("hello"), tc.offset, WriteMode, t.writeCtx)
			require.Nil(t.T(), err)
			assert.True(t.T(), gcsSynced)

			// Ensure streaming write handler cleared and temp file created.
			assert.Nil(t.T(), t.in.streamingWriteHandler)
			assert.NotNil(t.T(), t.in.content)
			// The inode should agree about the new mtime and size.
			size, mtime, _, err = t.in.Attributes(t.ctx, true)
			require.Nil(t.T(), err)
			assert.Equal(t.T(), uint64(len(tc.expectedContent)), size)
			assert.WithinDuration(t.T(), mtime, writeTime, 0)
			// sync file and validate content
			gcsSynced, err = t.in.Sync(t.ctx, t.writeCtx)
			require.Nil(t.T(), err)
			assert.True(t.T(), gcsSynced)
			// Read the object's contents.
			contents, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
			assert.Nil(t.T(), err)
			assert.Equal(t.T(), tc.expectedContent, string(contents))
		})
	}
}

func (t *FileStreamingWritesTest) TestOutOfOrderWriteFollowedByOrderedWrite() {
	t.createStreamingWriteHandler()
	assert.True(t.T(), t.in.IsLocal())
	createTime := t.in.mtimeClock.Now()
	// Out of order write.
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 6, WriteMode, t.writeCtx)
	require.Nil(t.T(), err)
	assert.True(t.T(), gcsSynced)
	// Ensure streaming write handler cleared and temp file created.
	assert.Nil(t.T(), t.in.streamingWriteHandler)
	assert.NotNil(t.T(), t.in.content)
	// validate attributes.
	size, mtime, _, err := t.in.Attributes(t.ctx, true)
	require.Nil(t.T(), err)
	assert.WithinDuration(t.T(), mtime, createTime, 0)
	assert.Equal(t.T(), uint64(10), size)

	// Ordered write.
	writeTime := t.clock.Now()
	gcsSynced, err = t.in.Write(t.ctx, []byte("hello"), 0, WriteMode, t.writeCtx)
	require.Nil(t.T(), err)
	assert.False(t.T(), gcsSynced)

	// Ensure streaming write handler not re-created.
	assert.Nil(t.T(), t.in.streamingWriteHandler)
	// The inode should agree about the new mtime and size.
	size, mtime, _, err = t.in.Attributes(t.ctx, true)
	require.Nil(t.T(), err)
	assert.Equal(t.T(), uint64(len("hello\x00taco")), size)
	assert.WithinDuration(t.T(), mtime, writeTime, 0)
	// sync file and validate content
	gcsSynced, err = t.in.Sync(t.ctx, t.writeCtx)
	require.Nil(t.T(), err)
	assert.True(t.T(), gcsSynced)
	// Read the object's contents.
	contents, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
	require.NoError(t.T(), err)
	assert.Equal(t.T(), "hello\x00taco", string(contents))
}

func (t *FileStreamingWritesTest) TestOutOfOrderWritesOnClobberedFileThrowsError() {
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("hi"), 0, WriteMode, t.writeCtx)
	require.Nil(t.T(), err)
	require.NotNil(t.T(), t.in.streamingWriteHandler)
	assert.False(t.T(), gcsSynced)
	assert.Equal(t.T(), int64(2), t.in.streamingWriteHandler.WriteFileInfo().TotalSize)
	// Clobber the file.
	objWritten, err := storageutil.CreateObject(t.ctx, t.bucket, fileName, []byte("taco"))
	require.Nil(t.T(), err)

	gcsSynced, err = t.in.Write(t.ctx, []byte("hello"), 10, WriteMode, t.writeCtx)

	require.Error(t.T(), err)
	assert.False(t.T(), gcsSynced)
	var fileClobberedError *gcsfuse_errors.FileClobberedError
	assert.ErrorAs(t.T(), err, &fileClobberedError)
	// Validate Object on GCS not updated.
	statReq := &gcs.StatObjectRequest{Name: t.in.Name().GcsObjectName()}
	objGot, _, err := t.bucket.StatObject(t.ctx, statReq)
	require.NoError(t.T(), err)
	assert.Equal(t.T(), storageutil.ConvertObjToMinObject(objWritten), objGot)
}

func (t *FileStreamingWritesTest) TestUnlinkLocalFileBeforeWrite() {
	assert.True(t.T(), t.in.IsLocal())

	// Unlink.
	t.in.Unlink(t.ctx)

	assert.True(t.T(), t.in.unlinked)
	// Data shouldn't be updated to GCS.
	operations.ValidateObjectNotFoundErr(t.ctx, t.T(), t.bucket, t.in.Name().GcsObjectName())
}

func (t *FileStreamingWritesTest) TestUnlinkLocalFileAfterWrite() {
	assert.True(t.T(), t.in.IsLocal())
	t.createStreamingWriteHandler()
	// Write some content.
	gcsSynced, err := t.in.Write(t.ctx, []byte("tacos"), 0, WriteMode, t.writeCtx)
	assert.Nil(t.T(), err)
	assert.NotNil(t.T(), t.in.streamingWriteHandler)
	assert.False(t.T(), gcsSynced)

	// Unlink.
	t.in.Unlink(t.ctx)

	assert.True(t.T(), t.in.IsUnlinked())
	// Data shouldn't be updated to GCS.
	operations.ValidateObjectNotFoundErr(t.ctx, t.T(), t.bucket, t.in.Name().GcsObjectName())
}

func (t *FileStreamingWritesTest) TestUnlinkLocalFileFollowedByOutOfOrderWriteAndTruncate() {
	assert.True(t.T(), t.in.IsLocal())
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(t.ctx, []byte("tacos"), 0, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)

	t.in.Unlink(t.ctx)

	// Out-of-order write and backward truncate after Unlink must not flush or
	// fall back to staged writes, and must not create the deleted object on GCS.
	gcsSynced, err = t.in.Write(t.ctx, []byte("x"), 100, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Nil(t.T(), t.in.content)
	assert.Equal(t.T(), int64(101), t.in.streamingWriteHandler.WriteFileInfo().TotalSize)

	gcsSynced, err = t.in.Truncate(t.ctx, 2, t.writeCtx)
	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Nil(t.T(), t.in.content)
	assert.Equal(t.T(), int64(2), t.in.streamingWriteHandler.WriteFileInfo().TotalSize)

	operations.ValidateObjectNotFoundErr(t.ctx, t.T(), t.bucket, t.in.Name().GcsObjectName())
}

func (t *FileStreamingWritesTest) TestUnlinkEmptySyncedFile() {
	t.createInode(emptyGCSFile)
	assert.False(t.T(), t.in.IsLocal())
	t.createStreamingWriteHandler()
	// Write some content to temp file.
	gcsSynced, err := t.in.Write(t.ctx, []byte("tacos"), 0, WriteMode, t.writeCtx)
	assert.Nil(t.T(), err)
	assert.NotNil(t.T(), t.in.streamingWriteHandler)
	assert.False(t.T(), gcsSynced)

	// Unlink.
	t.in.Unlink(t.ctx)

	assert.True(t.T(), t.in.unlinked)
}

func (t *FileStreamingWritesTest) TestWriteToFileAndFlush() {
	testCases := []struct {
		name    string
		isLocal bool
	}{
		{
			name:    "local_file",
			isLocal: true,
		},
		{
			name:    "synced_empty_file",
			isLocal: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func() {
			if tc.isLocal {
				assert.True(t.T(), t.in.IsLocal())
			} else {
				t.createInode(emptyGCSFile)
				assert.False(t.T(), t.in.IsLocal())
			}
			t.createStreamingWriteHandler()
			// Write some content to temp file.
			gcsSynced, err := t.in.Write(t.ctx, []byte("tacos"), 0, WriteMode, t.writeCtx)
			assert.Nil(t.T(), err)
			assert.NotNil(t.T(), t.in.streamingWriteHandler)
			assert.False(t.T(), gcsSynced)
			t.clock.AdvanceTime(10 * time.Second)

			err = t.in.Flush(t.ctx, t.writeCtx)

			require.Nil(t.T(), err)
			// Ensure streaming write handler cleared.
			assert.Nil(t.T(), t.in.streamingWriteHandler)
			// Verify that fileInode is no more local
			assert.False(t.T(), t.in.IsLocal())
			// Check attributes.
			size, mtime, _, err := t.in.Attributes(t.ctx, true)
			require.NoError(t.T(), err)
			assert.Equal(t.T(), uint64(len("tacos")), size)
			assert.Equal(t.T(), t.clock.Now().UTC(), mtime.UTC())
			// Validate Object on GCS.
			statReq := &gcs.StatObjectRequest{Name: t.in.Name().GcsObjectName()}
			m, _, err := t.bucket.StatObject(t.ctx, statReq)
			require.NoError(t.T(), err)
			assert.NotNil(t.T(), m)
			assert.Equal(t.T(), t.in.SourceGeneration().Object, m.Generation)
			assert.Equal(t.T(), t.in.SourceGeneration().Metadata, m.MetaGeneration)
			assert.Equal(t.T(), uint64(len("tacos")), m.Size)
			// Mtime metadata is not written for streaming writes.
			assert.Equal(t.T(), "", m.Metadata["gcsfuse_mtime"])
			contents, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
			require.NoError(t.T(), err)
			assert.Equal(t.T(), "tacos", string(contents))
		})
	}
}

func (t *FileStreamingWritesTest) TestFlushEmptyFile() {
	testCases := []struct {
		name    string
		isLocal bool
	}{
		{
			name:    "local_file",
			isLocal: true,
		},
		{
			name:    "synced_empty_file",
			isLocal: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func() {
			if tc.isLocal {
				assert.True(t.T(), t.in.IsLocal())
			} else {
				t.createInode(emptyGCSFile)
				assert.False(t.T(), t.in.IsLocal())
			}
			t.clock.AdvanceTime(10 * time.Second)
			t.createStreamingWriteHandler()

			err := t.in.Flush(t.ctx, t.writeCtx)

			require.Nil(t.T(), err)
			// Ensure streaming write handler cleared.
			assert.Nil(t.T(), t.in.streamingWriteHandler)
			// Verify that fileInode is no more local
			assert.False(t.T(), t.in.IsLocal())
			// Check attributes.
			size, mtime, _, err := t.in.Attributes(t.ctx, true)
			require.NoError(t.T(), err)
			assert.Equal(t.T(), uint64(0), size)
			// For synced file, mtime is updated by SetInodeAttributes call.
			if tc.isLocal {
				assert.Equal(t.T(), t.clock.Now().UTC(), mtime.UTC())
			}
			// Validate Object on GCS.
			statReq := &gcs.StatObjectRequest{Name: t.in.Name().GcsObjectName()}
			m, _, err := t.bucket.StatObject(t.ctx, statReq)
			require.NoError(t.T(), err)
			assert.NotNil(t.T(), m)
			assert.Equal(t.T(), t.in.SourceGeneration().Object, m.Generation)
			assert.Equal(t.T(), t.in.SourceGeneration().Metadata, m.MetaGeneration)
			assert.Equal(t.T(), uint64(0), m.Size)
			// Mtime metadata is not written for streaming writes.
			assert.Equal(t.T(), "", m.Metadata["gcsfuse_mtime"])
			contents, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
			require.NoError(t.T(), err)
			assert.Equal(t.T(), "", string(contents))
		})
	}
}

func (t *FileStreamingWritesTest) TestFlushClobberedFile() {
	testCases := []struct {
		name    string
		isLocal bool
	}{
		{
			name:    "local_file",
			isLocal: true,
		},
		{
			name:    "synced_empty_file",
			isLocal: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func() {
			if tc.isLocal {
				assert.True(t.T(), t.in.IsLocal())
			} else {
				t.createInode(emptyGCSFile)
				assert.False(t.T(), t.in.IsLocal())
			}
			t.createStreamingWriteHandler()
			t.clock.AdvanceTime(10 * time.Second)
			// Clobber the file.
			objWritten, err := storageutil.CreateObject(t.ctx, t.bucket, fileName, []byte("taco"))
			require.Nil(t.T(), err)

			err = t.in.Flush(t.ctx, t.writeCtx)

			require.Error(t.T(), err)
			var fileClobberedError *gcsfuse_errors.FileClobberedError
			assert.ErrorAs(t.T(), err, &fileClobberedError)
			// Validate Object on GCS not updated.
			statReq := &gcs.StatObjectRequest{Name: t.in.Name().GcsObjectName()}
			objGot, _, err := t.bucket.StatObject(t.ctx, statReq)
			assert.Nil(t.T(), err)
			assert.Equal(t.T(), storageutil.ConvertObjToMinObject(objWritten), objGot)
		})
	}
}

func (t *FileStreamingWritesTest) TestWriteToFileAndSync() {
	testCases := []struct {
		name    string
		isLocal bool
	}{
		{
			name:    "local_file",
			isLocal: true,
		},
		{
			name:    "synced_empty_file",
			isLocal: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func() {
			if tc.isLocal {
				assert.True(t.T(), t.in.IsLocal())
			} else {
				t.createInode(emptyGCSFile)
				assert.False(t.T(), t.in.IsLocal())
			}
			t.createStreamingWriteHandler()
			// Write some content to temp file.
			gcsSynced, err := t.in.Write(t.ctx, []byte("tacos"), 0, WriteMode, t.writeCtx)
			assert.Nil(t.T(), err)
			assert.NotNil(t.T(), t.in.streamingWriteHandler)
			assert.False(t.T(), gcsSynced)
			t.clock.AdvanceTime(10 * time.Second)

			gcsSynced, err = t.in.Sync(t.ctx, t.writeCtx)

			require.Nil(t.T(), err)
			assert.False(t.T(), gcsSynced)
			// Ensure streaming write handler not cleared.
			assert.NotNil(t.T(), t.in.streamingWriteHandler)
			// Validate Object not written on GCS.
			statReq := &gcs.StatObjectRequest{Name: t.in.Name().GcsObjectName()}
			m, _, err := t.bucket.StatObject(t.ctx, statReq)
			if tc.isLocal {
				require.Error(t.T(), err)
				var notFoundErr *gcs.NotFoundError
				assert.ErrorAs(t.T(), err, &notFoundErr)
			} else {
				require.NoError(t.T(), err)
				assert.NotNil(t.T(), m)
				assert.Equal(t.T(), uint64(0), m.Size)
			}
		})
	}
}

func (t *FileStreamingWritesTest) TestSourceGenerationSizeForLocalFileIsReflected() {
	t.createStreamingWriteHandler()
	assert.True(t.T(), t.in.IsLocal())
	gcsSynced, err := t.in.Write(context.Background(), []byte(setup.GenerateRandomString(5)), 0, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)

	sg := t.in.SourceGeneration()
	assert.Nil(t.T(), t.backingObj)
	assert.EqualValues(t.T(), 0, sg.Object)
	assert.EqualValues(t.T(), 0, sg.Metadata)
	assert.EqualValues(t.T(), 5, sg.Size)
}

func (t *FileStreamingWritesTest) TestSourceGenerationSizeForSyncedFileIsReflected() {
	t.createInode(emptyGCSFile)
	assert.False(t.T(), t.in.IsLocal())
	t.createStreamingWriteHandler()
	gcsSynced, err := t.in.Write(context.Background(), []byte(setup.GenerateRandomString(5)), 0, WriteMode, t.writeCtx)
	require.NoError(t.T(), err)
	assert.False(t.T(), gcsSynced)

	sg := t.in.SourceGeneration()
	assert.EqualValues(t.T(), t.backingObj.Generation, sg.Object)
	assert.EqualValues(t.T(), t.backingObj.MetaGeneration, sg.Metadata)
	assert.EqualValues(t.T(), 5, sg.Size)
}

func (t *FileStreamingWritesTest) TestTruncateOnFileUsingTempFileDoesNotRecreateStreamingWriteHandler() {
	t.createStreamingWriteHandler()
	assert.True(t.T(), t.in.IsLocal())
	// Out of order write.
	gcsSynced, err := t.in.Write(t.ctx, []byte("taco"), 2, WriteMode, t.writeCtx)
	require.Nil(t.T(), err)
	assert.True(t.T(), gcsSynced)
	// Ensure streaming write handler cleared and temp file created.
	assert.Nil(t.T(), t.in.streamingWriteHandler)
	assert.NotNil(t.T(), t.in.content)

	gcsSynced, err = t.in.Truncate(t.ctx, 10, t.writeCtx)
	require.Nil(t.T(), err)
	assert.False(t.T(), gcsSynced)

	// Ensure streaming write handler not re-created.
	assert.Nil(t.T(), t.in.streamingWriteHandler)
	// The inode should agree about the new size.
	size, _, _, err := t.in.Attributes(t.ctx, true)
	require.Nil(t.T(), err)
	assert.Equal(t.T(), uint64(10), size)
	// sync file and validate content
	gcsSynced, err = t.in.Sync(t.ctx, t.writeCtx)
	require.Nil(t.T(), err)
	assert.True(t.T(), gcsSynced)
	// Read the object's contents.
	contents, err := storageutil.ReadObject(t.ctx, t.bucket, t.in.Name().GcsObjectName())
	require.NoError(t.T(), err)
	assert.Equal(t.T(), "\x00\x00taco\x00\x00\x00\x00", string(contents))
}

func (t *FileStreamingWritesTest) TestDeRegisterFileHandle() {
	tbl := []struct {
		name                       string
		readonly                   bool
		currentVal                 int32
		expectedVal                int32
		isStreamingWriteHandlerNil bool
	}{
		{
			name:                       "ReadOnlyHandle",
			readonly:                   true,
			currentVal:                 10,
			expectedVal:                10,
			isStreamingWriteHandlerNil: false,
		},
		{
			name:                       "NonZeroCurrentValueForWriteHandle",
			readonly:                   false,
			currentVal:                 10,
			expectedVal:                9,
			isStreamingWriteHandlerNil: false,
		},
		{
			name:                       "LastWriteHandleToDeregister",
			readonly:                   false,
			currentVal:                 1,
			expectedVal:                0,
			isStreamingWriteHandlerNil: true,
		},
	}
	for _, tc := range tbl {
		t.Run(tc.name, func() {
			t.writeCtx.Config = &cfg.Config{Write: *getWriteConfig()}
			t.in.writeHandleCount = tc.currentVal
			t.createStreamingWriteHandler()

			t.in.DeRegisterFileHandle(t.ctx, tc.readonly)

			assert.Equal(t.T(), tc.expectedVal, t.in.writeHandleCount)
			if tc.isStreamingWriteHandlerNil {
				assert.Nil(t.T(), t.in.streamingWriteHandler)
			} else {
				assert.NotNil(t.T(), t.in.streamingWriteHandler)
			}
		})
	}
}

func (t *FileStreamingWritesTest) TestWriteHandlerGetsOperationContext() {
	testCases := []struct {
		name string
		op   func(ctx context.Context)
	}{
		{
			name: "Unlink",
			op:   func(ctx context.Context) { t.in.Unlink(ctx) },
		},
		{
			name: "DeRegisterLastWriteHandle",
			op:   func(ctx context.Context) { t.in.DeRegisterFileHandle(ctx, false) },
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func() {
			var handlerCtx context.Context
			t.in.writeHandleCount = 1
			t.in.streamingWriteHandler = &FakeWriteHandler{
				UnlinkFunc: func(ctx context.Context) { handlerCtx = ctx },
				DestroyFunc: func(ctx context.Context) error {
					handlerCtx = ctx
					return nil
				},
			}
			opCtx, cancel := context.WithCancel(context.Background())
			defer cancel()

			tc.op(opCtx)

			assert.Same(t.T(), opCtx, handlerCtx)
		})
	}
}

// FakeWriteHandler is a test double for streamingwrites.WriteHandler.
type FakeWriteHandler struct {
	WriteFunc   func(data []byte, offset int64) error
	FlushFunc   func() (*gcs.MinObject, error)
	DestroyFunc func(ctx context.Context) error
	UnlinkFunc  func(ctx context.Context)
}

func (t *FakeWriteHandler) Write(ctx context.Context, data []byte, offset int64) error {
	if t.WriteFunc != nil {
		return t.WriteFunc(data, offset)
	}
	return nil
}

func (t *FakeWriteHandler) Flush(ctx context.Context) (*gcs.MinObject, error) {
	if t.FlushFunc != nil {
		return t.FlushFunc()
	}
	return nil, nil
}

func (t *FakeWriteHandler) WriteFileInfo() streamingwrites.WriteFileInfo {
	return streamingwrites.WriteFileInfo{
		TotalSize: 0,
		Mtime:     time.Time{},
	}
}

func (t *FakeWriteHandler) Sync(ctx context.Context) (*gcs.MinObject, error) { return nil, nil }
func (t *FakeWriteHandler) SetMtime(_ time.Time)                             {}
func (t *FakeWriteHandler) Truncate(_ int64) error                           { return nil }

func (t *FakeWriteHandler) Destroy(ctx context.Context) error {
	if t.DestroyFunc != nil {
		return t.DestroyFunc(ctx)
	}
	return nil
}

func (t *FakeWriteHandler) Unlink(ctx context.Context) {
	if t.UnlinkFunc != nil {
		t.UnlinkFunc(ctx)
	}
}

func (t *FakeWriteHandler) SetTotalSize() {}

func (t *FileStreamingWritesTest) TestWriteUsingStreamingWriteHandlerFails() {
	t.createStreamingWriteHandler()
	assert.True(t.T(), t.in.IsLocal())
	writeErr := errors.New("write error")
	t.in.streamingWriteHandler = &FakeWriteHandler{
		WriteFunc: func(data []byte, offset int64) error {
			return writeErr
		},
	}

	gcsSynced, err := t.in.Write(context.Background(), []byte("hello"), 0, WriteMode, t.writeCtx)

	require.Error(t.T(), err)
	assert.False(t.T(), gcsSynced)
	assert.Regexp(t.T(), writeErr.Error(), err.Error())
}
