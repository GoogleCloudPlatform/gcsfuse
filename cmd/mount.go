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

package cmd

import (
	"fmt"
	"os"
	"time"

	"context"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/kernelparams"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/mount"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/spf13/viper"

	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/perms"
	"github.com/jacobsa/fuse"
	"github.com/jacobsa/fuse/fsutil"
	"github.com/jacobsa/timeutil"
)

// Mount the file system based on the supplied arguments, returning a
// fuse.MountedFileSystem that can be joined to wait for unmounting.
func mountWithStorageHandle(
	ctx context.Context,
	bucketName string,
	mountPoint string,
	newConfig *cfg.Config,
	storageHandle storage.StorageHandle,
	metricHandle metrics.MetricHandle,
	traceHandle tracing.TraceHandle,
	viperConfig *viper.Viper) (mfs *fuse.MountedFileSystem, err error) {

	// Sanity check: make sure the temporary directory exists and is writable
	// currently. This gives a better user experience than harder to debug EIO
	// errors when reading files in the future.
	if newConfig.FileSystem.TempDir != "" {
		logger.Infof("Creating a temporary directory at %q\n", newConfig.FileSystem.TempDir)
		var f *os.File
		f, err = fsutil.AnonymousFile(string(newConfig.FileSystem.TempDir))
		f.Close()

		if err != nil {
			err = fmt.Errorf(
				"error writing to temporary directory (%q); are you sure it exists "+
					"with the correct permissions",
				err.Error())
			return
		}
	}

	// Find the current process's UID and GID. If it was invoked as root and the
	// user hasn't explicitly overridden --uid, everything is going to be owned
	// by root. This is probably not what the user wants, so print a warning.
	uid, gid, err := perms.MyUserAndGroup()
	if err != nil {
		err = fmt.Errorf("MyUserAndGroup: %w", err)
		return
	}

	if uid == 0 && newConfig.FileSystem.Uid < 0 {
		fmt.Fprintln(os.Stdout, `
WARNING: gcsfuse invoked as root. This will cause all files to be owned by
root. If this is not what you intended, invoke gcsfuse as the user that will
be interacting with the file system.`)
	}

	// Choose UID and GID.
	if newConfig.FileSystem.Uid >= 0 {
		uid = uint32(newConfig.FileSystem.Uid)
	}

	if newConfig.FileSystem.Gid >= 0 {
		gid = uint32(newConfig.FileSystem.Gid)
	}

	parsedOptions, isReadOnly := parseFuseOptions(newConfig.FileSystem.FuseOptions)
	bucketCfg := gcsx.BucketConfig{
		IsReadOnly:                         isReadOnly,
		BillingProject:                     newConfig.GcsConnection.BillingProject,
		OnlyDir:                            newConfig.OnlyDir,
		EgressBandwidthLimitBytesPerSecond: newConfig.GcsConnection.LimitBytesPerSec,
		OpRateLimitHz:                      newConfig.GcsConnection.LimitOpsPerSec,
		StatCacheMaxSizeMB:                 uint64(newConfig.MetadataCache.StatCacheMaxSizeMb),
		StatCacheTTL:                       time.Duration(newConfig.MetadataCache.TtlSecs) * time.Second,
		NegativeStatCacheTTL:               time.Duration(newConfig.MetadataCache.NegativeTtlSecs) * time.Second,
		EnableMonitoring:                   cfg.IsMetricsEnabled(&newConfig.Metrics),
		LogSeverity:                        newConfig.Logging.Severity,
		AppendThreshold:                    1 << 21, // 2 MiB, a total guess.
		ChunkRetryDeadlineSecs:             newConfig.GcsRetries.ChunkRetryDeadlineSecs,
		ChunkTransferTimeoutSecs:           newConfig.GcsRetries.ChunkTransferTimeoutSecs,
		TmpObjectPrefix:                    ".gcsfuse_tmp/",
		DummyIOCfg:                         newConfig.DummyIo,
		IsTypeCacheDeprecated:              newConfig.EnableTypeCacheDeprecation,
		ImplicitDir:                        newConfig.ImplicitDirs,
		EnableEmptyManagedFolders:          newConfig.List.EnableEmptyManagedFolders,
		RapidWrite:                         newConfig.Write.RapidWrite,
	}
	bm := gcsx.NewBucketManager(bucketCfg, storageHandle, metricHandle)

	// Create a file system server.
	serverCfg := &fs.ServerConfig{
		CacheClock:                 timeutil.RealClock(),
		BucketManager:              bm,
		BucketName:                 bucketName,
		LocalFileCache:             false,
		TempDir:                    string(newConfig.FileSystem.TempDir),
		ImplicitDirectories:        newConfig.ImplicitDirs,
		InodeAttributeCacheTTL:     time.Duration(newConfig.MetadataCache.TtlSecs) * time.Second,
		DirTypeCacheTTL:            time.Duration(newConfig.MetadataCache.TtlSecs) * time.Second,
		Uid:                        uid,
		Gid:                        gid,
		FilePerms:                  os.FileMode(newConfig.FileSystem.FileMode),
		DirPerms:                   os.FileMode(newConfig.FileSystem.DirMode),
		RenameDirLimit:             newConfig.FileSystem.RenameDirLimit,
		SequentialReadSizeMb:       int32(newConfig.GcsConnection.SequentialReadSizeMb),
		EnableNonexistentTypeCache: newConfig.MetadataCache.EnableNonexistentTypeCache,
		NewConfig:                  newConfig,
		ViperConfig:                viperConfig,
		MetricHandle:               metricHandle,
		TraceHandle:                traceHandle,
	}
	if serverCfg.NewConfig.FileSystem.ExperimentalEnableDentryCache {
		serverCfg.Notifier = fuse.NewNotifier()
	}

	logger.Infof("Creating a new server...\n")
	server, err := fs.NewServer(ctx, serverCfg)
	if err != nil {
		err = fmt.Errorf("fs.NewServer: %w", err)
		return
	}

	// The mount sequence's GCS calls (e.g. GetStorageLayout during bucket
	// setup in fs.NewServer) are done. Switch credential-fetch retries from the
	// mount policy to the bounded serving policy before fuse.Mount starts
	// serving FUSE ops; a token retry loop started by an early op would
	// otherwise keep the (possibly unlimited) mount policy.
	if storageHandle != nil {
		storageHandle.MarkMountComplete()
	}

	fsName := fsName(bucketName)

	// Apply pre mount kernel settings in non-GKE environments for non dynamic mounts when kernel reader is enabled.
	if !isDynamicMount(bucketName) && !cfg.IsGKEEnvironment(mountPoint) && newConfig.FileSystem.EnableKernelReader {
		maxPages := cfg.MaxPagesForRequestSizeKb(int(newConfig.FileSystem.FuseMaxRequestSizeKb))
		kernelparamsManager := kernelparams.NewKernelParamsManager()
		if kernelparams.ShouldUpdateMaxPagesLimit(maxPages) {
			kernelparamsManager.SetMaxPagesLimit(maxPages)
			kernelparamsManager.ApplyNonGKE(mountPoint)
		}
	}

	// Mount the file system.
	logger.Infof("Mounting file system %q...", fsName)

	mountCfg := getFuseMountConfig(fsName, newConfig, parsedOptions)
	mfs, err = fuse.Mount(mountPoint, server, mountCfg)
	if err != nil {
		err = fmt.Errorf("mount: %w", err)
		return
	}

	return
}

