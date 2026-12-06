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

// Note: All the write operations take inode lock in fs.go, hence we don't need
// any locks here as we will get calls to these methods serially.

package streamingwrites

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/block"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
)

// UploadHandler is responsible for synchronized uploads of the filled blocks
// to GCS and then putting them back for reuse once the block has been uploaded.
type UploadHandler struct {
	// Channel for receiving blocks to be uploaded to GCS.
	uploadCh chan block.Block

	// Wait group for waiting for the uploader goroutine to finish.
	wg sync.WaitGroup

	// Used to release the free (uploaded) block back to the pool.
	blockPool *block.GenBlockPool[block.Block]

	// writer to resumable upload the blocks to GCS.
	writer gcs.Writer

	// uploadError stores atomic pointer to the error seen by uploader.
	uploadError atomic.Pointer[error]
	// CancelFunc persisted to cancel the uploads in case of unlink operation.
	cancelFunc    context.CancelFunc
	startUploader sync.Once

	// Parameters required for creating a new GCS chunk writer.
	bucket               gcs.Bucket
	objectName           string
	obj                  *gcs.Object
	chunkRetryDeadline   int64
	chunkTransferTimeout int64
	blockSize            int64

	traceHandle tracing.TraceHandle
}

type CreateUploadHandlerRequest struct {
	Object                   *gcs.Object
	ObjectName               string
	Bucket                   gcs.Bucket
	BlockPool                *block.GenBlockPool[block.Block]
	MaxBlocksPerFile         int64
	BlockSize                int64
	ChunkRetryDeadlineSecs   int64
	ChunkTransferTimeoutSecs int64
	TraceHandle              tracing.TraceHandle
}

// newUploadHandler creates the UploadHandler struct.
func newUploadHandler(req *CreateUploadHandlerRequest) *UploadHandler {
	uh := &UploadHandler{
		uploadCh:             make(chan block.Block, req.MaxBlocksPerFile),
		wg:                   sync.WaitGroup{},
		blockPool:            req.BlockPool,
		bucket:               req.Bucket,
		objectName:           req.ObjectName,
		obj:                  req.Object,
		blockSize:            req.BlockSize,
		chunkRetryDeadline:   req.ChunkRetryDeadlineSecs,
		chunkTransferTimeout: req.ChunkTransferTimeoutSecs,
		traceHandle:          req.TraceHandle,
	}
	return uh
}

// Upload adds a block to the upload queue.
func (uh *UploadHandler) Upload(ctx context.Context, block block.Block) error {
	uh.wg.Add(1)

	err := uh.ensureWriter(ctx)
	if err != nil {
		uh.wg.Done()
		return fmt.Errorf("uh.ensureWriter() failed: %w", err)
	}
	// Start the uploader goroutine but only once.
	uh.startUploader.Do(func() {
		go uh.uploader(ctx)
	})
	uh.uploadCh <- block
	return nil
}

// createObjectWriter creates a GCS object writer.
func (uh *UploadHandler) createObjectWriter(ctx context.Context) (err error) {
	if err = ctx.Err(); err != nil {
		return
	}
	req := gcs.NewCreateObjectRequest(uh.obj, uh.objectName, nil, uh.chunkRetryDeadline, uh.chunkTransferTimeout)
	// We need a new context here, since the first writeFile() call will be complete
	// (and context will be cancelled) by the time complete upload is done.
	writerCtx, cancel := context.WithCancel(uh.traceHandle.PropagateTraceContext(context.Background(), ctx))
	// Propagate cancellation of ctx while creating the writer (e.g. if
	// CreateAppendableObjectWriter blocks on network), then detach once created.
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	if uh.bucket.BucketType().WriteStrategy() == gcs.WriteStrategyAppendable && (uh.obj != nil && uh.obj.Finalized.IsZero()) {
		chunkWriterReq := gcs.CreateObjectChunkWriterRequest{
			CreateObjectRequest: *req,
			ChunkSize:           int(uh.blockSize),
			Offset:              int64(uh.obj.Size),
		}
		uh.writer, err = uh.bucket.CreateAppendableObjectWriter(writerCtx, &chunkWriterReq)
	} else {
		uh.writer, err = uh.bucket.CreateObjectChunkWriter(writerCtx, req, int(uh.blockSize), nil)
	}
	if err != nil {
		cancel()
		return
	}
	uh.cancelFunc = cancel
	return
}

