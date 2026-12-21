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
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const logInterval = 5 * time.Minute

var (
	unrecognizedAttr                                                                                       atomic.Value
	bufferedReadFallbackTriggerCountReasonInsufficientMemoryAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("reason", "insufficient_memory")))
	bufferedReadFallbackTriggerCountReasonRandomReadDetectedAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("reason", "random_read_detected")))
	fileCacheReadBytesCountReadTypeParallelAttrSet                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Parallel")))
	fileCacheReadBytesCountReadTypeRandomAttrSet                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Random")))
	fileCacheReadBytesCountReadTypeSequentialAttrSet                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Sequential")))
	fileCacheReadBytesCountReadTypeUnknownAttrSet                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Unknown")))
	fileCacheReadCountCacheHitTrueReadTypeParallelAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Parallel")))
	fileCacheReadCountCacheHitTrueReadTypeRandomAttrSet                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Random")))
	fileCacheReadCountCacheHitTrueReadTypeSequentialAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Sequential")))
	fileCacheReadCountCacheHitTrueReadTypeUnknownAttrSet                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("read_type", "Unknown")))
	fileCacheReadCountCacheHitFalseReadTypeParallelAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Parallel")))
	fileCacheReadCountCacheHitFalseReadTypeRandomAttrSet                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Random")))
	fileCacheReadCountCacheHitFalseReadTypeSequentialAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Sequential")))
	fileCacheReadCountCacheHitFalseReadTypeUnknownAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("read_type", "Unknown")))
	fileCacheReadLatenciesCacheHitTrueAttrSet                                                              = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true)))
	fileCacheReadLatenciesCacheHitFalseAttrSet                                                             = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false)))
	fsOpsCountFsOpBatchForgetAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "BatchForget")))
	fsOpsCountFsOpCreateFileAttrSet                                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateFile")))
	fsOpsCountFsOpCreateLinkAttrSet                                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateLink")))
	fsOpsCountFsOpCreateSymlinkAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateSymlink")))
	fsOpsCountFsOpFlushFileAttrSet                                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "FlushFile")))
	fsOpsCountFsOpForgetInodeAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ForgetInode")))
	fsOpsCountFsOpGetInodeAttributesAttrSet                                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsCountFsOpLookUpInodeAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "LookUpInode")))
	fsOpsCountFsOpMkDirAttrSet                                                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "MkDir")))
	fsOpsCountFsOpMkNodeAttrSet                                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "MkNode")))
	fsOpsCountFsOpOpenDirAttrSet                                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "OpenDir")))
	fsOpsCountFsOpOpenFileAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "OpenFile")))
	fsOpsCountFsOpOthersAttrSet                                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Others")))
	fsOpsCountFsOpReadDirAttrSet                                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadDir")))
	fsOpsCountFsOpReadDirPlusAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadDirPlus")))
	fsOpsCountFsOpReadFileAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadFile")))
	fsOpsCountFsOpReadSymlinkAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadSymlink")))
	fsOpsCountFsOpReleaseDirHandleAttrSet                                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsCountFsOpReleaseFileHandleAttrSet                                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsCountFsOpRenameAttrSet                                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Rename")))
	fsOpsCountFsOpRmDirAttrSet                                                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "RmDir")))
	fsOpsCountFsOpSetInodeAttributesAttrSet                                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsCountFsOpSyncFileAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "SyncFile")))
	fsOpsCountFsOpUnlinkAttrSet                                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Unlink")))
	fsOpsCountFsOpWriteFileAttrSet                                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DEVICE_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "DIR_NOT_EMPTY"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_DIR_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "FILE_EXISTS"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INTERRUPT_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_ARGUMENT"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "INVALID_OPERATION"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "IO_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "MISC_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NETWORK_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_A_DIR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NOT_IMPLEMENTED"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "NO_FILE_OR_DIR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAttrSet                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PERM_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "PROCESS_RESOURCE_MGMT_ERROR"), attribute.String("fs_op", "WriteFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "BatchForget")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateLink")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "CreateSymlink")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "FlushFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ForgetInode")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "LookUpInode")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "MkDir")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "MkNode")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "OpenDir")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "OpenFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Others")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadDir")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadDirPlus")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReadSymlink")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Rename")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "RmDir")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "SyncFile")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "Unlink")))
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_error_category", "TOO_MANY_OPEN_FILES"), attribute.String("fs_op", "WriteFile")))
	fsOpsLatencyFsOpBatchForgetAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "BatchForget")))
	fsOpsLatencyFsOpCreateFileAttrSet                                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateFile")))
	fsOpsLatencyFsOpCreateLinkAttrSet                                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateLink")))
	fsOpsLatencyFsOpCreateSymlinkAttrSet                                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "CreateSymlink")))
	fsOpsLatencyFsOpFlushFileAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "FlushFile")))
	fsOpsLatencyFsOpForgetInodeAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ForgetInode")))
	fsOpsLatencyFsOpGetInodeAttributesAttrSet                                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "GetInodeAttributes")))
	fsOpsLatencyFsOpLookUpInodeAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "LookUpInode")))
	fsOpsLatencyFsOpMkDirAttrSet                                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "MkDir")))
	fsOpsLatencyFsOpMkNodeAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "MkNode")))
	fsOpsLatencyFsOpOpenDirAttrSet                                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "OpenDir")))
	fsOpsLatencyFsOpOpenFileAttrSet                                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "OpenFile")))
	fsOpsLatencyFsOpOthersAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Others")))
	fsOpsLatencyFsOpReadDirAttrSet                                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadDir")))
	fsOpsLatencyFsOpReadDirPlusAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadDirPlus")))
	fsOpsLatencyFsOpReadFileAttrSet                                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadFile")))
	fsOpsLatencyFsOpReadSymlinkAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReadSymlink")))
	fsOpsLatencyFsOpReleaseDirHandleAttrSet                                                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReleaseDirHandle")))
	fsOpsLatencyFsOpReleaseFileHandleAttrSet                                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "ReleaseFileHandle")))
	fsOpsLatencyFsOpRenameAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Rename")))
	fsOpsLatencyFsOpRmDirAttrSet                                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "RmDir")))
	fsOpsLatencyFsOpSetInodeAttributesAttrSet                                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "SetInodeAttributes")))
	fsOpsLatencyFsOpSyncFileAttrSet                                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "SyncFile")))
	fsOpsLatencyFsOpUnlinkAttrSet                                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "Unlink")))
	fsOpsLatencyFsOpWriteFileAttrSet                                                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("fs_op", "WriteFile")))
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAttrSet           = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "concurrency_limit_breached")))
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "existing_file")))
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "other")))
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "other"), attribute.String("write_fallback_reason", "out_of_order")))
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAttrSet       = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "concurrency_limit_breached")))
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAttrSet                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "existing_file")))
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "other")))
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write"), attribute.String("write_fallback_reason", "out_of_order")))
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAttrSet = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "concurrency_limit_breached")))
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAttrSet             = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "existing_file")))
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "other")))
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAttrSet               = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "read_write_append"), attribute.String("write_fallback_reason", "out_of_order")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAttrSet       = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "concurrency_limit_breached")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAttrSet                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "existing_file")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "other")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only"), attribute.String("write_fallback_reason", "out_of_order")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAttrSet = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "concurrency_limit_breached")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAttrSet             = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "existing_file")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "other")))
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAttrSet               = metric.WithAttributeSet(attribute.NewSet(attribute.String("open_mode", "write_only_append"), attribute.String("write_fallback_reason", "out_of_order")))
	gcsDownloadBytesCountReadTypeBufferedAttrSet                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Buffered")))
	gcsDownloadBytesCountReadTypeParallelAttrSet                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Parallel")))
	gcsDownloadBytesCountReadTypeRandomAttrSet                                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Random")))
	gcsDownloadBytesCountReadTypeSequentialAttrSet                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Sequential")))
	gcsReadCountReadTypeParallelAttrSet                                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Parallel")))
	gcsReadCountReadTypeRandomAttrSet                                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Random")))
	gcsReadCountReadTypeSequentialAttrSet                                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Sequential")))
	gcsReadCountReadTypeUnknownAttrSet                                                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("read_type", "Unknown")))
	gcsReaderCountIoMethodClosedAttrSet                                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("io_method", "closed")))
	gcsReaderCountIoMethodOpenedAttrSet                                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("io_method", "opened")))
	gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ABORTED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "ALREADY_EXISTS"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAttrSet                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "AUTHENTICATION_ERROR"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CANCELLED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAttrSet                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CHECKSUM_MISMATCH"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "CONNECTION_ERROR"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DATA_LOSS"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAttrSet                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DEADLINE_EXCEEDED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "DNS_FAILURE"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAttrSet                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "FAILED_PRECONDITION"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INTERNAL"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "INVALID_ARGUMENT"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "NOT_FOUND"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeOKGcsMethodAbortUploadAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeOKGcsMethodCopyObjectAttrSet                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeOKGcsMethodCreateFolderAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeOKGcsMethodCreateObjectAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeOKGcsMethodGetFolderAttrSet                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeOKGcsMethodListObjectsAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeOKGcsMethodMoveObjectAttrSet                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeOKGcsMethodNewReaderAttrSet                                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeOKGcsMethodRenameFolderAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeOKGcsMethodStatObjectAttrSet                                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAttrSet                                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OK"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "OUT_OF_RANGE"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAttrSet                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "PERMISSION_DENIED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAttrSet                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "RESOURCE_EXHAUSTED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TIMEOUT"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAttrSet                                   = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "TLS_FAILURE"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAttrSet                                     = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAUTHENTICATED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAttrSet                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAttrSet                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNAVAILABLE"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAttrSet                                    = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAttrSet                                = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAttrSet                                       = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAttrSet                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAttrSet                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNIMPLEMENTED"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "AbortUpload")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CopyObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateFolder")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "DeleteObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAttrSet                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAttrSet                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "GetFolder")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "ListObjects")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "MoveObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "NewReader")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "RenameFolder")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAttrSet                                              = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "StatObject")))
	gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAttrSet                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("error_type", "UNKNOWN"), attribute.String("gcs_method", "UpdateObject")))
	gcsRequestLatenciesGcsMethodAbortUploadAttrSet                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "AbortUpload")))
	gcsRequestLatenciesGcsMethodComposeObjectsAttrSet                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "ComposeObjects")))
	gcsRequestLatenciesGcsMethodCopyObjectAttrSet                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "CopyObject")))
	gcsRequestLatenciesGcsMethodCreateAppendableObjectWriterAttrSet                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "CreateAppendableObjectWriter")))
	gcsRequestLatenciesGcsMethodCreateFolderAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "CreateFolder")))
	gcsRequestLatenciesGcsMethodCreateObjectAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "CreateObject")))
	gcsRequestLatenciesGcsMethodCreateObjectChunkWriterAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "CreateObjectChunkWriter")))
	gcsRequestLatenciesGcsMethodDeleteFolderAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "DeleteFolder")))
	gcsRequestLatenciesGcsMethodDeleteObjectAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "DeleteObject")))
	gcsRequestLatenciesGcsMethodFinalizeUploadAttrSet                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "FinalizeUpload")))
	gcsRequestLatenciesGcsMethodFlushPendingWritesAttrSet                                                  = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "FlushPendingWrites")))
	gcsRequestLatenciesGcsMethodGetFolderAttrSet                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "GetFolder")))
	gcsRequestLatenciesGcsMethodListObjectsAttrSet                                                         = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "ListObjects")))
	gcsRequestLatenciesGcsMethodMoveObjectAttrSet                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "MoveObject")))
	gcsRequestLatenciesGcsMethodMultiRangeDownloaderAddAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "MultiRangeDownloader::Add")))
	gcsRequestLatenciesGcsMethodNewMultiRangeDownloaderAttrSet                                             = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "NewMultiRangeDownloader")))
	gcsRequestLatenciesGcsMethodNewReaderAttrSet                                                           = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "NewReader")))
	gcsRequestLatenciesGcsMethodRenameFolderAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "RenameFolder")))
	gcsRequestLatenciesGcsMethodStatObjectAttrSet                                                          = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "StatObject")))
	gcsRequestLatenciesGcsMethodUpdateObjectAttrSet                                                        = metric.WithAttributeSet(attribute.NewSet(attribute.String("gcs_method", "UpdateObject")))
	gcsRetryCountRetryErrorCategoryOTHERERRORSAttrSet                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("retry_error_category", "OTHER_ERRORS")))
	gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAttrSet                                               = metric.WithAttributeSet(attribute.NewSet(attribute.String("retry_error_category", "STALLED_READ_REQUEST")))
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAttrSet                                  = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAttrSet                               = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAttrSet                             = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAttrSet                          = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAttrSet                       = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAttrSet                     = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", true), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAttrSet                                 = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAttrSet                              = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAttrSet                            = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "negative"), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAttrSet                         = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "found")))
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAttrSet                      = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "not_found")))
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAttrSet                    = metric.WithAttributeSet(attribute.NewSet(attribute.Bool("cache_hit", false), attribute.String("entry_status", "positive"), attribute.String("lookup_detail", "ttl_expired")))
	metadataCacheSizeEntryStatusNegativeAttrSet                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("entry_status", "negative")))
	metadataCacheSizeEntryStatusPositiveAttrSet                                                            = metric.WithAttributeSet(attribute.NewSet(attribute.String("entry_status", "positive")))
	testUpdownCounterWithAttrsRequestTypeAttr1AttrSet                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("request_type", "attr1")))
	testUpdownCounterWithAttrsRequestTypeAttr2AttrSet                                                      = metric.WithAttributeSet(attribute.NewSet(attribute.String("request_type", "attr2")))
)

