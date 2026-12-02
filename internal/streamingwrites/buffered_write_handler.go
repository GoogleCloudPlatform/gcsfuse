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

package streamingwrites

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/block"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
)

// bufferedWriteHandlerImpl is responsible for filling up the buffers with the data
// as it receives and handing over to uploadHandler which uploads to GCS.
type bufferedWriteHandlerImpl struct {
	current       block.Block
	blockPool     *block.GenBlockPool[block.Block]
	uploadHandler *UploadHandler
	// Total size of data buffered so far. Some part of buffered data might have
	// been uploaded to GCS as well. Depending on the state we are in, it might or
	// might not include truncatedSize.
	totalSize int64
	// Stores the mtime value updated by kernel as part of setInodeAttributes call.
	mtime time.Time
	// Stores the size to truncate. No action is made when truncate is called.
	// Will be used as mentioned below:
	// 1. During flush if totalSize != truncatedSize, additional dummy data is
	// added before flush and uploaded.
	// 2. If write is started after the truncate offset, dummy data is created
	// as per the truncatedSize and then new data is appended to it.
	truncatedSize int64
	// unlinked is set by Unlink. Once set, writes and truncates only update the
	// size, and Sync and Flush do nothing, so that the deleted object isn't
	// created. They return no error, even after an upload failure, so that
	// applications holding the file open can finish cleanly.
	unlinked bool
}

var _ WriteHandler = (*bufferedWriteHandlerImpl)(nil)

// newBufferedWriteHandler creates the bufferedWriteHandlerImpl struct.
func newBufferedWriteHandler(req *CreateWriteHandlerRequest) (bwh WriteHandler, err error) {
	bp, err := block.NewBlockPool(req.BlockSize, req.MaxBlocksPerFile, 1, req.GlobalMaxBlocksSem)
	if err != nil {
		return
	}
	var size int64
	if req.Object != nil {
		size = int64(req.Object.Size)
	}

	bwh = &bufferedWriteHandlerImpl{
		current:   nil,
		blockPool: bp,
		uploadHandler: newUploadHandler(&CreateUploadHandlerRequest{
			Object:                   req.Object,
			ObjectName:               req.ObjectName,
			Bucket:                   req.Bucket,
			BlockPool:                bp,
			MaxBlocksPerFile:         req.MaxBlocksPerFile,
			BlockSize:                req.BlockSize,
			ChunkRetryDeadlineSecs:   req.ChunkRetryDeadlineSecs,
			ChunkTransferTimeoutSecs: req.ChunkTransferTimeoutSecs,
			TraceHandle:              req.TraceHandle,
		}),
		totalSize:     size,
		mtime:         time.Now(),
		truncatedSize: -1,
	}
	return
}

func (wh *bufferedWriteHandlerImpl) Write(ctx context.Context, data []byte, offset int64) (err error) {
	// After Unlink, writes only update the size reported by WriteFileInfo.
	if wh.unlinked {
		if len(data) > 0 {
			wh.totalSize = max(wh.totalSize, offset+int64(len(data)))
		}
		return nil
	}
	// Fail early if the uploadHandler has already failed.
	err = wh.uploadHandler.UploadError()
	if err != nil {
		return
	}
	if !isSequentialWrite(offset, wh.totalSize, wh.truncatedSize) {
		logger.Errorf("BufferedWriteHandler.OutOfOrderError for object: %s, expectedOffset: %d, actualOffset: %d",
			wh.uploadHandler.objectName, wh.totalSize, offset)
		return ErrOutOfOrderWrite
	}

	if offset == wh.truncatedSize {
		// Check and update if any data filling has to be done.
		err = wh.writeDataForTruncatedSize(ctx)
		if err != nil {
			return
		}
	}

	return wh.appendBuffer(ctx, data)
}

func (wh *bufferedWriteHandlerImpl) appendBuffer(ctx context.Context, data []byte) (err error) {
	dataWritten := 0
	for dataWritten < len(data) {
		if wh.current == nil {
			wh.current, err = wh.blockPool.Get()
			if err != nil {
				return fmt.Errorf("failed to get new block: %w", err)
			}
		}

		remainingBlockSize := float64(wh.blockPool.BlockSize()) - float64(wh.current.Size())
		pendingDataForWrite := float64(len(data)) - float64(dataWritten)
		bytesToCopy := int(math.Min(remainingBlockSize, pendingDataForWrite))
		_, err := wh.current.Write(data[dataWritten : dataWritten+bytesToCopy])
		if err != nil {
			return err
		}

		dataWritten += bytesToCopy

		if wh.current.Size() == wh.blockPool.BlockSize() {
			err := wh.uploadHandler.Upload(ctx, wh.current)
			if err != nil {
				return err
			}
			wh.current = nil
		}
	}

	wh.totalSize += int64(dataWritten)

	// If the file size has surpassed the truncation point, the truncation requirement
	// is fulfilled and we can safely discard the stale offset.
	if wh.truncatedSize != -1 && wh.totalSize >= wh.truncatedSize {
		wh.truncatedSize = -1
	}

	return
}

