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

package gcsx

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGarbageCollectOnce_StalenessThreshold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bucket := new(storage.TestifyMockBucket)
		cutoff := time.Now().Add(-30 * time.Minute)
		objects := []*gcs.MinObject{
			{Name: prefix + "a", Updated: gcs.TimeToNS(cutoff.Add(time.Nanosecond))},
			{Name: prefix + "b", Updated: gcs.TimeToNS(cutoff)},
			{Name: prefix + "c", Updated: gcs.TimeToNS(cutoff.Add(-time.Nanosecond))},
		}
		bucket.On("ListObjects", mock.Anything, &gcs.ListObjectsRequest{Prefix: prefix}).
			Return(&gcs.Listing{MinObjects: objects}, nil).Once()
		for _, obj := range objects[1:] {
			bucket.On("DeleteObject", mock.Anything, &gcs.DeleteObjectRequest{Name: obj.Name}).Return(nil).Once()
		}

		deleted, err := garbageCollectOnce(t.Context(), prefix, bucket)

		require.NoError(t, err)
		assert.Equal(t, uint64(2), deleted)
		bucket.AssertExpectations(t)
	})
}

func TestGarbageCollectOnce_DeleteErrors(t *testing.T) {
	gone := fmt.Errorf("delete: %w", &gcs.NotFoundError{Err: errors.New("already gone")})
	denied := errors.New("permission denied")
	for _, tc := range []struct {
		name       string
		deleteErrs []error
		wantErr    error
	}{
		{name: "concurrent deletion", deleteErrs: []error{gone, nil, gone}},
		{name: "partial failure", deleteErrs: []error{denied, gone, errors.New("unavailable"), nil}, wantErr: denied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bucket := new(storage.TestifyMockBucket)
			listing := &gcs.Listing{}
			stale := gcs.TimeToNS(time.Now().Add(-time.Hour))
			for i, deleteErr := range tc.deleteErrs {
				name := fmt.Sprintf("%s%d", prefix, i)
				listing.MinObjects = append(listing.MinObjects, &gcs.MinObject{Name: name, Updated: stale})
				bucket.On("DeleteObject", mock.Anything, &gcs.DeleteObjectRequest{Name: name}).Return(deleteErr).Once()
			}
			bucket.On("ListObjects", mock.Anything, mock.Anything).Return(listing, nil).Once()

			deleted, err := garbageCollectOnce(t.Context(), prefix, bucket)

			assert.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.ErrorContains(t, err, "failed to delete 2")
				assert.ErrorContains(t, err, prefix+"0")
			}
			assert.Equal(t, uint64(1), deleted)
			bucket.AssertExpectations(t)
		})
	}
}

func TestGarbageCollectOnce_AlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	bucket := new(storage.TestifyMockBucket)

	deleted, err := garbageCollectOnce(ctx, prefix, bucket)

	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, deleted)
	bucket.AssertNumberOfCalls(t, "ListObjects", 0)
}

func TestGarbageCollectOnce_CancelDuringDelete(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	bucket := new(storage.TestifyMockBucket)
	stale := gcs.TimeToNS(time.Now().Add(-time.Hour))
	listing := &gcs.Listing{MinObjects: []*gcs.MinObject{
		{Name: prefix + "a", Updated: stale},
		{Name: prefix + "b", Updated: stale},
	}}
	bucket.On("ListObjects", mock.Anything, mock.Anything).Return(listing, nil).Once()
	// Cancellation must prevent a second DELETE even if the first one succeeds.
	bucket.On("DeleteObject", mock.Anything, mock.Anything).Run(func(mock.Arguments) { cancel() }).Return(nil)

	deleted, err := garbageCollectOnce(ctx, prefix, bucket)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, uint64(1), deleted)
	bucket.AssertNumberOfCalls(t, "DeleteObject", 1)
}

func TestGarbageCollectionDelay(t *testing.T) {
	// Exercise both bounds and sub-minute precision without a statistical test.
	for _, offset := range []time.Duration{0, 123 * time.Millisecond, 20*time.Minute - time.Nanosecond} {
		delay := garbageCollectionDelay(func(n time.Duration) time.Duration {
			assert.Equal(t, 20*time.Minute, n)
			return offset
		})
		assert.Equal(t, 10*time.Minute+offset, delay)
	}
}

func TestGarbageCollect_OneSweepPerMount(t *testing.T) {
	for _, tc := range []struct {
		name    string
		listErr error
	}{
		{name: "empty prefix"},
		{name: "list failure", listErr: errors.New("list failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				bucket := new(storage.TestifyMockBucket)
				start := time.Now()
				bucket.On("ListObjects", mock.Anything, &gcs.ListObjectsRequest{Prefix: prefix}).
					Run(func(mock.Arguments) {
						assert.GreaterOrEqual(t, time.Since(start), 10*time.Minute)
						assert.Less(t, time.Since(start), 30*time.Minute)
					}).Return(&gcs.Listing{}, tc.listErr)
				done := make(chan struct{})
				go func() {
					defer close(done)
					garbageCollect(ctx, prefix, bucket)
				}()

				// Advance virtual time without unmounting, including on LIST failure.
				time.Sleep(24 * time.Hour)
				synctest.Wait()
				select {
				case <-done:
				default:
					t.Error("cleanup worker did not exit after its sweep")
				}
				bucket.AssertNumberOfCalls(t, "ListObjects", 1)
			})
		})
	}
}

func TestGarbageCollect_ShutdownBeforeFirstSweep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		bucket := new(storage.TestifyMockBucket)
		go garbageCollect(ctx, prefix, bucket)
		time.Sleep(10*time.Minute - time.Nanosecond)
		cancel()
		time.Sleep(time.Hour)
		synctest.Wait()
		bucket.AssertNumberOfCalls(t, "ListObjects", 0)
	})
}
