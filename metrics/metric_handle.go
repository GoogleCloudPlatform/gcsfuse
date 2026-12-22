// Copyright 2025 Google LLC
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

// **** DO NOT EDIT - FILE IS AUTO-GENERATED ****
package metrics

import (
	"context"
	"time"
)

// EntryStatus is a custom type for the entry_status attribute.
type EntryStatus string

const (
	EntryStatusAttr         EntryStatus = ""
	EntryStatusNegativeAttr EntryStatus = "negative"
	EntryStatusPositiveAttr EntryStatus = "positive"
)

// EvictReason is a custom type for the evict_reason attribute.
type EvictReason string

const (
	EvictReasonCapacityAttr     EvictReason = "capacity"
	EvictReasonInvalidationAttr EvictReason = "invalidation"
)

// FsErrorCategory is a custom type for the fs_error_category attribute.
type FsErrorCategory string

const (
	FsErrorCategoryDEVICEERRORAttr              FsErrorCategory = "DEVICE_ERROR"
	FsErrorCategoryDIRNOTEMPTYAttr              FsErrorCategory = "DIR_NOT_EMPTY"
	FsErrorCategoryFILEDIRERRORAttr             FsErrorCategory = "FILE_DIR_ERROR"
	FsErrorCategoryFILEEXISTSAttr               FsErrorCategory = "FILE_EXISTS"
	FsErrorCategoryINTERRUPTERRORAttr           FsErrorCategory = "INTERRUPT_ERROR"
	FsErrorCategoryINVALIDARGUMENTAttr          FsErrorCategory = "INVALID_ARGUMENT"
	FsErrorCategoryINVALIDOPERATIONAttr         FsErrorCategory = "INVALID_OPERATION"
	FsErrorCategoryIOERRORAttr                  FsErrorCategory = "IO_ERROR"
	FsErrorCategoryMISCERRORAttr                FsErrorCategory = "MISC_ERROR"
	FsErrorCategoryNETWORKERRORAttr             FsErrorCategory = "NETWORK_ERROR"
	FsErrorCategoryNOTADIRAttr                  FsErrorCategory = "NOT_A_DIR"
	FsErrorCategoryNOTIMPLEMENTEDAttr           FsErrorCategory = "NOT_IMPLEMENTED"
	FsErrorCategoryNOFILEORDIRAttr              FsErrorCategory = "NO_FILE_OR_DIR"
	FsErrorCategoryPERMERRORAttr                FsErrorCategory = "PERM_ERROR"
	FsErrorCategoryPROCESSRESOURCEMGMTERRORAttr FsErrorCategory = "PROCESS_RESOURCE_MGMT_ERROR"
	FsErrorCategoryTOOMANYOPENFILESAttr         FsErrorCategory = "TOO_MANY_OPEN_FILES"
)

// FsOp is a custom type for the fs_op attribute.
type FsOp string

const (
	FsOpBatchForgetAttr        FsOp = "BatchForget"
	FsOpCreateFileAttr         FsOp = "CreateFile"
	FsOpCreateLinkAttr         FsOp = "CreateLink"
	FsOpCreateSymlinkAttr      FsOp = "CreateSymlink"
	FsOpFlushFileAttr          FsOp = "FlushFile"
	FsOpForgetInodeAttr        FsOp = "ForgetInode"
	FsOpGetInodeAttributesAttr FsOp = "GetInodeAttributes"
	FsOpLookUpInodeAttr        FsOp = "LookUpInode"
	FsOpMkDirAttr              FsOp = "MkDir"
	FsOpMkNodeAttr             FsOp = "MkNode"
	FsOpOpenDirAttr            FsOp = "OpenDir"
	FsOpOpenFileAttr           FsOp = "OpenFile"
	FsOpOthersAttr             FsOp = "Others"
	FsOpReadDirAttr            FsOp = "ReadDir"
	FsOpReadDirPlusAttr        FsOp = "ReadDirPlus"
	FsOpReadFileAttr           FsOp = "ReadFile"
	FsOpReadSymlinkAttr        FsOp = "ReadSymlink"
	FsOpReleaseDirHandleAttr   FsOp = "ReleaseDirHandle"
	FsOpReleaseFileHandleAttr  FsOp = "ReleaseFileHandle"
	FsOpRenameAttr             FsOp = "Rename"
	FsOpRmDirAttr              FsOp = "RmDir"
	FsOpSetInodeAttributesAttr FsOp = "SetInodeAttributes"
	FsOpSyncFileAttr           FsOp = "SyncFile"
	FsOpUnlinkAttr             FsOp = "Unlink"
	FsOpWriteFileAttr          FsOp = "WriteFile"
)

