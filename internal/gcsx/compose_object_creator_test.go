// Copyright 2015 Google LLC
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

package gcsx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

////////////////////////////////////////////////////////////////////////
// Boilerplate
////////////////////////////////////////////////////////////////////////

const prefix = ".gcsfuse_tmp/"

type composeObjectCreatorHelper struct {
	assert      *assert.Assertions
	require     *require.Assertions
	ctx         context.Context
	bucket      *storage.TestifyMockBucket
	creator     objectCreator
	srcObject   gcs.Object
	srcContents string
	mtime       time.Time
}

func newComposeObjectCreatorHelper(t *testing.T) *composeObjectCreatorHelper {
	h := &composeObjectCreatorHelper{
		assert:  assert.New(t),
		require: require.New(t),
		ctx:     context.Background(),
	}

	h.bucket = new(storage.TestifyMockBucket)
	h.creator = newComposeObjectCreator(prefix, h.bucket)
	return h
}

func (h *composeObjectCreatorHelper) call() (*gcs.Object, error) {
	return h.creator.Create(
		h.ctx,
		h.srcObject.Name,
		&h.srcObject,
		&h.mtime,
		chunkRetryDeadlineSecs,
		chunkTransferTimeoutSecs,
		strings.NewReader(h.srcContents))
}

////////////////////////////////////////////////////////////////////////
// Tests
////////////////////////////////////////////////////////////////////////

func TestComposeObjectCreator_CallsCreateObject(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)
	h.srcContents = "taco"

	// CreateObject
	var req *gcs.CreateObjectRequest
	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), errors.New("")).
		Run(func(args mock.Arguments) {
			req = args.Get(1).(*gcs.CreateObjectRequest)
		})

	// Call
	_, err := h.call()
	h.assert.Error(err)

	h.require.NotNil(req)
	h.assert.True(strings.HasPrefix(req.Name, prefix), "Name: %s", req.Name)
	if h.assert.NotNil(req.GenerationPrecondition) {
		h.assert.Equal(int64(0), *req.GenerationPrecondition)
	}

	b, err := io.ReadAll(req.Contents)
	h.require.NoError(err)
	h.assert.Equal(h.srcContents, string(b))
}

func TestComposeObjectCreator_CreateObjectFails(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), errors.New("taco"))

	// Call
	_, err := h.call()

	h.assert.ErrorContains(err, "CreateObject")
	h.assert.ErrorContains(err, "taco")
}

func TestComposeObjectCreator_CreateObjectReturnsPreconditionError(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), &gcs.PreconditionError{Err: errors.New("taco")})

	// Call
	_, err := h.call()

	var preconditionErr *gcs.PreconditionError
	h.assert.ErrorAs(err, &preconditionErr)
	h.assert.ErrorContains(err, "CreateObject")
	h.assert.ErrorContains(err, "taco")
}

func TestComposeObjectCreator_CallsComposeObjects(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)
	h.srcObject.Name = "foo"
	h.srcObject.Generation = 17
	h.srcObject.MetaGeneration = 23
	h.mtime = time.Now().Add(123 * time.Second)

	// CreateObject
	tmpObject := &gcs.Object{
		Name:       "bar",
		Generation: 19,
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	var req *gcs.ComposeObjectsRequest
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), errors.New("")).
		Run(func(args mock.Arguments) {
			req = args.Get(1).(*gcs.ComposeObjectsRequest)
		})

	// DeleteObject
	h.bucket.On("DeleteObject", mock.Anything, mock.MatchedBy(func(r *gcs.DeleteObjectRequest) bool {
		return r.Name == tmpObject.Name
	})).Return(nil)

	// Call
	_, err := h.call()
	h.assert.Error(err)

	h.require.NotNil(req)
	h.assert.Equal(h.srcObject.Name, req.DstName)
	if h.assert.NotNil(req.DstGenerationPrecondition) {
		h.assert.Equal(h.srcObject.Generation, *req.DstGenerationPrecondition)
	}
	if h.assert.NotNil(req.DstMetaGenerationPrecondition) {
		h.assert.Equal(h.srcObject.MetaGeneration, *req.DstMetaGenerationPrecondition)
	}

	h.assert.Equal(1, len(req.Metadata))
	h.assert.Equal(h.mtime.UTC().Format(time.RFC3339Nano), req.Metadata["gcsfuse_mtime"])

	h.require.Equal(2, len(req.Sources))
	var src gcs.ComposeSource

	src = req.Sources[0]
	h.assert.Equal(h.srcObject.Name, src.Name)
	h.assert.Equal(h.srcObject.Generation, src.Generation)

	src = req.Sources[1]
	h.assert.Equal(tmpObject.Name, src.Name)
	h.assert.Equal(tmpObject.Generation, src.Generation)
	h.assert.True(req.DeleteSourceObjects)
}