type histogramRecord struct {
	ctx        context.Context
	instrument metric.Int64Histogram
	value      int64
	attributes metric.RecordOption
}

type otelMetrics struct {
	ch                                                                                                    chan histogramRecord
	wg                                                                                                    *sync.WaitGroup
	bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic                                        *atomic.Int64
	bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic                                        *atomic.Int64
	fileCacheReadBytesCountReadTypeParallelAtomic                                                         *atomic.Int64
	fileCacheReadBytesCountReadTypeRandomAtomic                                                           *atomic.Int64
	fileCacheReadBytesCountReadTypeSequentialAtomic                                                       *atomic.Int64
	fileCacheReadBytesCountReadTypeUnknownAtomic                                                          *atomic.Int64
	fileCacheReadCountCacheHitTrueReadTypeParallelAtomic                                                  *atomic.Int64
	fileCacheReadCountCacheHitTrueReadTypeRandomAtomic                                                    *atomic.Int64
	fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic                                                *atomic.Int64
	fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic                                                   *atomic.Int64
	fileCacheReadCountCacheHitFalseReadTypeParallelAtomic                                                 *atomic.Int64
	fileCacheReadCountCacheHitFalseReadTypeRandomAtomic                                                   *atomic.Int64
	fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic                                               *atomic.Int64
	fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic                                                  *atomic.Int64
	fsOpsCountFsOpBatchForgetAtomic                                                                       *atomic.Int64
	fsOpsCountFsOpCreateFileAtomic                                                                        *atomic.Int64
	fsOpsCountFsOpCreateLinkAtomic                                                                        *atomic.Int64
	fsOpsCountFsOpCreateSymlinkAtomic                                                                     *atomic.Int64
	fsOpsCountFsOpFlushFileAtomic                                                                         *atomic.Int64
	fsOpsCountFsOpForgetInodeAtomic                                                                       *atomic.Int64
	fsOpsCountFsOpGetInodeAttributesAtomic                                                                *atomic.Int64
	fsOpsCountFsOpLookUpInodeAtomic                                                                       *atomic.Int64
	fsOpsCountFsOpMkDirAtomic                                                                             *atomic.Int64
	fsOpsCountFsOpMkNodeAtomic                                                                            *atomic.Int64
	fsOpsCountFsOpOpenDirAtomic                                                                           *atomic.Int64
	fsOpsCountFsOpOpenFileAtomic                                                                          *atomic.Int64
	fsOpsCountFsOpOthersAtomic                                                                            *atomic.Int64
	fsOpsCountFsOpReadDirAtomic                                                                           *atomic.Int64
	fsOpsCountFsOpReadDirPlusAtomic                                                                       *atomic.Int64
	fsOpsCountFsOpReadFileAtomic                                                                          *atomic.Int64
	fsOpsCountFsOpReadSymlinkAtomic                                                                       *atomic.Int64
	fsOpsCountFsOpReleaseDirHandleAtomic                                                                  *atomic.Int64
	fsOpsCountFsOpReleaseFileHandleAtomic                                                                 *atomic.Int64
	fsOpsCountFsOpRenameAtomic                                                                            *atomic.Int64
	fsOpsCountFsOpRmDirAtomic                                                                             *atomic.Int64
	fsOpsCountFsOpSetInodeAttributesAtomic                                                                *atomic.Int64
	fsOpsCountFsOpSyncFileAtomic                                                                          *atomic.Int64
	fsOpsCountFsOpUnlinkAtomic                                                                            *atomic.Int64
	fsOpsCountFsOpWriteFileAtomic                                                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic                                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic                                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic                                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic                                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic                                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic                                  *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic                                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic                                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic                                          *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic                                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic                                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic                                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic                                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic                               *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic                           *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic                                *atomic.Int64
	fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic                                    *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic                                 *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic                                     *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic                                       *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic                                   *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic                              *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic                             *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic                                         *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic                            *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic                                      *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic                                        *atomic.Int64
	fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic                                     *atomic.Int64
	fsReadBytesCountAtomic                                                                                *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic           *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic                       *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic                              *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic                         *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic       *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic                   *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic                          *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic                     *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic             *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic                    *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic               *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic       *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic                   *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic                          *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic                     *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic             *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic                    *atomic.Int64
	fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic               *atomic.Int64
	gcsDownloadBytesCountReadTypeBufferedAtomic                                                           *atomic.Int64
	gcsDownloadBytesCountReadTypeParallelAtomic                                                           *atomic.Int64
	gcsDownloadBytesCountReadTypeRandomAtomic                                                             *atomic.Int64
	gcsDownloadBytesCountReadTypeSequentialAtomic                                                         *atomic.Int64
	gcsReadBytesCountAtomic                                                                               *atomic.Int64
	gcsReadCountReadTypeParallelAtomic                                                                    *atomic.Int64
	gcsReadCountReadTypeRandomAtomic                                                                      *atomic.Int64
	gcsReadCountReadTypeSequentialAtomic                                                                  *atomic.Int64
	gcsReadCountReadTypeUnknownAtomic                                                                     *atomic.Int64
	gcsReaderCountIoMethodClosedAtomic                                                                    *atomic.Int64
	gcsReaderCountIoMethodOpenedAtomic                                                                    *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic                     *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic                          *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic                     *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic                     *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic                               *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic                               *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic                               *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic                             *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic                             *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic                               *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic                      *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic                               *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic                      *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic                      *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic                                                  *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic                                                   *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic                                                    *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic                                                  *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic                                                   *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic                                                    *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic                                                   *atomic.Int64
	gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic                                                 *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic                        *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic                             *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic                        *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic                        *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic                       *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic                            *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic                       *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic                       *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic                                   *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic                              *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic                                     *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic                         *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic                             *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic                                  *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic                             *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic                             *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic                                           *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic                                    *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic                                *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic                                       *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic                           *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic                                         *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic                                        *atomic.Int64
	gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic                                          *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic                                      *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic                                             *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic                                 *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic                                               *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic                                            *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic                                              *atomic.Int64
	gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic                                            *atomic.Int64
	gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic                                                      *atomic.Int64
	gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic                                               *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic                                  *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic                               *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic                             *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic                          *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic                       *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic                     *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic                          *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic                       *atomic.Int64
	metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic                     *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic                                 *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic                              *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic                            *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic                         *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic                      *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic                    *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic                         *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic                      *atomic.Int64
	metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic                    *atomic.Int64
	metadataCacheSizeEntryStatusNegativeAtomic                                                            *atomic.Int64
	metadataCacheSizeEntryStatusPositiveAtomic                                                            *atomic.Int64
	testUpdownCounterAtomic                                                                               *atomic.Int64
	testUpdownCounterWithAttrsRequestTypeAttr1Atomic                                                      *atomic.Int64
	testUpdownCounterWithAttrsRequestTypeAttr2Atomic                                                      *atomic.Int64
	bufferedReadReadLatency                                                                               metric.Int64Histogram
	fileCacheReadLatencies                                                                                metric.Int64Histogram
	fsOpsLatency                                                                                          metric.Int64Histogram
	gcsRequestLatencies                                                                                   metric.Int64Histogram
	readBlockSizes                                                                                        metric.Int64Histogram
}

func (o *otelMetrics) BufferedReadFallbackTriggerCount(
	inc int64, reason Reason) {
	if inc < 0 {
		logger.Errorf("Counter metric buffered_read/fallback_trigger_count received a negative increment: %d", inc)
		return
	}
	switch reason {
	case ReasonInsufficientMemoryAttr:
		o.bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic.Add(inc)
	case ReasonRandomReadDetectedAttr:
		o.bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(reason))
		return
	}
}

func (o *otelMetrics) BufferedReadReadLatency(
	ctx context.Context, latency time.Duration) {
	record := histogramRecord{ctx: ctx, instrument: o.bufferedReadReadLatency, value: latency.Microseconds()}

	select {
	case o.ch <- record: // Do nothing
	default: // Unblock writes to channel if it's full.
	}
}

func (o *otelMetrics) FileCacheReadBytesCount(
	inc int64, readType ReadType) {
	if inc < 0 {
		logger.Errorf("Counter metric file_cache/read_bytes_count received a negative increment: %d", inc)
		return
	}
	switch readType {
	case ReadTypeParallelAttr:
		o.fileCacheReadBytesCountReadTypeParallelAtomic.Add(inc)
	case ReadTypeRandomAttr:
		o.fileCacheReadBytesCountReadTypeRandomAtomic.Add(inc)
	case ReadTypeSequentialAttr:
		o.fileCacheReadBytesCountReadTypeSequentialAtomic.Add(inc)
	case ReadTypeUnknownAttr:
		o.fileCacheReadBytesCountReadTypeUnknownAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(readType))
		return
	}
}

func (o *otelMetrics) FileCacheReadCount(
	inc int64, cacheHit bool, readType ReadType) {
	if inc < 0 {
		logger.Errorf("Counter metric file_cache/read_count received a negative increment: %d", inc)
		return
	}
	switch cacheHit {
	case true:
		switch readType {
		case ReadTypeParallelAttr:
			o.fileCacheReadCountCacheHitTrueReadTypeParallelAtomic.Add(inc)
		case ReadTypeRandomAttr:
			o.fileCacheReadCountCacheHitTrueReadTypeRandomAtomic.Add(inc)
		case ReadTypeSequentialAttr:
			o.fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic.Add(inc)
		case ReadTypeUnknownAttr:
			o.fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(readType))
			return
		}
	case false:
		switch readType {
		case ReadTypeParallelAttr:
			o.fileCacheReadCountCacheHitFalseReadTypeParallelAtomic.Add(inc)
		case ReadTypeRandomAttr:
			o.fileCacheReadCountCacheHitFalseReadTypeRandomAtomic.Add(inc)
		case ReadTypeSequentialAttr:
			o.fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic.Add(inc)
		case ReadTypeUnknownAttr:
			o.fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(readType))
			return
		}
	}
}

