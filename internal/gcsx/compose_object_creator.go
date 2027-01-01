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

package gcsx

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"time"

	"context"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
)

// Create an objectCreator that accepts a source object and the contents that
// should be "appended" to it, storing temporary objects using the supplied
// prefix.
// Note that the Create method uses DeleteSourceObjects to automatically delete
// temporary objects when composing.
//
// Create guarantees to return *gcs.PreconditionError when the source object
// has been clobbered. The result of an earlier attempt of its own compose
// request doesn't count as such.
func newComposeObjectCreator(
	prefix string,
	bucket gcs.Bucket) (oc objectCreator) {
	oc = &composeObjectCreator{
		prefix: prefix,
		bucket: bucket,
	}

	return
}

////////////////////////////////////////////////////////////////////////
// Implementation
////////////////////////////////////////////////////////////////////////

type composeObjectCreator struct {
	prefix string
	bucket gcs.Bucket
}

func (oc *composeObjectCreator) chooseName() (name string, err error) {
	// Generate a good 64-bit random number.
	var buf [8]byte
	_, err = io.ReadFull(rand.Reader, buf[:])
	if err != nil {
		err = fmt.Errorf("ReadFull: %w", err)
		return
	}

	x := uint64(buf[0])<<0 |
		uint64(buf[1])<<8 |
		uint64(buf[2])<<16 |
		uint64(buf[3])<<24 |
		uint64(buf[4])<<32 |
		uint64(buf[5])<<40 |
		uint64(buf[6])<<48 |
		uint64(buf[7])<<56

	// Turn it into a name.
	name = fmt.Sprintf("%s%016x", oc.prefix, x)

	return
}

// findCommittedCompose is called after composing tmp onto srcObject failed. It
// returns the current destination object if an earlier attempt of the same
// request created it, and nil if that didn't happen or can't be shown, for
// example because another writer has replaced the object.
func (oc *composeObjectCreator) findCommittedCompose(
	ctx context.Context,
	srcObject *gcs.Object,
	tmp *gcs.Object) *gcs.Object {
	// The temporary object has a random name that only this call knows, and
	// DeleteSourceObjects deletes it atomically with the commit. While it exists,
	// none of our attempts was committed, whatever the destination contains.
	_, _, err := oc.bucket.StatObject(ctx, &gcs.StatObjectRequest{
		Name:              tmp.Name,
		ForceFetchFromGcs: true,
	})
	var notFoundErr *gcs.NotFoundError
	if !errors.As(err, &notFoundErr) {
		return nil
	}

	m, e, err := oc.bucket.StatObject(ctx, &gcs.StatObjectRequest{
		Name:                           srcObject.Name,
		ForceFetchFromGcs:              true,
		ReturnExtendedObjectAttributes: true,
	})
	if err != nil {
		return nil
	}
	dst := storageutil.ConvertMinObjectAndExtendedObjectAttributesToObject(m, e)

	// Make sure that nobody has overwritten or updated the object since: it must be
	// an unmodified new generation with the size, components and checksum of the
	// two sources.
	if dst == nil ||
		dst.Generation == srcObject.Generation ||
		dst.MetaGeneration != 1 ||
		dst.Size != srcObject.Size+tmp.Size ||
		dst.ComponentCount != componentCount(srcObject)+componentCount(tmp) ||
		dst.CRC32C == nil || srcObject.CRC32C == nil || tmp.CRC32C == nil ||
		*dst.CRC32C != storageutil.CombineCRC32C(*srcObject.CRC32C, *tmp.CRC32C, tmp.Size) {
		return nil
	}

	return dst
}

// componentCount returns the number of components that o contributes to an
// object composed from it. GCS reports zero for an object that isn't composite.
func componentCount(o *gcs.Object) int64 {
	return max(o.ComponentCount, 1)
}