func TestComposeObjectCreator_CallsComposeObjectsWithObjectProperties(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)
	h.srcObject.Name = "foo"
	h.srcObject.Generation = 17
	h.srcObject.MetaGeneration = 23
	h.srcObject.CacheControl = "testCacheControl"
	h.srcObject.ContentDisposition = "inline"
	h.srcObject.ContentEncoding = "gzip"
	h.srcObject.ContentType = "text/plain"
	h.srcObject.CustomTime = "2022-04-02T00:30:00Z"
	h.srcObject.EventBasedHold = true
	h.srcObject.StorageClass = "STANDARD"
	h.srcObject.Metadata = map[string]string{
		"test_key": "test_value",
	}
	h.mtime = time.Now().Add(123 * time.Second)

	// CreateObject
	tmpObject := &gcs.Object{
		Name:       "bar",
		Generation: 19,
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	var req *gcs.ComposeObjectsRequest
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), errors.New("")).
		Run(func(args mock.Arguments) {
			req = args.Get(1).(*gcs.ComposeObjectsRequest)
		})

	// DeleteObject
	h.bucket.On("DeleteObject", mock.Anything, mock.MatchedBy(func(r *gcs.DeleteObjectRequest) bool {
		return r.Name == tmpObject.Name
	})).Return(nil)

	// Call
	_, _ = h.call()

	h.require.NotNil(req)
	h.assert.Equal(h.srcObject.Name, req.DstName)
	if h.assert.NotNil(req.DstGenerationPrecondition) {
		h.assert.Equal(h.srcObject.Generation, *req.DstGenerationPrecondition)
	}
	if h.assert.NotNil(req.DstMetaGenerationPrecondition) {
		h.assert.Equal(h.srcObject.MetaGeneration, *req.DstMetaGenerationPrecondition)
	}
	h.assert.Equal(h.srcObject.CacheControl, req.CacheControl)
	h.assert.Equal(h.srcObject.ContentDisposition, req.ContentDisposition)
	h.assert.Equal(h.srcObject.ContentEncoding, req.ContentEncoding)
	h.assert.Equal(h.srcObject.ContentType, req.ContentType)
	h.assert.Equal(h.srcObject.CustomTime, req.CustomTime)
	h.assert.False(req.EventBasedHold)

	h.assert.Equal(2, len(req.Metadata))
	h.assert.Equal(h.mtime.UTC().Format(time.RFC3339Nano), req.Metadata["gcsfuse_mtime"])
	h.assert.Equal("test_value", req.Metadata["test_key"])

	h.require.Equal(2, len(req.Sources))
	var src gcs.ComposeSource

	src = req.Sources[0]
	h.assert.Equal(h.srcObject.Name, src.Name)
	h.assert.Equal(h.srcObject.Generation, src.Generation)

	src = req.Sources[1]
	h.assert.Equal(tmpObject.Name, src.Name)
	h.assert.Equal(tmpObject.Generation, src.Generation)
	h.assert.True(req.DeleteSourceObjects)
}

func TestComposeObjectCreator_ComposeObjectsFails(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	tmpObject := &gcs.Object{
		Name: "bar",
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), errors.New("taco"))

	// DeleteObject
	h.bucket.On("DeleteObject", mock.Anything, mock.MatchedBy(func(r *gcs.DeleteObjectRequest) bool {
		return r.Name == tmpObject.Name
	})).Return(nil)

	// Call
	_, err := h.call()

	h.assert.ErrorContains(err, "ComposeObjects")
	h.assert.ErrorContains(err, "taco")
}

