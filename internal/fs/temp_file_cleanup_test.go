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

package fs

import (
	"context"
	"syscall"
	"testing"
	"time"

	newcfg "github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/syncutil"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newStagedWriteTestFS(t *testing.T) (*fileSystem, gcs.Bucket) {
	t.Helper()
	syncutil.EnableInvariantChecking()
	const bucketName = "test-bucket"
	clock := &timeutil.SimulatedClock{}
	clock.SetTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	bucket := fake.NewFakeBucket(clock, bucketName, gcs.BucketType{})
	serverCfg := &ServerConfig{
		NewConfig: &newcfg.Config{
			Write: newcfg.WriteConfig{
				EnableStreamingWrites: false,
				CreateEmptyFile:       false,
			},
		},
		CacheClock:    clock,
		BucketName:    bucketName,
		BucketManager: &serverTestBucketManager{buckets: map[string]gcs.Bucket{bucketName: bucket}},
		MetricHandle:  metrics.NewNoopMetrics(),
		TraceHandle:   tracing.NewNoopTracer(),
		TempDir:       t.TempDir(),
	}
	rawFS, err := NewFileSystem(context.Background(), serverCfg)
	require.NoError(t, err)
	t.Cleanup(func() { rawFS.Destroy() })
	return rawFS.(*fileSystem), bucket
}

func TestReleaseFileHandle_LocalFileWriteError_UnlinksAndRemovesFromLocalFileInodes(t *testing.T) {
	ctx := context.Background()
	fSys, bucket := newStagedWriteTestFS(t)
	// Create a local file and stage valid data before injecting a write failure.
	createOp := &fuseops.CreateFileOp{
		Parent:    fuseops.RootInodeID,
		Name:      "local.txt",
		OpenFlags: syscall.O_RDWR | syscall.O_CREAT,
	}
	require.NoError(t, fSys.CreateFile(ctx, createOp))
	require.NoError(t, fSys.WriteFile(ctx, &fuseops.WriteFileOp{
		Inode:  createOp.Entry.Child,
		Handle: createOp.Handle,
		Offset: 0,
		Data:   []byte("hello"),
	}))
	// Trigger a staged write error (invalid negative offset) so FUSE_FLUSH is skipped.
	err := fSys.WriteFile(ctx, &fuseops.WriteFileOp{
		Inode:  createOp.Entry.Child,
		Handle: createOp.Handle,
		Offset: -1,
		Data:   []byte("fail"),
	})
	require.Error(t, err)

	// Release the handle without flushing.
	err = fSys.ReleaseFileHandle(ctx, &fuseops.ReleaseFileHandleOp{
		Handle: createOp.Handle,
	})

	require.NoError(t, err)
	// The broken local entry is removed from localFileInodes and hidden from lookups.
	assert.Empty(t, fSys.localFileInodes)
	lookupErr := fSys.LookUpInode(ctx, &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   "local.txt",
	})
	assert.ErrorIs(t, lookupErr, syscall.ENOENT)
	// SetMtime on the orphaned inode does not panic.
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	require.NoError(t, fSys.SetInodeAttributes(ctx, &fuseops.SetInodeAttributesOp{
		Inode: createOp.Entry.Child,
		Mtime: &now,
	}))
	// Recreating a file with the same name succeeds and flushes cleanly to GCS.
	recreateOp := &fuseops.CreateFileOp{
		Parent:    fuseops.RootInodeID,
		Name:      "local.txt",
		OpenFlags: syscall.O_RDWR | syscall.O_CREAT,
	}
	require.NoError(t, fSys.CreateFile(ctx, recreateOp))
	require.NoError(t, fSys.WriteFile(ctx, &fuseops.WriteFileOp{
		Inode:  recreateOp.Entry.Child,
		Handle: recreateOp.Handle,
		Offset: 0,
		Data:   []byte("fresh"),
	}))
	require.NoError(t, fSys.FlushFile(ctx, &fuseops.FlushFileOp{
		Inode:  recreateOp.Entry.Child,
		Handle: recreateOp.Handle,
	}))
	require.NoError(t, fSys.ReleaseFileHandle(ctx, &fuseops.ReleaseFileHandleOp{
		Handle: recreateOp.Handle,
	}))
	contents, err := storageutil.ReadObject(ctx, bucket, "local.txt")
	require.NoError(t, err)
	assert.Equal(t, "fresh", string(contents))
}

func TestReleaseFileHandle_UnlinkedLocalFile_DiscardsContentAndRemovesEntry(t *testing.T) {
	ctx := context.Background()
	fSys, _ := newStagedWriteTestFS(t)
	createOp := &fuseops.CreateFileOp{
		Parent:    fuseops.RootInodeID,
		Name:      "temp.txt",
		OpenFlags: syscall.O_RDWR | syscall.O_CREAT,
	}
	require.NoError(t, fSys.CreateFile(ctx, createOp))
	require.NoError(t, fSys.WriteFile(ctx, &fuseops.WriteFileOp{
		Inode:  createOp.Entry.Child,
		Handle: createOp.Handle,
		Offset: 0,
		Data:   []byte("ephemeral"),
	}))
	require.NoError(t, fSys.Unlink(ctx, &fuseops.UnlinkOp{
		Parent: fuseops.RootInodeID,
		Name:   "temp.txt",
	}))
	// FlushFile is a no-op for unlinked files and leaves f.content allocated.
	require.NoError(t, fSys.FlushFile(ctx, &fuseops.FlushFileOp{
		Inode:  createOp.Entry.Child,
		Handle: createOp.Handle,
	}))

	err := fSys.ReleaseFileHandle(ctx, &fuseops.ReleaseFileHandleOp{
		Handle: createOp.Handle,
	})

	require.NoError(t, err)
	assert.Empty(t, fSys.localFileInodes)
	lookupErr := fSys.LookUpInode(ctx, &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   "temp.txt",
	})
	assert.ErrorIs(t, lookupErr, syscall.ENOENT)
}