// GcsMethod is a custom type for the gcs_method attribute.
type GcsMethod string

const (
	GcsMethodAbortUploadAttr                  GcsMethod = "AbortUpload"
	GcsMethodComposeObjectsAttr               GcsMethod = "ComposeObjects"
	GcsMethodCopyObjectAttr                   GcsMethod = "CopyObject"
	GcsMethodCreateAppendableObjectWriterAttr GcsMethod = "CreateAppendableObjectWriter"
	GcsMethodCreateFolderAttr                 GcsMethod = "CreateFolder"
	GcsMethodCreateObjectAttr                 GcsMethod = "CreateObject"
	GcsMethodCreateObjectChunkWriterAttr      GcsMethod = "CreateObjectChunkWriter"
	GcsMethodDeleteFolderAttr                 GcsMethod = "DeleteFolder"
	GcsMethodDeleteObjectAttr                 GcsMethod = "DeleteObject"
	GcsMethodFinalizeUploadAttr               GcsMethod = "FinalizeUpload"
	GcsMethodFlushPendingWritesAttr           GcsMethod = "FlushPendingWrites"
	GcsMethodGetFolderAttr                    GcsMethod = "GetFolder"
	GcsMethodListObjectsAttr                  GcsMethod = "ListObjects"
	GcsMethodMoveObjectAttr                   GcsMethod = "MoveObject"
	GcsMethodMultiRangeDownloaderAddAttr      GcsMethod = "MultiRangeDownloader::Add"
	GcsMethodNewMultiRangeDownloaderAttr      GcsMethod = "NewMultiRangeDownloader"
	GcsMethodNewReaderAttr                    GcsMethod = "NewReader"
	GcsMethodRenameFolderAttr                 GcsMethod = "RenameFolder"
	GcsMethodStatObjectAttr                   GcsMethod = "StatObject"
	GcsMethodUpdateObjectAttr                 GcsMethod = "UpdateObject"
)

// IoMethod is a custom type for the io_method attribute.
type IoMethod string

const (
	IoMethodClosedAttr IoMethod = "closed"
	IoMethodOpenedAttr IoMethod = "opened"
)

// LookupDetail is a custom type for the lookup_detail attribute.
type LookupDetail string

const (
	LookupDetailFoundAttr      LookupDetail = "found"
	LookupDetailNotFoundAttr   LookupDetail = "not_found"
	LookupDetailTtlExpiredAttr LookupDetail = "ttl_expired"
)

// OpenMode is a custom type for the open_mode attribute.
type OpenMode string

const (
	OpenModeOtherAttr           OpenMode = "other"
	OpenModeReadWriteAttr       OpenMode = "read_write"
	OpenModeReadWriteAppendAttr OpenMode = "read_write_append"
	OpenModeWriteOnlyAttr       OpenMode = "write_only"
	OpenModeWriteOnlyAppendAttr OpenMode = "write_only_append"
)

// ReadType is a custom type for the read_type attribute.
type ReadType string

const (
	ReadTypeBufferedAttr   ReadType = "Buffered"
	ReadTypeParallelAttr   ReadType = "Parallel"
	ReadTypeRandomAttr     ReadType = "Random"
	ReadTypeSequentialAttr ReadType = "Sequential"
	ReadTypeUnknownAttr    ReadType = "Unknown"
)

// Reason is a custom type for the reason attribute.
type Reason string

const (
	ReasonInsufficientMemoryAttr Reason = "insufficient_memory"
	ReasonRandomReadDetectedAttr Reason = "random_read_detected"
)

// RequestType is a custom type for the request_type attribute.
type RequestType string