func TestComposeObjectCreator_ComposeObjectsReturnsPreconditionError(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	tmpObject := &gcs.Object{
		Name: "bar",
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), &gcs.PreconditionError{Err: errors.New("taco")})

	// StatObject: the temporary object still exists, so no attempt was committed.
	h.bucket.On("StatObject", mock.Anything, mock.MatchedBy(func(r *gcs.StatObjectRequest) bool {
		return r.Name == tmpObject.Name && r.ForceFetchFromGcs
	})).Return(&gcs.MinObject{Name: tmpObject.Name}, &gcs.ExtendedObjectAttributes{}, nil)

	// DeleteObject
	h.bucket.On("DeleteObject", mock.Anything, mock.MatchedBy(func(r *gcs.DeleteObjectRequest) bool {
		return r.Name == tmpObject.Name
	})).Return(nil)

	// Call
	_, err := h.call()

	var preconditionErr *gcs.PreconditionError
	h.assert.ErrorAs(err, &preconditionErr)
	h.assert.ErrorContains(err, "ComposeObjects")
	h.assert.ErrorContains(err, "taco")
}

func TestComposeObjectCreator_ComposeObjectsReturnsNotFoundError(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	tmpObject := &gcs.Object{
		Name: "bar",
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), &gcs.NotFoundError{Err: errors.New("taco")})

	// StatObject: the temporary object still exists, so no attempt was committed.
	h.bucket.On("StatObject", mock.Anything, mock.MatchedBy(func(r *gcs.StatObjectRequest) bool {
		return r.Name == tmpObject.Name && r.ForceFetchFromGcs
	})).Return(&gcs.MinObject{Name: tmpObject.Name}, &gcs.ExtendedObjectAttributes{}, nil)

	// DeleteObject
	h.bucket.On("DeleteObject", mock.Anything, mock.MatchedBy(func(r *gcs.DeleteObjectRequest) bool {
		return r.Name == tmpObject.Name
	})).Return(nil)

	// Call
	_, err := h.call()

	var preconditionErr *gcs.PreconditionError
	h.assert.ErrorAs(err, &preconditionErr)
	h.assert.ErrorContains(err, "ComposeObjects")
	h.assert.ErrorContains(err, "taco")
}

func TestComposeObjectCreator_CancelledComposeCleanup(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)
	ctx, cancel := context.WithCancel(h.ctx)
	defer cancel()
	h.ctx = ctx
	tmp := &gcs.Object{Name: prefix + "tmp"}
	h.bucket.On("CreateObject", mock.Anything, mock.Anything).Return(tmp, nil).Once()
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { cancel() }).Return((*gcs.Object)(nil), context.Canceled).Once()
	// The server may have committed the compose and already deleted the source.
	gone := fmt.Errorf("delete: %w", &gcs.NotFoundError{Err: errors.New("already gone")})
	h.bucket.On("DeleteObject", mock.Anything, &gcs.DeleteObjectRequest{Name: tmp.Name}).
		Run(func(args mock.Arguments) {
			cleanupCtx := args.Get(0).(context.Context)
			assert.NoError(t, cleanupCtx.Err())
			_, ok := cleanupCtx.Deadline()
			assert.True(t, ok)
		}).Return(gone).Once()

	_, err := h.call()

	require.ErrorIs(t, err, context.Canceled)
	assert.NotErrorIs(t, err, gone)
	h.bucket.AssertExpectations(t)
}

func TestComposeObjectCreator_CleanupTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newComposeObjectCreatorHelper(t)
		composeErr := errors.New("compose failed")
		h.bucket.On("CreateObject", mock.Anything, mock.Anything).Return(&gcs.Object{Name: prefix + "tmp"}, nil).Once()
		h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).Return((*gcs.Object)(nil), composeErr).Once()
		h.bucket.On("DeleteObject", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			cleanupCtx := args.Get(0).(context.Context)
			_, ok := cleanupCtx.Deadline()
			require.True(t, ok, "cleanup must have a deadline")
			<-cleanupCtx.Done()
			assert.ErrorIs(t, cleanupCtx.Err(), context.DeadlineExceeded)
		}).Return(context.DeadlineExceeded).Once()

		start := time.Now()
		_, err := h.call()

		assert.Equal(t, 5*time.Second, time.Since(start))
		assert.ErrorIs(t, err, composeErr)
		assert.NotErrorIs(t, err, context.DeadlineExceeded)
	})
}