func (uh *UploadHandler) UploadError() (err error) {
	if uploadError := uh.uploadError.Load(); uploadError != nil {
		err = *uploadError
	}
	return
}

// uploader is the single-threaded goroutine that uploads blocks.
func (uh *UploadHandler) uploader(ctx context.Context) {
	_, finishSpan := uh.traceHandle.TraceUpload(context.Background(), tracing.StreamingUploader, "", nil, nil)
	defer finishSpan()
	for currBlock := range uh.uploadCh {
		uh.uploadBlock(ctx, currBlock)

		// Put back the uploaded block to the pool for re-use,
		// irrespective of whether the upload was successful or not.
		uh.blockPool.Release(currBlock)
		uh.wg.Done()
	}
}

// uploadBlock uploads the block content to GCS writer.
// It is called by the uploader goroutine.
// If the block is nil, it logs a warning and returns.
// If there is already an error in uploadError, it returns without doing anything.
// If there is an error during upload, it returns after storing the error in uploadError.
func (uh *UploadHandler) uploadBlock(ctx context.Context, b block.Block) {
	var written int64
	var err error
	_, finishSpan := uh.traceHandle.TraceUpload(ctx, tracing.StreamingUploadBlock, uh.objectName, &written, &err)
	defer finishSpan()

	if b == nil {
		logger.Warnf("uploadBlock: received nil block for object %s", uh.objectName)
		return
	}

	if uh.UploadError() != nil {
		return
	}

	// Reset the readSeek to 0 before uploading.
	if off, err := b.Seek(0, io.SeekStart); err != nil || off != 0 {
		err := fmt.Errorf("buffered write upload failed for object %s: error in block.Seek: %v with offset: %d", uh.objectName, err, off)
		uh.uploadError.Store(&err)
		logger.Errorf("uploadBlock: %v", err)
		return
	}

	written, err = io.Copy(uh.writer, b)
	if errors.Is(err, context.Canceled) {
		// Context canceled error indicates that the file was deleted from the
		// same mount. In this case, we suppress the error to match local
		// filesystem behavior.
		err = nil
	}
	if err != nil {
		err = gcs.GetGCSError(err)
		uh.uploadError.Store(&err)
		logger.Errorf("uploadBlock: failed for object %s: error in io.Copy: %v", uh.objectName, err)
	}
}

// cancelOnContextDone registers a callback to cancel the writer's context if
// ctx is canceled. The caller must defer the returned stop function.
func (uh *UploadHandler) cancelOnContextDone(ctx context.Context) func() bool {
	if uh.cancelFunc == nil {
		return func() bool { return true }
	}
	return context.AfterFunc(ctx, uh.cancelFunc)
}

// Finalize finalizes the upload.
func (uh *UploadHandler) Finalize(ctx context.Context) (obj *gcs.MinObject, err error) {
	bytes := int64(0)
	_, finishSpan := uh.traceHandle.TraceUpload(ctx, tracing.StreamingUploadFinalize, uh.objectName, &bytes, &err)
	defer finishSpan()

	stop := uh.cancelOnContextDone(ctx)
	defer stop()

	uh.wg.Wait()
	close(uh.uploadCh)

	if err = ctx.Err(); err != nil {
		uh.uploadError.Store(&err)
		return nil, err
	}

	// Writer may not have been created for empty file creation flow or for very
	// small writes of size less than 1 block.
	needCancelWatch := uh.cancelFunc == nil
	err = uh.ensureWriter(ctx)
	if err != nil {
		return nil, fmt.Errorf("uh.ensureWriter() failed: %w", err)
	}
	if needCancelWatch {
		stopWriter := uh.cancelOnContextDone(ctx)
		defer stopWriter()
	}

	obj, err = uh.bucket.FinalizeUpload(ctx, uh.writer)
	if err != nil {
		// FinalizeUpload already returns GCSerror so no need to convert again.
		uh.uploadError.Store(&err)
		logger.Errorf("FinalizeUpload failed for object %s: %v", uh.objectName, err)
		return nil, err
	}
	if obj != nil {
		bytes = int64(obj.Size)
	}
	return obj, nil
}

