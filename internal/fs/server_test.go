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
	"fmt"
	"sync"
	"syscall"
	"testing"
	"time"

	newcfg "github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/gcsx"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ctxCheckingBucket wraps a gcs.Bucket and returns ctx.Err() on StatObject when
// the incoming context is canceled, allowing tests to verify whether
// WithIgnoreInterrupts is wired in NewServer.
type ctxCheckingBucket struct {
	gcs.Bucket
}

func (b *ctxCheckingBucket) StatObject(ctx context.Context, req *gcs.StatObjectRequest) (*gcs.MinObject, *gcs.ExtendedObjectAttributes, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	return b.Bucket.StatObject(ctx, req)
}

type serverTestBucketManager struct {
	buckets map[string]gcs.Bucket
}

func (bm *serverTestBucketManager) ShutDown() {}

func (bm *serverTestBucketManager) SetUpBucket(
	_ context.Context,
	name string,
	_ bool,
	_ metrics.MetricHandle) (gcsx.SyncerBucket, error) {
	bucket, ok := bm.buckets[name]
	if !ok {
		return gcsx.SyncerBucket{}, fmt.Errorf("bucket %q does not exist", name)
	}
	return gcsx.NewSyncerBucket(0, 0, 0, "", gcsx.NewContentTypeBucket(bucket), false), nil
}

func newTestServerConfig(t *testing.T, ignoreInterrupts bool) (*ServerConfig, gcs.Bucket) {
	t.Helper()
	const bucketName = "test-bucket"
	clock := &timeutil.SimulatedClock{}
	baseBucket := fake.NewFakeBucket(clock, bucketName, gcs.BucketType{})
	bucket := &ctxCheckingBucket{Bucket: baseBucket}
	return &ServerConfig{
		NewConfig: &newcfg.Config{
			FileSystem: newcfg.FileSystemConfig{
				IgnoreInterrupts: ignoreInterrupts,
			},
		},
		CacheClock:    clock,
		BucketName:    bucketName,
		BucketManager: &serverTestBucketManager{buckets: map[string]gcs.Bucket{bucketName: bucket}},
		MetricHandle:  metrics.NewNoopMetrics(),
		TraceHandle:   tracing.NewNoopTracer(),
	}, baseBucket
}

func TestNewServer_IgnoreInterrupts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		ignoreInterrupts bool
	}{
		{name: "enabled", ignoreInterrupts: true},
		{name: "disabled", ignoreInterrupts: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			serverCfg, _ := newTestServerConfig(t, tc.ignoreInterrupts)

			server, err := NewServer(context.Background(), serverCfg)

			require.NoError(t, err)
			assert.NotNil(t, server)
		})
	}
}