func TestComposeObjectCreator_ComposeObjectsFails_DeleteObjectFails(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	tmpObject := &gcs.Object{
		Name: "bar",
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	composeErr := errors.New("compose failed")
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return((*gcs.Object)(nil), composeErr)

	// A typed cleanup error must not change the caller's errno mapping.
	deleteErr := &gcs.PreconditionError{Err: errors.New("delete failed")}
	h.bucket.On("DeleteObject", mock.Anything, &gcs.DeleteObjectRequest{Name: tmpObject.Name}).
		Return(deleteErr).Once()

	_, err := h.call()

	h.assert.ErrorContains(err, "ComposeObjects")
	h.assert.ErrorIs(err, composeErr)
	h.assert.NotErrorIs(err, deleteErr)
	h.bucket.AssertExpectations(t)
}

func TestComposeObjectCreator_ComposeSucceeds(t *testing.T) {
	h := newComposeObjectCreatorHelper(t)

	// CreateObject
	tmpObject := &gcs.Object{
		Name: "bar",
	}

	h.bucket.On("CreateObject", mock.Anything, mock.Anything).
		Return(tmpObject, nil)

	// ComposeObjects
	composed := &gcs.Object{}
	h.bucket.On("ComposeObjects", mock.Anything, mock.Anything).
		Return(composed, nil)

	// Call
	o, err := h.call()

	h.require.NoError(err)
	h.assert.Equal(composed, o)
}

////////////////////////////////////////////////////////////////////////
// Compose requests committed by an attempt that returned an error
////////////////////////////////////////////////////////////////////////

// retriedComposeBucket simulates a compose request that is retried after a
// transient error. All other requests go to the wrapped bucket.
type retriedComposeBucket struct {
	gcs.Bucket
	// commitFirstAttempt is true if the attempt that returned the transient error
	// was committed.
	commitFirstAttempt bool
	// beforeRetry, if set, is what another writer does between the attempts.
	beforeRetry func()
	// retryErr, if set, replaces the result of the retry.
	retryErr error
	// statErr, if set, is returned for all stat requests.
	statErr error
}

func (b *retriedComposeBucket) ComposeObjects(ctx context.Context, req *gcs.ComposeObjectsRequest) (*gcs.Object, error) {
	if b.commitFirstAttempt {
		if _, err := b.Bucket.ComposeObjects(ctx, req); err != nil {
			return nil, err
		}
	}
	if b.beforeRetry != nil {
		b.beforeRetry()
	}
	if b.retryErr != nil {
		return nil, b.retryErr
	}
	return b.Bucket.ComposeObjects(ctx, req)
}

func (b *retriedComposeBucket) StatObject(ctx context.Context, req *gcs.StatObjectRequest) (*gcs.MinObject, *gcs.ExtendedObjectAttributes, error) {
	if b.statErr != nil {
		return nil, nil, b.statErr
	}
	return b.Bucket.StatObject(ctx, req)
}

const (
	composeTestName     = "foo"
	composeTestContents = "taco"
	composeTestAppended = "burrito"
)

func createSourceObject(t *testing.T) (gcs.Bucket, *gcs.Object) {
	t.Helper()
	bucket := fake.NewFakeBucket(timeutil.RealClock(), "some_bucket", gcs.BucketType{})
	srcObject, err := storageutil.CreateObject(t.Context(), bucket, composeTestName, []byte(composeTestContents))
	require.NoError(t, err)
	return bucket, srcObject
}

func appendToObject(t *testing.T, bucket gcs.Bucket, srcObject *gcs.Object, contents string) (*gcs.Object, error) {
	t.Helper()
	mtime := time.Now()
	return newComposeObjectCreator(prefix, bucket).Create(
		t.Context(),
		srcObject.Name,
		srcObject,
		&mtime,
		chunkRetryDeadlineSecs,
		chunkTransferTimeoutSecs,
		strings.NewReader(contents))
}

func assertObjectContents(t *testing.T, bucket gcs.Bucket, want string) {
	t.Helper()
	contents, err := storageutil.ReadObject(t.Context(), bucket, composeTestName)
	require.NoError(t, err)
	assert.Equal(t, want, string(contents))
}

func assertNoTemporaryObjects(t *testing.T, bucket gcs.Bucket) {
	t.Helper()
	listing, err := bucket.ListObjects(t.Context(), &gcs.ListObjectsRequest{Prefix: prefix})
	require.NoError(t, err)
	assert.Empty(t, listing.MinObjects)
}

func TestComposeObjectCreator_EarlierAttemptWasCommitted(t *testing.T) {
	testCases := []struct {
		name     string
		retryErr error
	}{
		// The source generation is gone, as in buckets without object versioning.
		{name: "not_found"},
		// The source generation still exists, but the destination has a new one.
		{name: "precondition_failed", retryErr: &gcs.PreconditionError{Err: errors.New("taco")}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bucket, srcObject := createSourceObject(t)

			o, err := appendToObject(t, &retriedComposeBucket{
				Bucket:             bucket,
				commitFirstAttempt: true,
				retryErr:           tc.retryErr,
			}, srcObject, composeTestAppended)

			require.NoError(t, err)
			m, _, err := bucket.StatObject(t.Context(), &gcs.StatObjectRequest{Name: composeTestName})
			require.NoError(t, err)
			assert.Equal(t, m.Generation, o.Generation)
			assert.NotEqual(t, srcObject.Generation, o.Generation)
			assertObjectContents(t, bucket, composeTestContents+composeTestAppended)
			assertNoTemporaryObjects(t, bucket)
			// The result can be appended to again.
			_, err = appendToObject(t, bucket, o, composeTestAppended)
			require.NoError(t, err)
			assertObjectContents(t, bucket, composeTestContents+composeTestAppended+composeTestAppended)
		})
	}
}