func (uh *UploadHandler) ensureWriter(ctx context.Context) error {
	if uh.writer == nil {
		if err := uh.createObjectWriter(ctx); err != nil {
			return fmt.Errorf("createObjectWriter failed for object %s: %w", uh.objectName, err)
		}
	}
	return nil
}

// FlushPendingWrites uploads any data in the write buffer.
func (uh *UploadHandler) FlushPendingWrites(ctx context.Context) (o *gcs.MinObject, err error) {
	bytes := int64(0)
	_, finishSpan := uh.traceHandle.TraceUpload(ctx, tracing.StreamingUploadFlush, uh.objectName, &bytes, &err)
	defer finishSpan()

	stop := uh.cancelOnContextDone(ctx)
	defer stop()

	uh.wg.Wait()

	if err = ctx.Err(); err != nil {
		uh.uploadError.Store(&err)
		return nil, err
	}

	// Writer may not have been created for empty file creation flow or for very
	// small writes of size less than 1 block.
	needCancelWatch := uh.cancelFunc == nil
	err = uh.ensureWriter(ctx)
	if err != nil {
		return nil, fmt.Errorf("uh.ensureWriter() failed: %w", err)
	}
	if needCancelWatch {
		stopWriter := uh.cancelOnContextDone(ctx)
		defer stopWriter()
	}

	o, err = uh.bucket.FlushPendingWrites(ctx, uh.writer)
	if err != nil {
		// FlushUpload already returns GCS error so no need to convert again.
		uh.uploadError.Store(&err)
		logger.Errorf("FlushUpload failed for object %s: %v", uh.objectName, err)
		return nil, err
	}
	if o != nil {
		bytes = int64(o.Size)
	}
	return o, nil
}

func (uh *UploadHandler) CancelUpload() {
	if uh.cancelFunc != nil {
		// cancel the context to cancel the ongoing GCS upload.
		uh.cancelFunc()
	}
	// Wait for all in progress buffers to be added to the free channel.
	uh.wg.Wait()
}

func (uh *UploadHandler) AwaitBlocksUpload(ctx context.Context) error {
	stop := uh.cancelOnContextDone(ctx)
	defer stop()
	uh.wg.Wait()
	if err := ctx.Err(); err != nil {
		uh.uploadError.Store(&err)
		return err
	}
	return nil
}

func (uh *UploadHandler) Destroy() {
	// Cancel the context to abort any ongoing GCS upload.
	if uh.cancelFunc != nil {
		uh.cancelFunc()
	}

	// Drain all pending blocks from uploadCh and return them to the block pool,
	// then close uploadCh and wait for the uploader goroutine to finish.
	for {
		select {
		case currBlock, ok := <-uh.uploadCh:
			// If ok is false, the channel was already closed (e.g. by Finalize).
			if !ok {
				return
			}
			uh.blockPool.Release(currBlock)
			// Mark as wg.Done for each drained block to ensure wg.Wait() can unblock.
			uh.wg.Done()
		default:
			// Executed when there are no more blocks pending in uploadCh and it is not closed.
			close(uh.uploadCh)
			// Wait for the uploader goroutine to finish processing its current in-flight block.
			uh.wg.Wait()
			return
		}
	}
}
