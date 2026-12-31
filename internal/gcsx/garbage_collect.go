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
	"errors"
	"fmt"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"context"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"golang.org/x/sync/errgroup"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
)

func garbageCollectOnce(
	ctx context.Context,
	tmpObjectPrefix string,
	bucket gcs.Bucket) (objectsDeleted uint64, err error) {
	const stalenessThreshold = 30 * time.Minute
	group, ctx := errgroup.WithContext(ctx)

	// List all objects with the temporary prefix.
	minObjects := make(chan *gcs.MinObject, 100)
	group.Go(func() (err error) {
		defer close(minObjects)
		if err := ctx.Err(); err != nil {
			return err
		}
		err = storageutil.ListPrefix(ctx, bucket, tmpObjectPrefix, minObjects)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			err = fmt.Errorf("ListPrefix: %w", err)
			return
		}

		return
	})

	// Filter to the names of objects that are stale.
	now := time.Now()
	staleNames := make(chan string, 100)
	group.Go(func() (err error) {
		defer close(staleNames)
		for o := range minObjects {
			if now.Sub(o.UpdatedTime()) < stalenessThreshold {
				continue
			}

			select {
			case <-ctx.Done():
				err = ctx.Err()
				return

			case staleNames <- o.Name:
			}
		}

		return
	})

	// This is the only sweep for this mount. A failed delete shouldn't
	// prevent cleanup of the remaining stale objects.
	group.Go(func() error {
		var firstErr error
		var failed uint64
		for name := range staleNames {
			if err := ctx.Err(); err != nil {
				return err
			}
			deleteErr := bucket.DeleteObject(ctx, &gcs.DeleteObjectRequest{
				Name:       name,
				Generation: 0, // Latest generation of stale object.
			})
			if deleteErr == nil {
				atomic.AddUint64(&objectsDeleted, 1)
				continue
			}
			// Another mount may have already deleted this object.
			var notFound *gcs.NotFoundError
			if errors.As(deleteErr, &notFound) {
				continue
			}
			failed++
			if firstErr == nil {
				firstErr = fmt.Errorf("DeleteObject(%q): %w", name, deleteErr)
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if firstErr != nil {
			return fmt.Errorf("failed to delete %d temporary object(s); first error: %w", failed, firstErr)
		}
		return nil
	})

	err = group.Wait()
	return
}

// Keep the old 10-minute minimum for short-lived mounts, but spread LISTs
// from simultaneous mounts across the next 20 minutes.
func garbageCollectionDelay(randN func(time.Duration) time.Duration) time.Duration {
	const minDelay, maxDelay = 10 * time.Minute, 30 * time.Minute
	return minDelay + randN(maxDelay-minDelay)
}

// Run one best-effort sweep unless the mount shuts down first.
func garbageCollect(
	ctx context.Context,
	tmpObjectPrefix string,
	bucket gcs.Bucket) {
	timer := time.NewTimer(garbageCollectionDelay(rand.N[time.Duration]))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
		// Shutdown and the timer may both be ready.
		if ctx.Err() != nil {
			return
		}
	}

	logger.Info("Starting a garbage collection run.")
	startTime := time.Now()
	objectsDeleted, err := garbageCollectOnce(ctx, tmpObjectPrefix, bucket)
	if err != nil {
		logger.Infof("Garbage collection failed after deleting %d objects in %v, with error: %v",
			objectsDeleted, time.Since(startTime), err)
		return
	}
	logger.Infof("Garbage collection succeeded after deleting %d objects in %v.",
		objectsDeleted, time.Since(startTime))
}