func TestComposeObjectCreator_ObjectOfAnotherWriterIsNotAdopted(t *testing.T) {
	ctx := context.Background()
	const appended = composeTestContents + composeTestAppended
	testCases := []struct {
		name               string
		commitFirstAttempt bool
		write              func(t *testing.T, bucket gcs.Bucket, srcObject *gcs.Object)
		wantContents       string
	}{
		{
			name: "same_append_by_another_mount",
			write: func(t *testing.T, bucket gcs.Bucket, srcObject *gcs.Object) {
				_, err := appendToObject(t, bucket, srcObject, composeTestAppended)
				require.NoError(t, err)
			},
			wantContents: appended,
		},
		{
			name:               "overwritten_after_commit",
			commitFirstAttempt: true,
			write: func(t *testing.T, bucket gcs.Bucket, _ *gcs.Object) {
				_, err := storageutil.CreateObject(ctx, bucket, composeTestName, []byte("enchilada!!"))
				require.NoError(t, err)
			},
			wantContents: "enchilada!!",
		},
		{
			name:               "composed_after_commit_with_same_size",
			commitFirstAttempt: true,
			write: func(t *testing.T, bucket gcs.Bucket, _ *gcs.Object) {
				a, err := storageutil.CreateObject(ctx, bucket, "a", []byte("ench"))
				require.NoError(t, err)
				b, err := storageutil.CreateObject(ctx, bucket, "b", []byte("ilada!!"))
				require.NoError(t, err)
				_, err = bucket.ComposeObjects(ctx, &gcs.ComposeObjectsRequest{
					DstName: composeTestName,
					Sources: []gcs.ComposeSource{{Name: a.Name}, {Name: b.Name}},
				})
				require.NoError(t, err)
			},
			wantContents: "enchilada!!",
		},
		{
			name:               "updated_after_commit",
			commitFirstAttempt: true,
			write: func(t *testing.T, bucket gcs.Bucket, _ *gcs.Object) {
				value := "value"
				_, err := bucket.UpdateObject(ctx, &gcs.UpdateObjectRequest{
					Name:     composeTestName,
					Metadata: map[string]*string{"key": &value},
				})
				require.NoError(t, err)
			},
			wantContents: appended,
		},
		{
			name:               "deleted_after_commit",
			commitFirstAttempt: true,
			write: func(t *testing.T, bucket gcs.Bucket, _ *gcs.Object) {
				require.NoError(t, bucket.DeleteObject(ctx, &gcs.DeleteObjectRequest{Name: composeTestName}))
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bucket, srcObject := createSourceObject(t)

			_, err := appendToObject(t, &retriedComposeBucket{
				Bucket:             bucket,
				commitFirstAttempt: tc.commitFirstAttempt,
				beforeRetry:        func() { tc.write(t, bucket, srcObject) },
			}, srcObject, composeTestAppended)

			var preconditionErr *gcs.PreconditionError
			require.ErrorAs(t, err, &preconditionErr)
			if tc.wantContents != "" {
				assertObjectContents(t, bucket, tc.wantContents)
			}
			assertNoTemporaryObjects(t, bucket)
		})
	}
}

func TestComposeObjectCreator_StatAfterFailedComposeFails(t *testing.T) {
	bucket, srcObject := createSourceObject(t)

	_, err := appendToObject(t, &retriedComposeBucket{
		Bucket:             bucket,
		commitFirstAttempt: true,
		statErr:            errors.New("taco"),
	}, srcObject, composeTestAppended)

	var preconditionErr *gcs.PreconditionError
	assert.ErrorAs(t, err, &preconditionErr)
}