func (o *otelMetrics) FileCacheReadLatencies(
	ctx context.Context, latency time.Duration, cacheHit bool) {
	var record histogramRecord
	switch cacheHit {
	case true:
		record = histogramRecord{ctx: ctx, instrument: o.fileCacheReadLatencies, value: latency.Microseconds(), attributes: fileCacheReadLatenciesCacheHitTrueAttrSet}
	case false:
		record = histogramRecord{ctx: ctx, instrument: o.fileCacheReadLatencies, value: latency.Microseconds(), attributes: fileCacheReadLatenciesCacheHitFalseAttrSet}
	}

	select {
	case o.ch <- record: // Do nothing
	default: // Unblock writes to channel if it's full.
	}
}

func (o *otelMetrics) FsOpsCount(
	inc int64, fsOp FsOp) {
	if inc < 0 {
		logger.Errorf("Counter metric fs/ops_count received a negative increment: %d", inc)
		return
	}
	switch fsOp {
	case FsOpBatchForgetAttr:
		o.fsOpsCountFsOpBatchForgetAtomic.Add(inc)
	case FsOpCreateFileAttr:
		o.fsOpsCountFsOpCreateFileAtomic.Add(inc)
	case FsOpCreateLinkAttr:
		o.fsOpsCountFsOpCreateLinkAtomic.Add(inc)
	case FsOpCreateSymlinkAttr:
		o.fsOpsCountFsOpCreateSymlinkAtomic.Add(inc)
	case FsOpFlushFileAttr:
		o.fsOpsCountFsOpFlushFileAtomic.Add(inc)
	case FsOpForgetInodeAttr:
		o.fsOpsCountFsOpForgetInodeAtomic.Add(inc)
	case FsOpGetInodeAttributesAttr:
		o.fsOpsCountFsOpGetInodeAttributesAtomic.Add(inc)
	case FsOpLookUpInodeAttr:
		o.fsOpsCountFsOpLookUpInodeAtomic.Add(inc)
	case FsOpMkDirAttr:
		o.fsOpsCountFsOpMkDirAtomic.Add(inc)
	case FsOpMkNodeAttr:
		o.fsOpsCountFsOpMkNodeAtomic.Add(inc)
	case FsOpOpenDirAttr:
		o.fsOpsCountFsOpOpenDirAtomic.Add(inc)
	case FsOpOpenFileAttr:
		o.fsOpsCountFsOpOpenFileAtomic.Add(inc)
	case FsOpOthersAttr:
		o.fsOpsCountFsOpOthersAtomic.Add(inc)
	case FsOpReadDirAttr:
		o.fsOpsCountFsOpReadDirAtomic.Add(inc)
	case FsOpReadDirPlusAttr:
		o.fsOpsCountFsOpReadDirPlusAtomic.Add(inc)
	case FsOpReadFileAttr:
		o.fsOpsCountFsOpReadFileAtomic.Add(inc)
	case FsOpReadSymlinkAttr:
		o.fsOpsCountFsOpReadSymlinkAtomic.Add(inc)
	case FsOpReleaseDirHandleAttr:
		o.fsOpsCountFsOpReleaseDirHandleAtomic.Add(inc)
	case FsOpReleaseFileHandleAttr:
		o.fsOpsCountFsOpReleaseFileHandleAtomic.Add(inc)
	case FsOpRenameAttr:
		o.fsOpsCountFsOpRenameAtomic.Add(inc)
	case FsOpRmDirAttr:
		o.fsOpsCountFsOpRmDirAtomic.Add(inc)
	case FsOpSetInodeAttributesAttr:
		o.fsOpsCountFsOpSetInodeAttributesAtomic.Add(inc)
	case FsOpSyncFileAttr:
		o.fsOpsCountFsOpSyncFileAtomic.Add(inc)
	case FsOpUnlinkAttr:
		o.fsOpsCountFsOpUnlinkAtomic.Add(inc)
	case FsOpWriteFileAttr:
		o.fsOpsCountFsOpWriteFileAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(fsOp))
		return
	}
}

func (o *otelMetrics) FsOpsErrorCount(
	inc int64, fsErrorCategory FsErrorCategory, fsOp FsOp) {
	if inc < 0 {
		logger.Errorf("Counter metric fs/ops_error_count received a negative increment: %d", inc)
		return
	}
	switch fsErrorCategory {
	case FsErrorCategoryDEVICEERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryDIRNOTEMPTYAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryFILEDIRERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryFILEEXISTSAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryINTERRUPTERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryINVALIDARGUMENTAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryINVALIDOPERATIONAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryIOERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryMISCERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryNETWORKERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryNOTADIRAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryNOTIMPLEMENTEDAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryNOFILEORDIRAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryPERMERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryPROCESSRESOURCEMGMTERRORAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	case FsErrorCategoryTOOMANYOPENFILESAttr:
		switch fsOp {
		case FsOpBatchForgetAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic.Add(inc)
		case FsOpCreateFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic.Add(inc)
		case FsOpCreateLinkAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic.Add(inc)
		case FsOpCreateSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic.Add(inc)
		case FsOpFlushFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic.Add(inc)
		case FsOpForgetInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic.Add(inc)
		case FsOpGetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic.Add(inc)
		case FsOpLookUpInodeAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic.Add(inc)
		case FsOpMkDirAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic.Add(inc)
		case FsOpMkNodeAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic.Add(inc)
		case FsOpOpenDirAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic.Add(inc)
		case FsOpOpenFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic.Add(inc)
		case FsOpOthersAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic.Add(inc)
		case FsOpReadDirAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic.Add(inc)
		case FsOpReadDirPlusAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic.Add(inc)
		case FsOpReadFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic.Add(inc)
		case FsOpReadSymlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic.Add(inc)
		case FsOpReleaseDirHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic.Add(inc)
		case FsOpReleaseFileHandleAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic.Add(inc)
		case FsOpRenameAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic.Add(inc)
		case FsOpRmDirAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic.Add(inc)
		case FsOpSetInodeAttributesAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic.Add(inc)
		case FsOpSyncFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic.Add(inc)
		case FsOpUnlinkAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic.Add(inc)
		case FsOpWriteFileAttr:
			o.fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(fsOp))
			return
		}
	default:
		updateUnrecognizedAttribute(string(fsErrorCategory))
		return
	}
}

func (o *otelMetrics) FsOpsLatency(
	ctx context.Context, latency time.Duration, fsOp FsOp) {
	var record histogramRecord
	switch fsOp {
	case FsOpBatchForgetAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpBatchForgetAttrSet}
	case FsOpCreateFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpCreateFileAttrSet}
	case FsOpCreateLinkAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpCreateLinkAttrSet}
	case FsOpCreateSymlinkAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpCreateSymlinkAttrSet}
	case FsOpFlushFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpFlushFileAttrSet}
	case FsOpForgetInodeAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpForgetInodeAttrSet}
	case FsOpGetInodeAttributesAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpGetInodeAttributesAttrSet}
	case FsOpLookUpInodeAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpLookUpInodeAttrSet}
	case FsOpMkDirAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpMkDirAttrSet}
	case FsOpMkNodeAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpMkNodeAttrSet}
	case FsOpOpenDirAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpOpenDirAttrSet}
	case FsOpOpenFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpOpenFileAttrSet}
	case FsOpOthersAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpOthersAttrSet}
	case FsOpReadDirAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReadDirAttrSet}
	case FsOpReadDirPlusAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReadDirPlusAttrSet}
	case FsOpReadFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReadFileAttrSet}
	case FsOpReadSymlinkAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReadSymlinkAttrSet}
	case FsOpReleaseDirHandleAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReleaseDirHandleAttrSet}
	case FsOpReleaseFileHandleAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpReleaseFileHandleAttrSet}
	case FsOpRenameAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpRenameAttrSet}
	case FsOpRmDirAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpRmDirAttrSet}
	case FsOpSetInodeAttributesAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpSetInodeAttributesAttrSet}
	case FsOpSyncFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpSyncFileAttrSet}
	case FsOpUnlinkAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpUnlinkAttrSet}
	case FsOpWriteFileAttr:
		record = histogramRecord{ctx: ctx, instrument: o.fsOpsLatency, value: latency.Microseconds(), attributes: fsOpsLatencyFsOpWriteFileAttrSet}
	default:
		updateUnrecognizedAttribute(string(fsOp))
		return
	}

	select {
	case o.ch <- record: // Do nothing
	default: // Unblock writes to channel if it's full.
	}
}

func (o *otelMetrics) FsReadBytesCount(
	inc int64) {
	if inc < 0 {
		logger.Errorf("Counter metric fs/read_bytes_count received a negative increment: %d", inc)
		return
	}
	o.fsReadBytesCountAtomic.Add(inc)
}

func (o *otelMetrics) FsStreamingWriteFallbackCount(
	inc int64, openMode OpenMode, writeFallbackReason WriteFallbackReason) {
	if inc < 0 {
		logger.Errorf("Counter metric fs/streaming_write_fallback_count received a negative increment: %d", inc)
		return
	}
	switch openMode {
	case OpenModeOtherAttr:
		switch writeFallbackReason {
		case WriteFallbackReasonConcurrencyLimitBreachedAttr:
			o.fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic.Add(inc)
		case WriteFallbackReasonExistingFileAttr:
			o.fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic.Add(inc)
		case WriteFallbackReasonOtherAttr:
			o.fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic.Add(inc)
		case WriteFallbackReasonOutOfOrderAttr:
			o.fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(writeFallbackReason))
			return
		}
	case OpenModeReadWriteAttr:
		switch writeFallbackReason {
		case WriteFallbackReasonConcurrencyLimitBreachedAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic.Add(inc)
		case WriteFallbackReasonExistingFileAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic.Add(inc)
		case WriteFallbackReasonOtherAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic.Add(inc)
		case WriteFallbackReasonOutOfOrderAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(writeFallbackReason))
			return
		}
	case OpenModeReadWriteAppendAttr:
		switch writeFallbackReason {
		case WriteFallbackReasonConcurrencyLimitBreachedAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic.Add(inc)
		case WriteFallbackReasonExistingFileAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic.Add(inc)
		case WriteFallbackReasonOtherAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic.Add(inc)
		case WriteFallbackReasonOutOfOrderAttr:
			o.fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(writeFallbackReason))
			return
		}
	case OpenModeWriteOnlyAttr:
		switch writeFallbackReason {
		case WriteFallbackReasonConcurrencyLimitBreachedAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic.Add(inc)
		case WriteFallbackReasonExistingFileAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic.Add(inc)
		case WriteFallbackReasonOtherAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic.Add(inc)
		case WriteFallbackReasonOutOfOrderAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(writeFallbackReason))
			return
		}
	case OpenModeWriteOnlyAppendAttr:
		switch writeFallbackReason {
		case WriteFallbackReasonConcurrencyLimitBreachedAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic.Add(inc)
		case WriteFallbackReasonExistingFileAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic.Add(inc)
		case WriteFallbackReasonOtherAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic.Add(inc)
		case WriteFallbackReasonOutOfOrderAttr:
			o.fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(writeFallbackReason))
			return
		}
	default:
		updateUnrecognizedAttribute(string(openMode))
		return
	}
}