// parseFuseOptions handles repeated and comma-separated -o options.
func parseFuseOptions(options []string) (map[string]string, bool) {
	parsed := make(map[string]string)
	for _, o := range options {
		mount.ParseOptions(parsed, o)
	}
	_, readOnly := parsed["ro"]
	return parsed, readOnly
}

func getFuseMountConfig(fsName string, newConfig *cfg.Config, parsedOptions map[string]string) *fuse.MountConfig {
	mountCfg := &fuse.MountConfig{
		FSName:     fsName,
		Subtype:    "gcsfuse",
		VolumeName: "gcsfuse",
		Options:    parsedOptions,
		// Allows parallel LookUpInode & ReadDir calls from Kernel's FUSE driver.
		// GCSFuse takes exclusive lock on directory inodes during ReadDir call,
		// hence there is no effect of parallelization of incoming ReadDir calls
		// from FUSE driver for user of GCSFuse. However, in case of LookUpInode
		// calls, GCSFuse takes read only lock during LookUpInode call which helps
		// users experience the performance gains. E.g. if a user workload tries to
		// access two files under same directory parallely, then the lookups also
		// happen parallely.
		EnableParallelDirOps: !(newConfig.FileSystem.DisableParallelDirops),
		// We disable write-back cache when streaming writes are enabled.
		DisableWritebackCaching: newConfig.Write.EnableStreamingWrites,
		// Enables ReadDirPlus, allowing the kernel to retrieve directory entries and their
		// attributes in a single operation.
		EnableReaddirplus: newConfig.FileSystem.ExperimentalEnableReaddirplus,
		// Enable async reads if enable-kernel-reader flag is set to true.
		EnableAsyncReads: newConfig.FileSystem.EnableKernelReader,
		// Set number of parallel readers doing the ReadOp operation from /dev/fuse.
		NumReaders: int(newConfig.FileSystem.FuseNumReaders),
	}

	mountCfg.MaxWrite = uint32(newConfig.FileSystem.FuseMaxWriteSizeKb * 1024)

	if newConfig.FileSystem.EnableKernelReader && newConfig.FileSystem.FuseMaxRequestSizeKb > 0 {
		// Ensure MaxWrite does not exceed the maximum request size when the kernel reader is enabled.
		// MaxPages is explicitly calculated to accommodate the request size for vectored reads.
		mountCfg.MaxWrite = min(mountCfg.MaxWrite, uint32(newConfig.FileSystem.FuseMaxRequestSizeKb*1024))
		mountCfg.MaxPages = uint16(cfg.MaxPagesForRequestSizeKb(int(newConfig.FileSystem.FuseMaxRequestSizeKb)))
	} else {
		// Fallback for the non-kernel reader path, where vectored reads are unsupported.
		// We restrict MaxPages by tying it to the MaxWrite limit.
		mountCfg.MaxPages = uint16(cfg.MaxPagesForRequestSizeKb(int(newConfig.FileSystem.FuseMaxWriteSizeKb)))
	}

	if newConfig.Logging.WireLog != "" {
		wireLog, err := os.Create(string(newConfig.Logging.WireLog))
		if err == nil {
			mountCfg.WireLogger = wireLog
		} else {
			logger.Errorf("Unable to create wire log: %v", err)
		}
	}

	// GCSFuse to Jacobsa Fuse Log Level mapping:
	// OFF           OFF
	// ERROR         ERROR
	// WARNING       ERROR
	// INFO          ERROR
	// DEBUG         ERROR
	// TRACE         TRACE
	if newConfig.Logging.Severity.Rank() <= cfg.ErrorLogSeverity.Rank() {
		mountCfg.ErrorLogger = logger.NewLegacyLogger(logger.LevelError, "fuse: ", fsName, newConfig.MountId)
	}
	if newConfig.Logging.Severity.Rank() <= cfg.TraceLogSeverity.Rank() {
		mountCfg.DebugLogger = logger.NewLegacyLogger(logger.LevelTrace, "fuse_debug: ", fsName, newConfig.MountId)
	}
	if newConfig.Logging.Severity.Rank() <= cfg.InfoLogSeverity.Rank() {
		mountCfg.InfoLogger = logger.NewLegacyLogger(logger.LevelInfo, "fuse_debug: ", fsName)
	}
	return mountCfg
}