// ObjectName param is present here for consistency between fullObjectCreator
// and composeObjectCreator. ObjectName is not used in append flow since
// srcObject.Name gives the objectName.
func (oc *composeObjectCreator) Create(
	ctx context.Context,
	objectName string,
	srcObject *gcs.Object,
	mtime *time.Time,
	chunkRetryDeadlineSecs int64,
	chunkTransferTimeoutSecs int64,
	r io.Reader) (o *gcs.Object, err error) {
	// Choose a name for a temporary object.
	tmpName, err := oc.chooseName()
	if err != nil {
		err = fmt.Errorf("chooseName: %w", err)
		return
	}

	// Create a temporary object containing the additional contents.
	req := gcs.NewCreateObjectRequest(nil, tmpName, nil, chunkRetryDeadlineSecs, chunkTransferTimeoutSecs)
	req.Contents = r
	tmp, err := oc.bucket.CreateObject(ctx, req)
	if err != nil {
		err = fmt.Errorf("CreateObject: %w", err)
		return
	}

	// Attempt to delete the temporary object if composition fails.
	// On success, DeleteSourceObjects deletes it atomically.
	defer func() {
		if err != nil {
			// A FUSE interrupt can cancel the compose. Give cleanup its own
			// short deadline because the caller holds the inode lock.
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			deleteErr := oc.bucket.DeleteObject(
				cleanupCtx,
				&gcs.DeleteObjectRequest{
					Name:       tmp.Name,
					Generation: 0, // Delete the latest generation of temporary object.
				})
			// GCS may have completed the compose and deleted tmp despite a lost response.
			var notFound *gcs.NotFoundError
			if deleteErr != nil && !errors.As(deleteErr, &notFound) {
				// Keep cleanup errors out of the compose error's errno mapping.
				logger.Warnf("Failed to delete temporary object %q: %v", tmp.Name, deleteErr)
			}
		}
	}()

	MetadataMap := make(map[string]string)

	/* Copy Metadata fields from src object to new object generated by compose. */
	maps.Copy(MetadataMap, srcObject.Metadata)

	if mtime != nil {
		MetadataMap[gcs.MtimeMetadataKey] = mtime.UTC().Format(time.RFC3339Nano)
	}

	// Compose the old contents plus the new over the old.
	o, err = oc.bucket.ComposeObjects(
		ctx,
		&gcs.ComposeObjectsRequest{
			DstName:                       srcObject.Name,
			DstGenerationPrecondition:     &srcObject.Generation,
			DstMetaGenerationPrecondition: &srcObject.MetaGeneration,
			Sources: []gcs.ComposeSource{
				{
					Name:       srcObject.Name,
					Generation: srcObject.Generation,
				},

				{
					Name:       tmp.Name,
					Generation: tmp.Generation,
				},
			},
			Metadata:            MetadataMap,
			CacheControl:        srcObject.CacheControl,
			ContentDisposition:  srcObject.ContentDisposition,
			ContentEncoding:     srcObject.ContentEncoding,
			ContentType:         srcObject.ContentType,
			CustomTime:          srcObject.CustomTime,
			StorageClass:        srcObject.StorageClass,
			DeleteSourceObjects: true,
		})
	if err != nil {
		var notFoundErr *gcs.NotFoundError
		var preconditionErr *gcs.PreconditionError
		if errors.As(err, &notFoundErr) || errors.As(err, &preconditionErr) {
			// The storage client retries transient errors. If GCS committed an attempt
			// but returned such an error for it, the next attempt fails because of the
			// object generation that our own first attempt wrote.
			if committed := oc.findCommittedCompose(ctx, srcObject, tmp); committed != nil {
				logger.Infof("ComposeObjects for %q was committed by an earlier attempt (generation %d), ignoring the error of the last one: %v",
					srcObject.Name, committed.Generation, err)
				o, err = committed, nil
				return
			}
		}

		// A not found error means that either the source object was clobbered or the
		// temporary object was. The latter is unlikely, so we signal a precondition
		// error.
		if errors.As(err, &notFoundErr) {
			err = &gcs.PreconditionError{
				Err: err,
			}
		}

		err = fmt.Errorf("ComposeObjects: %w", err)
		return
	}

	return
}