func (o *otelMetrics) GcsDownloadBytesCount(
	inc int64, readType ReadType) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/download_bytes_count received a negative increment: %d", inc)
		return
	}
	switch readType {
	case ReadTypeBufferedAttr:
		o.gcsDownloadBytesCountReadTypeBufferedAtomic.Add(inc)
	case ReadTypeParallelAttr:
		o.gcsDownloadBytesCountReadTypeParallelAtomic.Add(inc)
	case ReadTypeRandomAttr:
		o.gcsDownloadBytesCountReadTypeRandomAtomic.Add(inc)
	case ReadTypeSequentialAttr:
		o.gcsDownloadBytesCountReadTypeSequentialAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(readType))
		return
	}
}

func (o *otelMetrics) GcsReadBytesCount(
	inc int64) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/read_bytes_count received a negative increment: %d", inc)
		return
	}
	o.gcsReadBytesCountAtomic.Add(inc)
}

func (o *otelMetrics) GcsReadCount(
	inc int64, readType ReadType) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/read_count received a negative increment: %d", inc)
		return
	}
	switch readType {
	case ReadTypeParallelAttr:
		o.gcsReadCountReadTypeParallelAtomic.Add(inc)
	case ReadTypeRandomAttr:
		o.gcsReadCountReadTypeRandomAtomic.Add(inc)
	case ReadTypeSequentialAttr:
		o.gcsReadCountReadTypeSequentialAtomic.Add(inc)
	case ReadTypeUnknownAttr:
		o.gcsReadCountReadTypeUnknownAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(readType))
		return
	}
}

func (o *otelMetrics) GcsReaderCount(
	inc int64, ioMethod IoMethod) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/reader_count received a negative increment: %d", inc)
		return
	}
	switch ioMethod {
	case IoMethodClosedAttr:
		o.gcsReaderCountIoMethodClosedAtomic.Add(inc)
	case IoMethodOpenedAttr:
		o.gcsReaderCountIoMethodOpenedAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(ioMethod))
		return
	}
}

func (o *otelMetrics) GcsRequestCount(
	inc int64, errorType ErrorType, gcsMethod GcsMethod) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/request_count received a negative increment: %d", inc)
		return
	}
	switch errorType {
	case ErrorTypeABORTEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeALREADYEXISTSAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeAUTHENTICATIONERRORAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeCANCELLEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeCHECKSUMMISMATCHAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeCONNECTIONERRORAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeDATALOSSAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeDEADLINEEXCEEDEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeDNSFAILUREAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeFAILEDPRECONDITIONAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeINTERNALAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeINVALIDARGUMENTAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeNOTFOUNDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeOKAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeOUTOFRANGEAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypePERMISSIONDENIEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeRESOURCEEXHAUSTEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeTIMEOUTAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeTLSFAILUREAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeUNAUTHENTICATEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeUNAVAILABLEAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeUNIMPLEMENTEDAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	case ErrorTypeUNKNOWNAttr:
		switch gcsMethod {
		case GcsMethodAbortUploadAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic.Add(inc)
		case GcsMethodComposeObjectsAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic.Add(inc)
		case GcsMethodCopyObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic.Add(inc)
		case GcsMethodCreateAppendableObjectWriterAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic.Add(inc)
		case GcsMethodCreateFolderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic.Add(inc)
		case GcsMethodCreateObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic.Add(inc)
		case GcsMethodCreateObjectChunkWriterAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic.Add(inc)
		case GcsMethodDeleteFolderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic.Add(inc)
		case GcsMethodDeleteObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic.Add(inc)
		case GcsMethodFinalizeUploadAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic.Add(inc)
		case GcsMethodFlushPendingWritesAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic.Add(inc)
		case GcsMethodGetFolderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic.Add(inc)
		case GcsMethodListObjectsAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic.Add(inc)
		case GcsMethodMoveObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic.Add(inc)
		case GcsMethodMultiRangeDownloaderAddAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic.Add(inc)
		case GcsMethodNewMultiRangeDownloaderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic.Add(inc)
		case GcsMethodNewReaderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic.Add(inc)
		case GcsMethodRenameFolderAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic.Add(inc)
		case GcsMethodStatObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic.Add(inc)
		case GcsMethodUpdateObjectAttr:
			o.gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic.Add(inc)
		default:
			updateUnrecognizedAttribute(string(gcsMethod))
			return
		}
	default:
		updateUnrecognizedAttribute(string(errorType))
		return
	}
}

func (o *otelMetrics) GcsRequestLatencies(
	ctx context.Context, latency time.Duration, gcsMethod GcsMethod) {
	var record histogramRecord
	switch gcsMethod {
	case GcsMethodAbortUploadAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodAbortUploadAttrSet}
	case GcsMethodComposeObjectsAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodComposeObjectsAttrSet}
	case GcsMethodCopyObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodCopyObjectAttrSet}
	case GcsMethodCreateAppendableObjectWriterAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodCreateAppendableObjectWriterAttrSet}
	case GcsMethodCreateFolderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodCreateFolderAttrSet}
	case GcsMethodCreateObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodCreateObjectAttrSet}
	case GcsMethodCreateObjectChunkWriterAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodCreateObjectChunkWriterAttrSet}
	case GcsMethodDeleteFolderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodDeleteFolderAttrSet}
	case GcsMethodDeleteObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodDeleteObjectAttrSet}
	case GcsMethodFinalizeUploadAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodFinalizeUploadAttrSet}
	case GcsMethodFlushPendingWritesAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodFlushPendingWritesAttrSet}
	case GcsMethodGetFolderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodGetFolderAttrSet}
	case GcsMethodListObjectsAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodListObjectsAttrSet}
	case GcsMethodMoveObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodMoveObjectAttrSet}
	case GcsMethodMultiRangeDownloaderAddAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodMultiRangeDownloaderAddAttrSet}
	case GcsMethodNewMultiRangeDownloaderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodNewMultiRangeDownloaderAttrSet}
	case GcsMethodNewReaderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodNewReaderAttrSet}
	case GcsMethodRenameFolderAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodRenameFolderAttrSet}
	case GcsMethodStatObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodStatObjectAttrSet}
	case GcsMethodUpdateObjectAttr:
		record = histogramRecord{ctx: ctx, instrument: o.gcsRequestLatencies, value: latency.Milliseconds(), attributes: gcsRequestLatenciesGcsMethodUpdateObjectAttrSet}
	default:
		updateUnrecognizedAttribute(string(gcsMethod))
		return
	}

	select {
	case o.ch <- record: // Do nothing
	default: // Unblock writes to channel if it's full.
	}
}

func (o *otelMetrics) GcsRetryCount(
	inc int64, retryErrorCategory RetryErrorCategory) {
	if inc < 0 {
		logger.Errorf("Counter metric gcs/retry_count received a negative increment: %d", inc)
		return
	}
	switch retryErrorCategory {
	case RetryErrorCategoryOTHERERRORSAttr:
		o.gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic.Add(inc)
	case RetryErrorCategorySTALLEDREADREQUESTAttr:
		o.gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(retryErrorCategory))
		return
	}
}

func (o *otelMetrics) MetadataCacheReadCount(
	inc int64, cacheHit bool, entryStatus EntryStatus, lookupDetail LookupDetail) {
	if inc < 0 {
		logger.Errorf("Counter metric metadata_cache/read_count received a negative increment: %d", inc)
		return
	}
	switch cacheHit {
	case true:
		switch entryStatus {
		case EntryStatusAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		case EntryStatusNegativeAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		case EntryStatusPositiveAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		default:
			updateUnrecognizedAttribute(string(entryStatus))
			return
		}
	case false:
		switch entryStatus {
		case EntryStatusAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		case EntryStatusNegativeAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		case EntryStatusPositiveAttr:
			switch lookupDetail {
			case LookupDetailFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic.Add(inc)
			case LookupDetailNotFoundAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic.Add(inc)
			case LookupDetailTtlExpiredAttr:
				o.metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic.Add(inc)
			default:
				updateUnrecognizedAttribute(string(lookupDetail))
				return
			}
		default:
			updateUnrecognizedAttribute(string(entryStatus))
			return
		}
	}
}

func (o *otelMetrics) MetadataCacheSize(
	inc int64, entryStatus EntryStatus) {
	switch entryStatus {
	case EntryStatusNegativeAttr:
		o.metadataCacheSizeEntryStatusNegativeAtomic.Add(inc)
	case EntryStatusPositiveAttr:
		o.metadataCacheSizeEntryStatusPositiveAtomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(entryStatus))
		return
	}
}

func (o *otelMetrics) ReadBlockSizes(
	ctx context.Context, value int64) {
	record := histogramRecord{ctx: ctx, instrument: o.readBlockSizes, value: value}

	select {
	case o.ch <- record: // Do nothing
	default: // Unblock writes to channel if it's full.
	}
}

func (o *otelMetrics) TestUpdownCounter(
	inc int64) {
	o.testUpdownCounterAtomic.Add(inc)
}

func (o *otelMetrics) TestUpdownCounterWithAttrs(
	inc int64, requestType RequestType) {
	switch requestType {
	case RequestTypeAttr1Attr:
		o.testUpdownCounterWithAttrsRequestTypeAttr1Atomic.Add(inc)
	case RequestTypeAttr2Attr:
		o.testUpdownCounterWithAttrsRequestTypeAttr2Atomic.Add(inc)
	default:
		updateUnrecognizedAttribute(string(requestType))
		return
	}
}