const (
	RequestTypeAttr1Attr RequestType = "attr1"
	RequestTypeAttr2Attr RequestType = "attr2"
)

// RetryErrorCategory is a custom type for the retry_error_category attribute.
type RetryErrorCategory string

const (
	RetryErrorCategoryOTHERERRORSAttr        RetryErrorCategory = "OTHER_ERRORS"
	RetryErrorCategorySTALLEDREADREQUESTAttr RetryErrorCategory = "STALLED_READ_REQUEST"
)

// WriteFallbackReason is a custom type for the write_fallback_reason attribute.
type WriteFallbackReason string

const (
	WriteFallbackReasonConcurrencyLimitBreachedAttr WriteFallbackReason = "concurrency_limit_breached"
	WriteFallbackReasonExistingFileAttr             WriteFallbackReason = "existing_file"
	WriteFallbackReasonOtherAttr                    WriteFallbackReason = "other"
	WriteFallbackReasonOutOfOrderAttr               WriteFallbackReason = "out_of_order"
)

// MetricHandle provides an interface for recording metrics.
// The methods of this interface are auto-generated from metrics.yaml.
// Each method corresponds to a metric defined in metrics.yaml.
type MetricHandle interface {
	// BufferedReadFallbackTriggerCount - The cumulative number of times the BufferedReader falls back to a different reader, along with the reason: random_read_detected or insufficient_memory.
	BufferedReadFallbackTriggerCount(inc int64, reason Reason)

	// BufferedReadReadLatency - The cumulative distribution of latencies for ReadAt calls served by the buffered reader.
	BufferedReadReadLatency(ctx context.Context, latency time.Duration)

	// FileCacheEvictBytesCount - The cumulative number of bytes removed from the file cache, by evict_reason: capacity (evicted by the LRU to make room for new entries) or invalidation (removed because the object changed or was deleted, or its cache entry was invalidated). Overwriting an existing entry is not counted.
	FileCacheEvictBytesCount(inc int64, evictReason EvictReason)

	// FileCacheIngestBytesCount - The cumulative number of bytes admitted into the file cache, as accounted against file-cache max-size-mb. In full-file mode, a file is admitted at its full size on open before download completes (matching how space is reserved against max-size-mb); in sparse mode, bytes are counted incrementally as chunks are downloaded.
	FileCacheIngestBytesCount(inc int64)

	// FileCacheReadBytesCount - The cumulative number of bytes read from file cache along with read type - Sequential/Random
	FileCacheReadBytesCount(inc int64, readType ReadType)

	// FileCacheReadCount - Specifies the number of read requests made via file cache along with type - Sequential/Random and cache hit - true/false
	FileCacheReadCount(inc int64, cacheHit bool, readType ReadType)

	// FileCacheReadLatencies - The cumulative distribution of the file cache read latencies along with cache hit - true/false.
	FileCacheReadLatencies(ctx context.Context, latency time.Duration, cacheHit bool)

	// FileCacheSize - The current number of bytes in the file cache, as accounted against file-cache max-size-mb. It includes the space reserved for files whose download is still in progress.
	FileCacheSize(inc int64)

	// FsOpsClientLatencies - The cumulative distribution of the time file system operations spent in GCSFuse itself: the operation latency (as in fs/ops_latency) minus the wall-clock time the operation was blocked on GCS requests. Overlapping GCS requests made by the same operation are counted once. Operations served without GCS have a client latency equal to their full latency.
	FsOpsClientLatencies(ctx context.Context, latency time.Duration, fsOp FsOp)

	// FsOpsCount - The cumulative number of ops processed by the file system.
	FsOpsCount(inc int64, fsOp FsOp)

	// FsOpsErrorCount - The cumulative number of errors generated by file system operations.
	FsOpsErrorCount(inc int64, fsErrorCategory FsErrorCategory, fsOp FsOp)

	// FsOpsLatency - The cumulative distribution of file system operation latencies
	FsOpsLatency(ctx context.Context, latency time.Duration, fsOp FsOp)

	// FsReadBytesCount - The cumulative number of bytes GCSFuse returned for file read requests, regardless of where the data came from (e.g., GCS or the file cache). Its rate gives the read throughput served by GCSFuse. Reads served from the kernel page cache never reach GCSFuse and are not counted.
	FsReadBytesCount(inc int64)

	// FsStreamingWriteFallbackCount - The cumulative number of streaming write fallbacks with reason attached
	FsStreamingWriteFallbackCount(inc int64, openMode OpenMode, writeFallbackReason WriteFallbackReason)

	// FsWriteBytesCount - The cumulative number of bytes GCSFuse accepted from file write requests, regardless of the write path used (streaming upload or the local staging file). Because streaming writes are buffered before upload and staged writes are uploaded on flush or close, this counter tracks application write volume rather than real-time GCS upload throughput (see gcs/upload_bytes_count). Bytes are counted when a write request succeeds, even if a later upload fails; failed write requests are not counted. The kernel writeback cache (used for non-streaming writes) may coalesce write() calls into fewer, larger requests without changing the byte total.
	FsWriteBytesCount(inc int64)

	// GcsDownloadBytesCount - The cumulative number of bytes downloaded from GCS along with type - Sequential/Random
	GcsDownloadBytesCount(inc int64, readType ReadType)

	// GcsReadBytesCount - The cumulative number of bytes read from GCS objects.
	GcsReadBytesCount(inc int64)

	// GcsReadCount - Specifies the number of gcs reads made along with type - Sequential/Random
	GcsReadCount(inc int64, readType ReadType)

	// GcsReaderCount - The cumulative number of GCS object readers opened or closed.
	GcsReaderCount(inc int64, ioMethod IoMethod)

	// GcsRequestCount - The cumulative number of GCS requests processed along with the GCS method.
	GcsRequestCount(inc int64, gcsMethod GcsMethod)

	// GcsRequestLatencies - The cumulative distribution of the GCS request latencies.
	GcsRequestLatencies(ctx context.Context, latency time.Duration, gcsMethod GcsMethod)

	// GcsRetryCount - The cumulative number of retry requests made to GCS.
	GcsRetryCount(inc int64, retryErrorCategory RetryErrorCategory)

	// GcsUploadBytesCount - The cumulative number of bytes GCSFuse handed to the GCS Go SDK for object uploads (staged, streaming and zonal appendable writes). Bytes handed over before a failed upload are counted, as in gcs/download_bytes_count. Its rate gives the upload throughput to GCS. Changing part of an existing object re-uploads the whole object, so this can be higher than fs/write_bytes_count.
	GcsUploadBytesCount(inc int64)

	// MetadataCacheEvictBytesCount - The cumulative number of bytes removed from the metadata (stat) cache, by entry_status and evict_reason: capacity (evicted by the LRU to make room for new entries) or invalidation (expired, or erased because the object changed or was deleted). Overwriting an existing entry is not counted. Sizes are the same estimates that metadata_cache/size uses.
	MetadataCacheEvictBytesCount(inc int64, entryStatus EntryStatus, evictReason EvictReason)

	// MetadataCacheIngestBytesCount - The cumulative number of bytes of entries inserted into the metadata (stat) cache, including entries that overwrite an existing one, by entry_status. Sizes are the same estimates that metadata_cache/size uses.
	MetadataCacheIngestBytesCount(inc int64, entryStatus EntryStatus)

	// MetadataCacheReadCount - Total number of read requests to the metadata cache. Use attributes to analyze hit/miss ratios, entry types, and specific lookup outcomes (e.g., expiration vs. total absence).
	MetadataCacheReadCount(inc int64, cacheHit bool, entryStatus EntryStatus, lookupDetail LookupDetail)

	// MetadataCacheSize - The total memory size (in bytes) of the entries in the metadata cache
	MetadataCacheSize(inc int64, entryStatus EntryStatus)

	// ReadBlockSizes - The cumulative distribution of read block sizes across different bucket boundaries
	ReadBlockSizes(ctx context.Context, value int64)

	// TestUpdownCounter - Test metric for updown counters.
	TestUpdownCounter(inc int64)

	// TestUpdownCounterWithAttrs - Test metric for updown counters with attributes.
	TestUpdownCounterWithAttrs(inc int64, requestType RequestType)
}