func TestNewWrappedFileSystem_IgnoreInterrupts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		ignoreInterrupts bool
		wantErr          error
	}{
		{name: "enabled detaches canceled context", ignoreInterrupts: true, wantErr: nil},
		{name: "disabled propagates cancellation as EINTR", ignoreInterrupts: false, wantErr: syscall.EINTR},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			serverCfg, baseBucket := newTestServerConfig(t, tc.ignoreInterrupts)
			_, err := storageutil.CreateObject(ctx, baseBucket, "file.txt", []byte("hello"))
			require.NoError(t, err)

			fs, err := newWrappedFileSystem(ctx, serverCfg)
			require.NoError(t, err)

			canceledCtx, cancel := context.WithCancel(ctx)
			cancel()

			err = fs.LookUpInode(canceledCtx, &fuseops.LookUpInodeOp{
				Parent: fuseops.RootInodeID,
				Name:   "file.txt",
			})

			if tc.wantErr == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

// stallingFinalizeBucket wraps a gcs.Bucket so FinalizeUpload blocks until
// either the writer's context is canceled or release is closed.
type stallingFinalizeBucket struct {
	gcs.Bucket
	mu              sync.Mutex
	writerCtx       context.Context
	finalizeStarted chan struct{}
	release         chan struct{}
}

func (b *stallingFinalizeBucket) CreateObjectChunkWriter(
	ctx context.Context,
	req *gcs.CreateObjectRequest,
	chunkSize int,
	callBack func(bytesUploadedSoFar int64),
) (gcs.Writer, error) {
	b.mu.Lock()
	b.writerCtx = ctx
	b.mu.Unlock()
	return b.Bucket.CreateObjectChunkWriter(ctx, req, chunkSize, callBack)
}

func (b *stallingFinalizeBucket) FinalizeUpload(ctx context.Context, w gcs.Writer) (*gcs.MinObject, error) {
	b.mu.Lock()
	writerCtx := b.writerCtx
	b.mu.Unlock()
	close(b.finalizeStarted)
	select {
	case <-writerCtx.Done():
		return nil, writerCtx.Err()
	case <-b.release:
		return b.Bucket.FinalizeUpload(ctx, w)
	}
}

func TestNewWrappedFileSystem_StreamingWritesFlushInterrupt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		ignoreInterrupts bool
		wantErr          error
	}{
		{name: "ignore-interrupts false aborts stalled FlushFile with EINTR", ignoreInterrupts: false, wantErr: syscall.EINTR},
		{name: "ignore-interrupts true ignores FlushFile cancel and completes", ignoreInterrupts: true, wantErr: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			const bucketName = "test-bucket"
			clock := &timeutil.SimulatedClock{}
			baseBucket := fake.NewFakeBucket(clock, bucketName, gcs.BucketType{})
			stallingBucket := &stallingFinalizeBucket{
				Bucket:          baseBucket,
				finalizeStarted: make(chan struct{}),
				release:         make(chan struct{}),
			}
			serverCfg := &ServerConfig{
				NewConfig: &newcfg.Config{
					FileSystem: newcfg.FileSystemConfig{
						IgnoreInterrupts: tc.ignoreInterrupts,
					},
					Write: newcfg.WriteConfig{
						BlockSizeMb:           1,
						EnableStreamingWrites: true,
						GlobalMaxBlocks:       5,
						MaxBlocksPerFile:      5,
					},
				},
				CacheClock:    clock,
				BucketName:    bucketName,
				BucketManager: &serverTestBucketManager{buckets: map[string]gcs.Bucket{bucketName: stallingBucket}},
				MetricHandle:  metrics.NewNoopMetrics(),
				TraceHandle:   tracing.NewNoopTracer(),
			}

			fs, err := newWrappedFileSystem(context.Background(), serverCfg)
			require.NoError(t, err)

			createOp := &fuseops.CreateFileOp{
				Parent: fuseops.RootInodeID,
				Name:   "streaming.txt",
				Mode:   0644,
			}
			require.NoError(t, fs.CreateFile(context.Background(), createOp))

			// Simulate FUSE canceling WriteFile's context once the call returns.
			writeCtx, cancelWrite := context.WithCancel(context.Background())
			require.NoError(t, fs.WriteFile(writeCtx, &fuseops.WriteFileOp{
				Inode:  createOp.Entry.Child,
				Handle: createOp.Handle,
				Offset: 0,
				Data:   []byte("hello streaming writes"),
			}))
			cancelWrite()

			flushCtx, cancelFlush := context.WithCancel(context.Background())
			errCh := make(chan error, 1)
			go func() {
				errCh <- fs.FlushFile(flushCtx, &fuseops.FlushFileOp{
					Inode:  createOp.Entry.Child,
					Handle: createOp.Handle,
				})
			}()

			<-stallingBucket.finalizeStarted
			cancelFlush()

			if tc.ignoreInterrupts {
				select {
				case err := <-errCh:
					t.Fatalf("FlushFile returned unexpectedly while ignore-interrupts=true: %v", err)
				case <-time.After(50 * time.Millisecond):
				}
				close(stallingBucket.release)
			}

			select {
			case err := <-errCh:
				if tc.wantErr == nil {
					assert.NoError(t, err)
				} else {
					assert.ErrorIs(t, err, tc.wantErr)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("FlushFile did not complete after context cancellation")
			}
		})
	}
}