func NewOTelMetrics(ctx context.Context, workers int, bufferSize int) (*otelMetrics, error) {
	ch := make(chan histogramRecord, bufferSize)
	var wg sync.WaitGroup
	startSampledLogging(ctx)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for record := range ch {
				if record.attributes != nil {
					record.instrument.Record(record.ctx, record.value, record.attributes)
				} else {
					record.instrument.Record(record.ctx, record.value)
				}
			}
		}()
	}
	meter := otel.Meter("gcsfuse")
	var bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic,
		bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic atomic.Int64

	var fileCacheReadBytesCountReadTypeParallelAtomic,
		fileCacheReadBytesCountReadTypeRandomAtomic,
		fileCacheReadBytesCountReadTypeSequentialAtomic,
		fileCacheReadBytesCountReadTypeUnknownAtomic atomic.Int64

	var fileCacheReadCountCacheHitTrueReadTypeParallelAtomic,
		fileCacheReadCountCacheHitTrueReadTypeRandomAtomic,
		fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic,
		fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic,
		fileCacheReadCountCacheHitFalseReadTypeParallelAtomic,
		fileCacheReadCountCacheHitFalseReadTypeRandomAtomic,
		fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic,
		fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic atomic.Int64

	var fsOpsCountFsOpBatchForgetAtomic,
		fsOpsCountFsOpCreateFileAtomic,
		fsOpsCountFsOpCreateLinkAtomic,
		fsOpsCountFsOpCreateSymlinkAtomic,
		fsOpsCountFsOpFlushFileAtomic,
		fsOpsCountFsOpForgetInodeAtomic,
		fsOpsCountFsOpGetInodeAttributesAtomic,
		fsOpsCountFsOpLookUpInodeAtomic,
		fsOpsCountFsOpMkDirAtomic,
		fsOpsCountFsOpMkNodeAtomic,
		fsOpsCountFsOpOpenDirAtomic,
		fsOpsCountFsOpOpenFileAtomic,
		fsOpsCountFsOpOthersAtomic,
		fsOpsCountFsOpReadDirAtomic,
		fsOpsCountFsOpReadDirPlusAtomic,
		fsOpsCountFsOpReadFileAtomic,
		fsOpsCountFsOpReadSymlinkAtomic,
		fsOpsCountFsOpReleaseDirHandleAtomic,
		fsOpsCountFsOpReleaseFileHandleAtomic,
		fsOpsCountFsOpRenameAtomic,
		fsOpsCountFsOpRmDirAtomic,
		fsOpsCountFsOpSetInodeAttributesAtomic,
		fsOpsCountFsOpSyncFileAtomic,
		fsOpsCountFsOpUnlinkAtomic,
		fsOpsCountFsOpWriteFileAtomic atomic.Int64

	var fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic atomic.Int64

	var fsReadBytesCountAtomic atomic.Int64

	var fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic atomic.Int64

	var gcsDownloadBytesCountReadTypeBufferedAtomic,
		gcsDownloadBytesCountReadTypeParallelAtomic,
		gcsDownloadBytesCountReadTypeRandomAtomic,
		gcsDownloadBytesCountReadTypeSequentialAtomic atomic.Int64

	var gcsReadBytesCountAtomic atomic.Int64

	var gcsReadCountReadTypeParallelAtomic,
		gcsReadCountReadTypeRandomAtomic,
		gcsReadCountReadTypeSequentialAtomic,
		gcsReadCountReadTypeUnknownAtomic atomic.Int64

	var gcsReaderCountIoMethodClosedAtomic,
		gcsReaderCountIoMethodOpenedAtomic atomic.Int64

	var gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic atomic.Int64

	var gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic,
		gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic atomic.Int64

	var metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic atomic.Int64

	var metadataCacheSizeEntryStatusNegativeAtomic,
		metadataCacheSizeEntryStatusPositiveAtomic atomic.Int64

	var testUpdownCounterAtomic atomic.Int64

	var testUpdownCounterWithAttrsRequestTypeAttr1Atomic,
		testUpdownCounterWithAttrsRequestTypeAttr2Atomic atomic.Int64

	_, err0 := meter.Int64ObservableCounter("buffered_read/fallback_trigger_count",
		metric.WithDescription("The cumulative number of times the BufferedReader falls back to a different reader, along with the reason: random_read_detected or insufficient_memory."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic, bufferedReadFallbackTriggerCountReasonInsufficientMemoryAttrSet)
			conditionallyObserve(obsrv, &bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic, bufferedReadFallbackTriggerCountReasonRandomReadDetectedAttrSet)
			return nil
		}))

	bufferedReadReadLatency, err1 := meter.Int64Histogram("buffered_read/read_latency",
		metric.WithDescription("The cumulative distribution of latencies for ReadAt calls served by the buffered reader."),
		metric.WithUnit("us"),
		metric.WithExplicitBucketBoundaries(50, 100, 200, 400, 800, 1500, 3000, 5000, 10000, 20000, 50000, 100000, 200000, 500000, 1000000, 2000000, 5000000, 10000000, 20000000, 50000000, 100000000, 200000000, 500000000))

	_, err2 := meter.Int64ObservableCounter("file_cache/read_bytes_count",
		metric.WithDescription("The cumulative number of bytes read from file cache along with read type - Sequential/Random"),
		metric.WithUnit("By"),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fileCacheReadBytesCountReadTypeParallelAtomic, fileCacheReadBytesCountReadTypeParallelAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadBytesCountReadTypeRandomAtomic, fileCacheReadBytesCountReadTypeRandomAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadBytesCountReadTypeSequentialAtomic, fileCacheReadBytesCountReadTypeSequentialAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadBytesCountReadTypeUnknownAtomic, fileCacheReadBytesCountReadTypeUnknownAttrSet)
			return nil
		}))

	_, err3 := meter.Int64ObservableCounter("file_cache/read_count",
		metric.WithDescription("Specifies the number of read requests made via file cache along with type - Sequential/Random and cache hit - true/false"),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitTrueReadTypeParallelAtomic, fileCacheReadCountCacheHitTrueReadTypeParallelAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitTrueReadTypeRandomAtomic, fileCacheReadCountCacheHitTrueReadTypeRandomAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic, fileCacheReadCountCacheHitTrueReadTypeSequentialAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic, fileCacheReadCountCacheHitTrueReadTypeUnknownAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitFalseReadTypeParallelAtomic, fileCacheReadCountCacheHitFalseReadTypeParallelAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitFalseReadTypeRandomAtomic, fileCacheReadCountCacheHitFalseReadTypeRandomAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic, fileCacheReadCountCacheHitFalseReadTypeSequentialAttrSet)
			conditionallyObserve(obsrv, &fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic, fileCacheReadCountCacheHitFalseReadTypeUnknownAttrSet)
			return nil
		}))

	fileCacheReadLatencies, err4 := meter.Int64Histogram("file_cache/read_latencies",
		metric.WithDescription("The cumulative distribution of the file cache read latencies along with cache hit - true/false."),
		metric.WithUnit("us"),
		metric.WithExplicitBucketBoundaries(50, 100, 200, 400, 800, 1500, 3000, 5000, 10000, 20000, 50000, 100000, 200000, 500000, 1000000, 2000000, 5000000, 10000000, 20000000, 50000000, 100000000, 200000000, 500000000))

	_, err5 := meter.Int64ObservableCounter("fs/ops_count",
		metric.WithDescription("The cumulative number of ops processed by the file system."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fsOpsCountFsOpBatchForgetAtomic, fsOpsCountFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpCreateFileAtomic, fsOpsCountFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpCreateLinkAtomic, fsOpsCountFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpCreateSymlinkAtomic, fsOpsCountFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpFlushFileAtomic, fsOpsCountFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpForgetInodeAtomic, fsOpsCountFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpGetInodeAttributesAtomic, fsOpsCountFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpLookUpInodeAtomic, fsOpsCountFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpMkDirAtomic, fsOpsCountFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpMkNodeAtomic, fsOpsCountFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpOpenDirAtomic, fsOpsCountFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpOpenFileAtomic, fsOpsCountFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpOthersAtomic, fsOpsCountFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReadDirAtomic, fsOpsCountFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReadDirPlusAtomic, fsOpsCountFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReadFileAtomic, fsOpsCountFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReadSymlinkAtomic, fsOpsCountFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReleaseDirHandleAtomic, fsOpsCountFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpReleaseFileHandleAtomic, fsOpsCountFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpRenameAtomic, fsOpsCountFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpRmDirAtomic, fsOpsCountFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpSetInodeAttributesAtomic, fsOpsCountFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpSyncFileAtomic, fsOpsCountFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpUnlinkAtomic, fsOpsCountFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsCountFsOpWriteFileAtomic, fsOpsCountFsOpWriteFileAttrSet)
			return nil
		}))

	_, err6 := meter.Int64ObservableCounter("fs/ops_error_count",
		metric.WithDescription("The cumulative number of errors generated by file system operations."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAttrSet)
			conditionallyObserve(obsrv, &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic, fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAttrSet)
			return nil
		}))

	fsOpsLatency, err7 := meter.Int64Histogram("fs/ops_latency",
		metric.WithDescription("The cumulative distribution of file system operation latencies"),
		metric.WithUnit("us"),
		metric.WithExplicitBucketBoundaries(50, 100, 200, 400, 800, 1500, 3000, 5000, 10000, 20000, 50000, 100000, 200000, 500000, 1000000, 2000000, 5000000, 10000000, 20000000, 50000000, 100000000, 200000000, 500000000))

	_, err8 := meter.Int64ObservableCounter("fs/read_bytes_count",
		metric.WithDescription("The cumulative number of bytes GCSFuse returned for file read requests, regardless of where the data came from (e.g., GCS or the file cache). Its rate gives the read throughput served by GCSFuse. Reads served from the kernel page cache never reach GCSFuse and are not counted."),
		metric.WithUnit("By"),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fsReadBytesCountAtomic)
			return nil
		}))

	_, err9 := meter.Int64ObservableCounter("fs/streaming_write_fallback_count",
		metric.WithDescription("The cumulative number of streaming write fallbacks with reason attached"),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic, fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic, fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic, fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic, fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic, fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAttrSet)
			conditionallyObserve(obsrv, &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic, fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAttrSet)
			return nil
		}))

	_, err10 := meter.Int64ObservableCounter("gcs/download_bytes_count",
		metric.WithDescription("The cumulative number of bytes downloaded from GCS along with type - Sequential/Random"),
		metric.WithUnit("By"),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsDownloadBytesCountReadTypeBufferedAtomic, gcsDownloadBytesCountReadTypeBufferedAttrSet)
			conditionallyObserve(obsrv, &gcsDownloadBytesCountReadTypeParallelAtomic, gcsDownloadBytesCountReadTypeParallelAttrSet)
			conditionallyObserve(obsrv, &gcsDownloadBytesCountReadTypeRandomAtomic, gcsDownloadBytesCountReadTypeRandomAttrSet)
			conditionallyObserve(obsrv, &gcsDownloadBytesCountReadTypeSequentialAtomic, gcsDownloadBytesCountReadTypeSequentialAttrSet)
			return nil
		}))

	_, err11 := meter.Int64ObservableCounter("gcs/read_bytes_count",
		metric.WithDescription("The cumulative number of bytes read from GCS objects."),
		metric.WithUnit("By"),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsReadBytesCountAtomic)
			return nil
		}))

	_, err12 := meter.Int64ObservableCounter("gcs/read_count",
		metric.WithDescription("Specifies the number of gcs reads made along with type - Sequential/Random"),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsReadCountReadTypeParallelAtomic, gcsReadCountReadTypeParallelAttrSet)
			conditionallyObserve(obsrv, &gcsReadCountReadTypeRandomAtomic, gcsReadCountReadTypeRandomAttrSet)
			conditionallyObserve(obsrv, &gcsReadCountReadTypeSequentialAtomic, gcsReadCountReadTypeSequentialAttrSet)
			conditionallyObserve(obsrv, &gcsReadCountReadTypeUnknownAtomic, gcsReadCountReadTypeUnknownAttrSet)
			return nil
		}))

	_, err13 := meter.Int64ObservableCounter("gcs/reader_count",
		metric.WithDescription("The cumulative number of GCS object readers opened or closed."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsReaderCountIoMethodClosedAtomic, gcsReaderCountIoMethodClosedAttrSet)
			conditionallyObserve(obsrv, &gcsReaderCountIoMethodOpenedAtomic, gcsReaderCountIoMethodOpenedAttrSet)
			return nil
		}))

	_, err14 := meter.Int64ObservableCounter("gcs/request_count",
		metric.WithDescription("The cumulative number of GCS requests processed along with the GCS method and the outcome (error_type). error_type is OK for success, the canonical status for errors reported by GCS (e.g. NOT_FOUND, RESOURCE_EXHAUSTED), or a client-side class (TIMEOUT, DNS_FAILURE, CONNECTION_ERROR, TLS_FAILURE, AUTHENTICATION_ERROR, CHECKSUM_MISMATCH). Values match the GCS Go SDK v1.71.0 error.type attribute."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeOKGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeOKGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeOKGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeOKGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeOKGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeOKGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAttrSet)
			conditionallyObserve(obsrv, &gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic, gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAttrSet)
			return nil
		}))

	gcsRequestLatencies, err15 := meter.Int64Histogram("gcs/request_latencies",
		metric.WithDescription("The cumulative distribution of the GCS request latencies."),
		metric.WithUnit("ms"),
		metric.WithExplicitBucketBoundaries(1, 2, 4, 10, 20, 50, 100, 200, 400, 800, 1500, 3000, 5000, 10000, 20000, 50000, 100000, 200000, 500000))

	_, err16 := meter.Int64ObservableCounter("gcs/retry_count",
		metric.WithDescription("The cumulative number of retry requests made to GCS."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic, gcsRetryCountRetryErrorCategoryOTHERERRORSAttrSet)
			conditionallyObserve(obsrv, &gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic, gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAttrSet)
			return nil
		}))

	_, err17 := meter.Int64ObservableCounter("metadata_cache/read_count",
		metric.WithDescription("Total number of read requests to the metadata cache. Use attributes to analyze hit/miss ratios, entry types, and specific lookup outcomes (e.g., expiration vs. total absence)."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic, metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAttrSet)
			conditionallyObserve(obsrv, &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic, metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAttrSet)
			return nil
		}))

	_, err18 := meter.Int64ObservableUpDownCounter("metadata_cache/size",
		metric.WithDescription("The total memory size (in bytes) of the entries in the metadata cache"),
		metric.WithUnit("By"),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			observeUpDownCounter(obsrv, &metadataCacheSizeEntryStatusNegativeAtomic, metadataCacheSizeEntryStatusNegativeAttrSet)
			observeUpDownCounter(obsrv, &metadataCacheSizeEntryStatusPositiveAtomic, metadataCacheSizeEntryStatusPositiveAttrSet)
			return nil
		}))

	readBlockSizes, err19 := meter.Int64Histogram("read/block_sizes",
		metric.WithDescription("The cumulative distribution of read block sizes across different bucket boundaries"),
		metric.WithUnit("By"),
		metric.WithExplicitBucketBoundaries(0, 8192, 16384, 32768, 65536, 131072, 262144, 524288, 1048576, 2097152, 4194304, 8388608, 16777216, 33554432, 67108864, 134217728))

	_, err20 := meter.Int64ObservableUpDownCounter("test/updown_counter",
		metric.WithDescription("Test metric for updown counters."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			observeUpDownCounter(obsrv, &testUpdownCounterAtomic)
			return nil
		}))

	_, err21 := meter.Int64ObservableUpDownCounter("test/updown_counter_with_attrs",
		metric.WithDescription("Test metric for updown counters with attributes."),
		metric.WithUnit(""),
		metric.WithInt64Callback(func(_ context.Context, obsrv metric.Int64Observer) error {
			observeUpDownCounter(obsrv, &testUpdownCounterWithAttrsRequestTypeAttr1Atomic, testUpdownCounterWithAttrsRequestTypeAttr1AttrSet)
			observeUpDownCounter(obsrv, &testUpdownCounterWithAttrsRequestTypeAttr2Atomic, testUpdownCounterWithAttrsRequestTypeAttr2AttrSet)
			return nil
		}))

	errs := []error{err0, err1, err2, err3, err4, err5, err6, err7, err8, err9, err10, err11, err12, err13, err14, err15, err16, err17, err18, err19, err20, err21}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &otelMetrics{
		ch: ch,
		wg: &wg,
		bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic: &bufferedReadFallbackTriggerCountReasonInsufficientMemoryAtomic,
		bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic: &bufferedReadFallbackTriggerCountReasonRandomReadDetectedAtomic,
		bufferedReadReadLatency:                                                            bufferedReadReadLatency,
		fileCacheReadBytesCountReadTypeParallelAtomic:                                      &fileCacheReadBytesCountReadTypeParallelAtomic,
		fileCacheReadBytesCountReadTypeRandomAtomic:                                        &fileCacheReadBytesCountReadTypeRandomAtomic,
		fileCacheReadBytesCountReadTypeSequentialAtomic:                                    &fileCacheReadBytesCountReadTypeSequentialAtomic,
		fileCacheReadBytesCountReadTypeUnknownAtomic:                                       &fileCacheReadBytesCountReadTypeUnknownAtomic,
		fileCacheReadCountCacheHitTrueReadTypeParallelAtomic:                               &fileCacheReadCountCacheHitTrueReadTypeParallelAtomic,
		fileCacheReadCountCacheHitTrueReadTypeRandomAtomic:                                 &fileCacheReadCountCacheHitTrueReadTypeRandomAtomic,
		fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic:                             &fileCacheReadCountCacheHitTrueReadTypeSequentialAtomic,
		fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic:                                &fileCacheReadCountCacheHitTrueReadTypeUnknownAtomic,
		fileCacheReadCountCacheHitFalseReadTypeParallelAtomic:                              &fileCacheReadCountCacheHitFalseReadTypeParallelAtomic,
		fileCacheReadCountCacheHitFalseReadTypeRandomAtomic:                                &fileCacheReadCountCacheHitFalseReadTypeRandomAtomic,
		fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic:                            &fileCacheReadCountCacheHitFalseReadTypeSequentialAtomic,
		fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic:                               &fileCacheReadCountCacheHitFalseReadTypeUnknownAtomic,
		fileCacheReadLatencies:                                                             fileCacheReadLatencies,
		fsOpsCountFsOpBatchForgetAtomic:                                                    &fsOpsCountFsOpBatchForgetAtomic,
		fsOpsCountFsOpCreateFileAtomic:                                                     &fsOpsCountFsOpCreateFileAtomic,
		fsOpsCountFsOpCreateLinkAtomic:                                                     &fsOpsCountFsOpCreateLinkAtomic,
		fsOpsCountFsOpCreateSymlinkAtomic:                                                  &fsOpsCountFsOpCreateSymlinkAtomic,
		fsOpsCountFsOpFlushFileAtomic:                                                      &fsOpsCountFsOpFlushFileAtomic,
		fsOpsCountFsOpForgetInodeAtomic:                                                    &fsOpsCountFsOpForgetInodeAtomic,
		fsOpsCountFsOpGetInodeAttributesAtomic:                                             &fsOpsCountFsOpGetInodeAttributesAtomic,
		fsOpsCountFsOpLookUpInodeAtomic:                                                    &fsOpsCountFsOpLookUpInodeAtomic,
		fsOpsCountFsOpMkDirAtomic:                                                          &fsOpsCountFsOpMkDirAtomic,
		fsOpsCountFsOpMkNodeAtomic:                                                         &fsOpsCountFsOpMkNodeAtomic,
		fsOpsCountFsOpOpenDirAtomic:                                                        &fsOpsCountFsOpOpenDirAtomic,
		fsOpsCountFsOpOpenFileAtomic:                                                       &fsOpsCountFsOpOpenFileAtomic,
		fsOpsCountFsOpOthersAtomic:                                                         &fsOpsCountFsOpOthersAtomic,
		fsOpsCountFsOpReadDirAtomic:                                                        &fsOpsCountFsOpReadDirAtomic,
		fsOpsCountFsOpReadDirPlusAtomic:                                                    &fsOpsCountFsOpReadDirPlusAtomic,
		fsOpsCountFsOpReadFileAtomic:                                                       &fsOpsCountFsOpReadFileAtomic,
		fsOpsCountFsOpReadSymlinkAtomic:                                                    &fsOpsCountFsOpReadSymlinkAtomic,
		fsOpsCountFsOpReleaseDirHandleAtomic:                                               &fsOpsCountFsOpReleaseDirHandleAtomic,
		fsOpsCountFsOpReleaseFileHandleAtomic:                                              &fsOpsCountFsOpReleaseFileHandleAtomic,
		fsOpsCountFsOpRenameAtomic:                                                         &fsOpsCountFsOpRenameAtomic,
		fsOpsCountFsOpRmDirAtomic:                                                          &fsOpsCountFsOpRmDirAtomic,
		fsOpsCountFsOpSetInodeAttributesAtomic:                                             &fsOpsCountFsOpSetInodeAttributesAtomic,
		fsOpsCountFsOpSyncFileAtomic:                                                       &fsOpsCountFsOpSyncFileAtomic,
		fsOpsCountFsOpUnlinkAtomic:                                                         &fsOpsCountFsOpUnlinkAtomic,
		fsOpsCountFsOpWriteFileAtomic:                                                      &fsOpsCountFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic:                     &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic:                      &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic:                      &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic:                   &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic:                       &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic:                           &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic:                          &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic:                         &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic:                          &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic:                         &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic:                     &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic:                &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic:               &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic:                          &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic:                           &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic:                          &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic:                       &fsOpsErrorCountFsErrorCategoryDEVICEERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic:                     &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic:                      &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic:                      &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic:                   &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic:                       &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic:                           &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic:                          &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic:                         &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic:                          &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic:                         &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic:                     &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic:                &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic:               &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic:                          &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic:                           &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic:                        &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic:                          &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic:                       &fsOpsErrorCountFsErrorCategoryDIRNOTEMPTYFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic:                     &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic:                     &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic:                  &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic:             &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic:                          &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic:                        &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic:                       &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic:                        &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic:                       &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic:               &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic:              &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic:                          &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic:             &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic:                       &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEDIRERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic:                       &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic:                       &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic:                    &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic:                        &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic:               &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic:                            &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic:                           &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic:                          &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic:                           &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic:                          &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic:                      &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic:                 &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic:                &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic:                           &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic:                            &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic:               &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic:                         &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic:                           &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic:                        &fsOpsErrorCountFsErrorCategoryFILEEXISTSFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic:                  &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic:                   &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic:                &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic:                    &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic:                  &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic:           &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic:                  &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic:                        &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic:                       &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic:                      &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic:                     &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic:                       &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic:                      &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic:                  &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic:                     &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic:                  &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic:             &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic:            &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic:                       &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic:                        &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic:           &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic:                     &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic:                    &fsOpsErrorCountFsErrorCategoryINTERRUPTERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic:                  &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic:                  &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic:               &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic:          &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic:                       &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic:                    &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic:                    &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic:            &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic:           &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic:                       &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic:          &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic:                    &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINVALIDARGUMENTFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic:                &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic:                 &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic:              &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic:                  &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic:                &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic:         &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic:                &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic:                    &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic:                    &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic:                &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic:                &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic:           &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic:          &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic:                      &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic:         &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic:                   &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic:                  &fsOpsErrorCountFsErrorCategoryINVALIDOPERATIONFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic:                         &fsOpsErrorCountFsErrorCategoryIOERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic:                          &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic:                          &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryIOERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic:                           &fsOpsErrorCountFsErrorCategoryIOERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic:                         &fsOpsErrorCountFsErrorCategoryIOERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic:                  &fsOpsErrorCountFsErrorCategoryIOERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic:                         &fsOpsErrorCountFsErrorCategoryIOERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic:                               &fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic:                              &fsOpsErrorCountFsErrorCategoryIOERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic:                             &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic:                            &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic:                              &fsOpsErrorCountFsErrorCategoryIOERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic:                             &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic:                         &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic:                            &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic:                         &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic:                    &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic:                   &fsOpsErrorCountFsErrorCategoryIOERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic:                              &fsOpsErrorCountFsErrorCategoryIOERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic:                               &fsOpsErrorCountFsErrorCategoryIOERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic:                  &fsOpsErrorCountFsErrorCategoryIOERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic:                            &fsOpsErrorCountFsErrorCategoryIOERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic:                              &fsOpsErrorCountFsErrorCategoryIOERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic:                           &fsOpsErrorCountFsErrorCategoryIOERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic:                       &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic:                        &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic:                        &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic:                         &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic:                       &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic:                &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic:                       &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic:                             &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic:                            &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic:                           &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic:                          &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic:                            &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic:                           &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic:                       &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic:                          &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic:                  &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic:                 &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic:                            &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic:                             &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic:                &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic:                          &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic:                            &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic:                         &fsOpsErrorCountFsErrorCategoryMISCERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic:                    &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic:                     &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic:                     &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic:                  &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic:                      &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic:                    &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic:             &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic:                    &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic:                          &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic:                         &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic:                        &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic:                       &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic:                         &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic:                        &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic:                    &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic:                       &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic:                    &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic:               &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic:              &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic:                         &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic:                          &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic:             &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic:                       &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic:                         &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic:                      &fsOpsErrorCountFsErrorCategoryNETWORKERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic:                         &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic:                          &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic:                          &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic:                           &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic:                         &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic:                         &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic:                               &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic:                              &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic:                             &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic:                            &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic:                              &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic:                             &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic:                         &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic:                            &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic:                         &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic:                    &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic:                   &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic:                              &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic:                               &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic:                            &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic:                              &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic:                           &fsOpsErrorCountFsErrorCategoryNOTADIRFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic:                   &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic:                   &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic:                &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic:                    &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic:           &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic:                        &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic:                       &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic:                      &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic:                     &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic:                       &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic:                      &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic:                     &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic:                  &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic:             &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic:            &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic:                       &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic:                        &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic:           &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic:                     &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic:                    &fsOpsErrorCountFsErrorCategoryNOTIMPLEMENTEDFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic:                     &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic:                      &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic:                      &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic:                   &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic:                       &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic:                     &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic:                           &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic:                          &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic:                         &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic:                        &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic:                          &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic:                         &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic:                     &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic:                        &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic:                &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic:               &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic:                          &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic:                           &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic:              &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic:                        &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic:                          &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic:                       &fsOpsErrorCountFsErrorCategoryNOFILEORDIRFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic:                       &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic:                        &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic:                        &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic:                         &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic:                       &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic:                &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic:                       &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic:                             &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic:                            &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic:                           &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic:                          &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic:                            &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic:                           &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic:                       &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic:                          &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic:                       &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic:                  &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic:                 &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic:                            &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic:                             &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic:                &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic:                          &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic:                            &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic:                         &fsOpsErrorCountFsErrorCategoryPERMERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic:        &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic:         &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic:         &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic:      &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic:          &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic:        &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic: &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic:        &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic:              &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic:             &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic:            &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic:           &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic:             &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic:            &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic:        &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic:           &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic:        &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic:   &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic:  &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic:             &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic:              &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic: &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic:           &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic:             &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic:          &fsOpsErrorCountFsErrorCategoryPROCESSRESOURCEMGMTERRORFsOpWriteFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic:                &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpBatchForgetAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic:                 &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic:                 &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateLinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic:              &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpCreateSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic:                  &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpFlushFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic:                &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpForgetInodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic:         &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpGetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic:                &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpLookUpInodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic:                      &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic:                     &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpMkNodeAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic:                    &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic:                   &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOpenFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic:                     &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpOthersAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic:                    &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic:                &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadDirPlusAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic:                   &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic:                &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReadSymlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic:           &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseDirHandleAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic:          &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpReleaseFileHandleAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic:                     &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRenameAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic:                      &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpRmDirAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic:         &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSetInodeAttributesAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic:                   &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpSyncFileAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic:                     &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpUnlinkAtomic,
		fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic:                  &fsOpsErrorCountFsErrorCategoryTOOMANYOPENFILESFsOpWriteFileAtomic,
		fsOpsLatency:           fsOpsLatency,
		fsReadBytesCountAtomic: &fsReadBytesCountAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic:           &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic:                       &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic:                              &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic:                         &fsStreamingWriteFallbackCountOpenModeOtherWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic:       &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic:                   &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic:                          &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic:                     &fsStreamingWriteFallbackCountOpenModeReadWriteWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic: &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic:             &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic:                    &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic:               &fsStreamingWriteFallbackCountOpenModeReadWriteAppendWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic:       &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic:                   &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic:                          &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic:                     &fsStreamingWriteFallbackCountOpenModeWriteOnlyWriteFallbackReasonOutOfOrderAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic: &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonConcurrencyLimitBreachedAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic:             &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonExistingFileAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic:                    &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOtherAtomic,
		fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic:               &fsStreamingWriteFallbackCountOpenModeWriteOnlyAppendWriteFallbackReasonOutOfOrderAtomic,
		gcsDownloadBytesCountReadTypeBufferedAtomic:                                                           &gcsDownloadBytesCountReadTypeBufferedAtomic,
		gcsDownloadBytesCountReadTypeParallelAtomic:                                                           &gcsDownloadBytesCountReadTypeParallelAtomic,
		gcsDownloadBytesCountReadTypeRandomAtomic:                                                             &gcsDownloadBytesCountReadTypeRandomAtomic,
		gcsDownloadBytesCountReadTypeSequentialAtomic:                                                         &gcsDownloadBytesCountReadTypeSequentialAtomic,
		gcsReadBytesCountAtomic:                                                                &gcsReadBytesCountAtomic,
		gcsReadCountReadTypeParallelAtomic:                                                     &gcsReadCountReadTypeParallelAtomic,
		gcsReadCountReadTypeRandomAtomic:                                                       &gcsReadCountReadTypeRandomAtomic,
		gcsReadCountReadTypeSequentialAtomic:                                                   &gcsReadCountReadTypeSequentialAtomic,
		gcsReadCountReadTypeUnknownAtomic:                                                      &gcsReadCountReadTypeUnknownAtomic,
		gcsReaderCountIoMethodClosedAtomic:                                                     &gcsReaderCountIoMethodClosedAtomic,
		gcsReaderCountIoMethodOpenedAtomic:                                                     &gcsReaderCountIoMethodOpenedAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic:                              &gcsRequestCountErrorTypeABORTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic:                           &gcsRequestCountErrorTypeABORTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic:                               &gcsRequestCountErrorTypeABORTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic:             &gcsRequestCountErrorTypeABORTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic:                  &gcsRequestCountErrorTypeABORTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic:                           &gcsRequestCountErrorTypeABORTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic:                       &gcsRequestCountErrorTypeABORTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic:                                &gcsRequestCountErrorTypeABORTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic:                              &gcsRequestCountErrorTypeABORTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic:                               &gcsRequestCountErrorTypeABORTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic:                  &gcsRequestCountErrorTypeABORTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic:                  &gcsRequestCountErrorTypeABORTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic:                                &gcsRequestCountErrorTypeABORTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic:                               &gcsRequestCountErrorTypeABORTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic:                             &gcsRequestCountErrorTypeABORTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic:                        &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic:                     &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic:                         &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic:       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic:            &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic:                     &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic:                 &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic:                          &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic:                        &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic:                         &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic:            &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic:            &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic:                          &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic:                         &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic:                       &gcsRequestCountErrorTypeALREADYEXISTSGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic:                  &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic:               &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic:                   &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic: &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic:      &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic:               &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic:           &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic:                    &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic:                  &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic:                   &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic:      &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic:      &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic:                    &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic:                   &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic:                 &gcsRequestCountErrorTypeAUTHENTICATIONERRORGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic:                            &gcsRequestCountErrorTypeCANCELLEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic:                         &gcsRequestCountErrorTypeCANCELLEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic:                             &gcsRequestCountErrorTypeCANCELLEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic:           &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic:                &gcsRequestCountErrorTypeCANCELLEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic:                         &gcsRequestCountErrorTypeCANCELLEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic:                     &gcsRequestCountErrorTypeCANCELLEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic:                              &gcsRequestCountErrorTypeCANCELLEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic:                            &gcsRequestCountErrorTypeCANCELLEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic:                             &gcsRequestCountErrorTypeCANCELLEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic:                &gcsRequestCountErrorTypeCANCELLEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic:                &gcsRequestCountErrorTypeCANCELLEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic:                              &gcsRequestCountErrorTypeCANCELLEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic:                             &gcsRequestCountErrorTypeCANCELLEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic:                           &gcsRequestCountErrorTypeCANCELLEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic:                     &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic:                  &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic:                      &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic:    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic:         &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic:                  &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic:              &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic:                       &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic:                     &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic:                      &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic:         &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic:         &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic:                       &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic:                      &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic:                    &gcsRequestCountErrorTypeCHECKSUMMISMATCHGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic:                      &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic:                   &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic:                       &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic:     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic:          &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic:                   &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic:               &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic:                        &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic:                      &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic:                       &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic:          &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic:          &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic:                        &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic:                       &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic:                     &gcsRequestCountErrorTypeCONNECTIONERRORGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic:                             &gcsRequestCountErrorTypeDATALOSSGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic:                          &gcsRequestCountErrorTypeDATALOSSGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic:                              &gcsRequestCountErrorTypeDATALOSSGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic:            &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic:                 &gcsRequestCountErrorTypeDATALOSSGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic:                          &gcsRequestCountErrorTypeDATALOSSGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic:                      &gcsRequestCountErrorTypeDATALOSSGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic:                               &gcsRequestCountErrorTypeDATALOSSGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic:                             &gcsRequestCountErrorTypeDATALOSSGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic:                              &gcsRequestCountErrorTypeDATALOSSGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic:                 &gcsRequestCountErrorTypeDATALOSSGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic:                 &gcsRequestCountErrorTypeDATALOSSGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic:                               &gcsRequestCountErrorTypeDATALOSSGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic:                              &gcsRequestCountErrorTypeDATALOSSGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic:                            &gcsRequestCountErrorTypeDATALOSSGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic:                     &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic:                  &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic:                      &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic:    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic:         &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic:                  &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic:              &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic:                       &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic:                     &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic:                      &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic:         &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic:         &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic:                       &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic:                      &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic:                    &gcsRequestCountErrorTypeDEADLINEEXCEEDEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic:                           &gcsRequestCountErrorTypeDNSFAILUREGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic:                        &gcsRequestCountErrorTypeDNSFAILUREGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic:                            &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic:          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic:               &gcsRequestCountErrorTypeDNSFAILUREGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic:                        &gcsRequestCountErrorTypeDNSFAILUREGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic:                    &gcsRequestCountErrorTypeDNSFAILUREGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic:                             &gcsRequestCountErrorTypeDNSFAILUREGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic:                           &gcsRequestCountErrorTypeDNSFAILUREGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic:                            &gcsRequestCountErrorTypeDNSFAILUREGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic:               &gcsRequestCountErrorTypeDNSFAILUREGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic:               &gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic:                             &gcsRequestCountErrorTypeDNSFAILUREGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic:                            &gcsRequestCountErrorTypeDNSFAILUREGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic:                          &gcsRequestCountErrorTypeDNSFAILUREGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic:                   &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic:                &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic:                    &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic:  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic:       &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic:                &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic:            &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic:                     &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic:                   &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic:                    &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic:       &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic:       &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic:                     &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic:                    &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic:                  &gcsRequestCountErrorTypeFAILEDPRECONDITIONGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic:                             &gcsRequestCountErrorTypeINTERNALGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic:                          &gcsRequestCountErrorTypeINTERNALGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic:                              &gcsRequestCountErrorTypeINTERNALGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic:            &gcsRequestCountErrorTypeINTERNALGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic:                 &gcsRequestCountErrorTypeINTERNALGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic:                          &gcsRequestCountErrorTypeINTERNALGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic:                      &gcsRequestCountErrorTypeINTERNALGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic:                               &gcsRequestCountErrorTypeINTERNALGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic:                             &gcsRequestCountErrorTypeINTERNALGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic:                              &gcsRequestCountErrorTypeINTERNALGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic:                 &gcsRequestCountErrorTypeINTERNALGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic:                 &gcsRequestCountErrorTypeINTERNALGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic:                               &gcsRequestCountErrorTypeINTERNALGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic:                              &gcsRequestCountErrorTypeINTERNALGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic:                            &gcsRequestCountErrorTypeINTERNALGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic:                      &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic:                   &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic:                       &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic:     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic:          &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic:                   &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic:               &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic:                        &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic:                      &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic:                       &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic:          &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic:          &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic:                        &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic:                       &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic:                     &gcsRequestCountErrorTypeINVALIDARGUMENTGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic:                             &gcsRequestCountErrorTypeNOTFOUNDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic:                          &gcsRequestCountErrorTypeNOTFOUNDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic:                              &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic:            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic:                 &gcsRequestCountErrorTypeNOTFOUNDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic:                          &gcsRequestCountErrorTypeNOTFOUNDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic:                      &gcsRequestCountErrorTypeNOTFOUNDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic:                               &gcsRequestCountErrorTypeNOTFOUNDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic:                             &gcsRequestCountErrorTypeNOTFOUNDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic:                              &gcsRequestCountErrorTypeNOTFOUNDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic:                 &gcsRequestCountErrorTypeNOTFOUNDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic:                 &gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic:                               &gcsRequestCountErrorTypeNOTFOUNDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic:                              &gcsRequestCountErrorTypeNOTFOUNDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic:                            &gcsRequestCountErrorTypeNOTFOUNDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic:                                   &gcsRequestCountErrorTypeOKGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic:                                &gcsRequestCountErrorTypeOKGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic:                                    &gcsRequestCountErrorTypeOKGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic:                  &gcsRequestCountErrorTypeOKGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic:                       &gcsRequestCountErrorTypeOKGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic:                                &gcsRequestCountErrorTypeOKGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic:                            &gcsRequestCountErrorTypeOKGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic:                                     &gcsRequestCountErrorTypeOKGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic:                                   &gcsRequestCountErrorTypeOKGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic:                                    &gcsRequestCountErrorTypeOKGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic:                       &gcsRequestCountErrorTypeOKGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic:                       &gcsRequestCountErrorTypeOKGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic:                                     &gcsRequestCountErrorTypeOKGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic:                                    &gcsRequestCountErrorTypeOKGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic:                                  &gcsRequestCountErrorTypeOKGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic:                           &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic:                        &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic:                            &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic:          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic:               &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic:                        &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic:                    &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic:                             &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic:                           &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic:                            &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic:               &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic:               &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic:                             &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic:                            &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic:                          &gcsRequestCountErrorTypeOUTOFRANGEGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic:                     &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic:                  &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic:                      &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic:    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic:         &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic:                  &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic:              &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic:                       &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic:                     &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic:                      &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic:         &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic:         &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic:                       &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic:                      &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic:                    &gcsRequestCountErrorTypePERMISSIONDENIEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic:                    &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic:                 &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic:                     &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic:   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic:        &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic:                 &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic:             &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic:                      &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic:                    &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic:                     &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic:        &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic:        &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic:                      &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic:                     &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic:                   &gcsRequestCountErrorTypeRESOURCEEXHAUSTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic:                              &gcsRequestCountErrorTypeTIMEOUTGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic:                           &gcsRequestCountErrorTypeTIMEOUTGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic:                               &gcsRequestCountErrorTypeTIMEOUTGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic:             &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic:                  &gcsRequestCountErrorTypeTIMEOUTGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic:                           &gcsRequestCountErrorTypeTIMEOUTGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic:                       &gcsRequestCountErrorTypeTIMEOUTGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic:                                &gcsRequestCountErrorTypeTIMEOUTGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic:                              &gcsRequestCountErrorTypeTIMEOUTGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic:                               &gcsRequestCountErrorTypeTIMEOUTGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic:                  &gcsRequestCountErrorTypeTIMEOUTGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic:                  &gcsRequestCountErrorTypeTIMEOUTGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic:                                &gcsRequestCountErrorTypeTIMEOUTGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic:                               &gcsRequestCountErrorTypeTIMEOUTGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic:                             &gcsRequestCountErrorTypeTIMEOUTGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic:                           &gcsRequestCountErrorTypeTLSFAILUREGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic:                        &gcsRequestCountErrorTypeTLSFAILUREGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic:                            &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic:          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic:               &gcsRequestCountErrorTypeTLSFAILUREGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic:                        &gcsRequestCountErrorTypeTLSFAILUREGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic:                    &gcsRequestCountErrorTypeTLSFAILUREGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic:                             &gcsRequestCountErrorTypeTLSFAILUREGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic:                           &gcsRequestCountErrorTypeTLSFAILUREGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic:                            &gcsRequestCountErrorTypeTLSFAILUREGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic:               &gcsRequestCountErrorTypeTLSFAILUREGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic:               &gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic:                             &gcsRequestCountErrorTypeTLSFAILUREGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic:                            &gcsRequestCountErrorTypeTLSFAILUREGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic:                          &gcsRequestCountErrorTypeTLSFAILUREGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic:                      &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic:                   &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic:                       &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic:     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic:          &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic:                   &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic:               &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic:                        &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic:                      &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic:                       &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic:          &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic:          &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic:                        &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic:                       &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic:                     &gcsRequestCountErrorTypeUNAUTHENTICATEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic:                          &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic:                       &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic:                           &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic:         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic:              &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic:                       &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic:                   &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic:                            &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic:                          &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic:                           &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic:              &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic:              &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic:                            &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic:                           &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic:                         &gcsRequestCountErrorTypeUNAVAILABLEGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic:                        &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic:                     &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic:                         &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic:       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic:            &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic:                     &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic:                 &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic:                          &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic:                        &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic:                         &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic:            &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic:            &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic:                          &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic:                         &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic:                       &gcsRequestCountErrorTypeUNIMPLEMENTEDGcsMethodUpdateObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic:                              &gcsRequestCountErrorTypeUNKNOWNGcsMethodAbortUploadAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic:                           &gcsRequestCountErrorTypeUNKNOWNGcsMethodComposeObjectsAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic:                               &gcsRequestCountErrorTypeUNKNOWNGcsMethodCopyObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic:             &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateAppendableObjectWriterAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic:                  &gcsRequestCountErrorTypeUNKNOWNGcsMethodCreateObjectChunkWriterAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodDeleteObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic:                           &gcsRequestCountErrorTypeUNKNOWNGcsMethodFinalizeUploadAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic:                       &gcsRequestCountErrorTypeUNKNOWNGcsMethodFlushPendingWritesAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic:                                &gcsRequestCountErrorTypeUNKNOWNGcsMethodGetFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic:                              &gcsRequestCountErrorTypeUNKNOWNGcsMethodListObjectsAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic:                               &gcsRequestCountErrorTypeUNKNOWNGcsMethodMoveObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic:                  &gcsRequestCountErrorTypeUNKNOWNGcsMethodMultiRangeDownloaderAddAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic:                  &gcsRequestCountErrorTypeUNKNOWNGcsMethodNewMultiRangeDownloaderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic:                                &gcsRequestCountErrorTypeUNKNOWNGcsMethodNewReaderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodRenameFolderAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic:                               &gcsRequestCountErrorTypeUNKNOWNGcsMethodStatObjectAtomic,
		gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic:                             &gcsRequestCountErrorTypeUNKNOWNGcsMethodUpdateObjectAtomic,
		gcsRequestLatencies: gcsRequestLatencies,
		gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic:                                   &gcsRetryCountRetryErrorCategoryOTHERERRORSAtomic,
		gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic:                            &gcsRetryCountRetryErrorCategorySTALLEDREADREQUESTAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic:               &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic:            &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic:          &metadataCacheReadCountCacheHitTrueEntryStatusLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic:       &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic:    &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic:  &metadataCacheReadCountCacheHitTrueEntryStatusNegativeLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic:       &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic:    &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic:  &metadataCacheReadCountCacheHitTrueEntryStatusPositiveLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic:              &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic:           &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic:         &metadataCacheReadCountCacheHitFalseEntryStatusLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic:      &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic:   &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic: &metadataCacheReadCountCacheHitFalseEntryStatusNegativeLookupDetailTtlExpiredAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic:      &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic:   &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailNotFoundAtomic,
		metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic: &metadataCacheReadCountCacheHitFalseEntryStatusPositiveLookupDetailTtlExpiredAtomic,
		metadataCacheSizeEntryStatusNegativeAtomic:                                         &metadataCacheSizeEntryStatusNegativeAtomic,
		metadataCacheSizeEntryStatusPositiveAtomic:                                         &metadataCacheSizeEntryStatusPositiveAtomic,
		readBlockSizes:          readBlockSizes,
		testUpdownCounterAtomic: &testUpdownCounterAtomic,
		testUpdownCounterWithAttrsRequestTypeAttr1Atomic: &testUpdownCounterWithAttrsRequestTypeAttr1Atomic,
		testUpdownCounterWithAttrsRequestTypeAttr2Atomic: &testUpdownCounterWithAttrsRequestTypeAttr2Atomic,
	}, nil
}