func (wh *bufferedWriteHandlerImpl) Sync(ctx context.Context) (o *gcs.MinObject, err error) {
	if wh.unlinked {
		return nil, nil
	}
	// Upload current block (for both regional and zonal buckets).
	if wh.current != nil && wh.current.Size() != 0 {
		err = wh.uploadHandler.Upload(ctx, wh.current)
		if err != nil {
			return nil, err
		}
		wh.current = nil
	}
	// Upload all the pending buffers.
	wh.uploadHandler.AwaitBlocksUpload()
	// The FlushPendingWrites method synchronizes all bytes currently residing in
	// the Writer's buffer to Cloud Storage, thereby making them available for
	// other operations like read.
	// This functionality is exclusively supported on appendable streams.
	if wh.uploadHandler.bucket.BucketType().WriteStrategy() == gcs.WriteStrategyAppendable {
		o, err = wh.uploadHandler.FlushPendingWrites(ctx)
		if err != nil {
			return nil, err
		}
		if o.Size != uint64(wh.totalSize) {
			return nil, fmt.Errorf("could not upload entire data, expected size %d, got %d", wh.totalSize, o.Size)
		}
	}
	// Release memory used by buffers.
	err = wh.blockPool.ClearFreeBlockChannel(false)
	if err != nil {
		// Only logging an error in case of resource leak as upload succeeded.
		logger.Errorf("blockPool.ClearFreeBlockChannel() failed during sync: %v", err)
	}
	err = wh.uploadHandler.UploadError()
	if err != nil {
		return nil, err
	}
	return o, nil
}

// Flush finalizes the upload. After Unlink, it does nothing.
func (wh *bufferedWriteHandlerImpl) Flush(ctx context.Context) (*gcs.MinObject, error) {
	if wh.unlinked {
		return nil, nil
	}
	// Fail early if upload already failed.
	err := wh.uploadHandler.UploadError()
	if err != nil {
		return nil, err
	}

	// In case it is a truncated file, upload empty blocks as required.
	err = wh.writeDataForTruncatedSize(ctx)
	if err != nil {
		return nil, err
	}

	if wh.current != nil {
		err := wh.uploadHandler.Upload(ctx, wh.current)
		if err != nil {
			return nil, err
		}
		wh.current = nil
	}

	obj, err := wh.uploadHandler.Finalize(ctx)
	if err != nil {
		return nil, fmt.Errorf("BufferedWriteHandler.Flush(): %w", err)
	}

	if obj != nil && obj.Size != uint64(wh.totalSize) {
		return nil, fmt.Errorf("could not upload entire data, expected size %d, got %d", wh.totalSize, obj.Size)
	}

	err = wh.blockPool.ClearFreeBlockChannel(true)
	if err != nil {
		// Only logging an error in case of resource leak as upload succeeded.
		logger.Errorf("blockPool.ClearFreeBlockChannel() failed: %v", err)
	}

	return obj, nil
}

func (wh *bufferedWriteHandlerImpl) SetMtime(mtime time.Time) {
	wh.mtime = mtime
}

func (wh *bufferedWriteHandlerImpl) Truncate(size int64) error {
	// After Unlink, truncates only update the size and must not fall back to
	// staged writes.
	if wh.unlinked {
		wh.totalSize = size
		wh.truncatedSize = -1
		return nil
	}
	if size < wh.totalSize {
		return ErrOutOfOrderWrite
	}

	wh.truncatedSize = size
	return nil
}

func (wh *bufferedWriteHandlerImpl) WriteFileInfo() WriteFileInfo {
	return WriteFileInfo{
		TotalSize: int64(math.Max(float64(wh.totalSize), float64(wh.truncatedSize))),
		Mtime:     wh.mtime,
	}
}

func (wh *bufferedWriteHandlerImpl) Destroy(_ context.Context) error {
	if wh.current != nil {
		wh.blockPool.Release(wh.current)
		wh.current = nil
	}
	wh.uploadHandler.Destroy()
	return wh.blockPool.ClearFreeBlockChannel(true)
}

func (wh *bufferedWriteHandlerImpl) writeDataForTruncatedSize(ctx context.Context) error {
	// If totalSize is greater than truncatedSize, that means user has
	// written more data than they actually truncated in the beginning.
	if wh.totalSize >= wh.truncatedSize {
		return nil
	}

	// Otherwise append dummy data to match truncatedSize.
	diff := wh.truncatedSize - wh.totalSize
	// Create 1MB of data at a time to avoid OOM
	chunkSize := 1024 * 1024
	for i := 0; i < int(diff); i += chunkSize {
		size := math.Min(float64(chunkSize), float64(int(diff)-i))
		err := wh.appendBuffer(ctx, make([]byte, int(size)))
		if err != nil {
			return err
		}
	}

	return nil
}

func (wh *bufferedWriteHandlerImpl) Unlink(_ context.Context) {
	wh.unlinked = true
	wh.uploadHandler.CancelUpload()
	// Since bwh is not cleared after unlink, we will not release last block yet.
	// Last block will be released when file handle for this file is closed.
	err := wh.blockPool.ClearFreeBlockChannel(false)
	if err != nil {
		// Only logging an error in case of resource leak.
		logger.Errorf("blockPool.ClearFreeBlockChannel() failed: %v", err)
	}
}
