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
	"testing"
	"testing/synctest"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGarbageCollectionDelay(t *testing.T) {
	// Exercise both bounds and sub-minute precision without a statistical test.
	for _, offset := range []time.Duration{0, 123 * time.Millisecond, 29*time.Minute - time.Nanosecond} {
		delay := garbageCollectionDelay(func(n time.Duration) time.Duration {
			assert.Equal(t, 29*time.Minute, n)
			return offset
		})
		assert.Equal(t, time.Minute+offset, delay)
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
						assert.GreaterOrEqual(t, time.Since(start), time.Minute)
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
		time.Sleep(time.Minute - time.Nanosecond)
		cancel()
		time.Sleep(time.Hour)
		synctest.Wait()
		bucket.AssertNumberOfCalls(t, "ListObjects", 0)
	})
}