func (o *otelMetrics) Close() {
	close(o.ch)
	o.wg.Wait()
}

func conditionallyObserve(obsrv metric.Int64Observer, counter *atomic.Int64, obsrvOptions ...metric.ObserveOption) {
	if val := counter.Load(); val > 0 {
		obsrv.Observe(val, obsrvOptions...)
	}
}

func observeUpDownCounter(obsrv metric.Int64Observer, counter *atomic.Int64, obsrvOptions ...metric.ObserveOption) {
	obsrv.Observe(counter.Load(), obsrvOptions...)
}

func updateUnrecognizedAttribute(newValue string) {
	unrecognizedAttr.CompareAndSwap("", newValue)
}

// StartSampledLogging starts a goroutine that logs unrecognized attributes periodically.
func startSampledLogging(ctx context.Context) {
	// Init the atomic.Value
	unrecognizedAttr.Store("")

	go func() {
		ticker := time.NewTicker(logInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				logUnrecognizedAttribute()
			}
		}
	}()
}

// logUnrecognizedAttribute retrieves and logs any unrecognized attributes.
func logUnrecognizedAttribute() {
	// Atomically load and reset the attribute name, then generate a log
	// if an unrecognized attribute was encountered.
	if currentAttr := unrecognizedAttr.Swap("").(string); currentAttr != "" {
		logger.Tracef("Attribute %s is not declared", currentAttr)
	}
}
