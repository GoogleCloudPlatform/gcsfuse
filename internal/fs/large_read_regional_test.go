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

package fs_test

import (
	"bytes"
	"context"
	"syscall"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/googlecloudplatform/gcsfuse/v4/tracing"
	"github.com/jacobsa/fuse/fuseops"
	"github.com/jacobsa/fuse/fuseutil"
	"github.com/jacobsa/timeutil"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupLargeRead(ctx context.Context, t *testing.T, bucketType gcs.BucketType, enableKernelReader bool, fileContent string) (fuseutil.FileSystem, *fuseops.ReadFileOp) {
	t.Helper()
	bucketName := "regional-bucket"
	switch {
	case bucketType.Zonal:
		bucketName = "zonal-bucket"
	case bucketType.RCU:
		bucketName = "rcu-bucket"
	}
	bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, bucketType)

	serverCfg := &fs.ServerConfig{
		NewConfig: &cfg.Config{
			Write: cfg.WriteConfig{
				GlobalMaxBlocks: 1,
			},
			Mrd: cfg.MrdConfig{
				PoolSize: 1,
			},
			FileSystem: cfg.FileSystemConfig{
				EnableKernelReader: enableKernelReader,
			},
		},
		CacheClock: &timeutil.SimulatedClock{},
		BucketName: bucketName,
		BucketManager: &fakeBucketManager{
			buckets: map[string]gcs.Bucket{
				bucketName: bucket,
			},
		},
		SequentialReadSizeMb: 200,
		TraceHandle:          tracing.NewOTELTracer(),
		MetricHandle:         metrics.NewNoopMetrics(),
	}

	server, err := fs.NewFileSystem(ctx, serverCfg)
	require.NoError(t, err)

	fileName := "large-file"
	createWithContents(ctx, t, bucket, fileName, fileContent)
	lookUpOp := &fuseops.LookUpInodeOp{
		Parent: fuseops.RootInodeID,
		Name:   fileName,
	}
	err = server.LookUpInode(ctx, lookUpOp)
	require.NoError(t, err)

	openOp := &fuseops.OpenFileOp{
		Inode: lookUpOp.Entry.Child,
	}
	err = server.OpenFile(ctx, openOp)
	require.NoError(t, err)

	readOp := &fuseops.ReadFileOp{
		Inode:  lookUpOp.Entry.Child,
		Handle: openOp.Handle,
		Offset: 0,
		Size:   int64(len(fileContent)),
		Dst:    nil,
	}

	return server, readOp
}

func TestLargeReadRegional_Success(t *testing.T) {
	// Arrange
	ctx := context.Background()
	fileContent := "regional bucket content for vectored read verification."
	server, readOp := setupLargeRead(ctx, t, gcs.BucketType{}, true, fileContent)

	// Act
	err := server.ReadFile(ctx, readOp)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, len(fileContent), readOp.BytesRead)
	require.Len(t, readOp.Data, 1)
	assert.Equal(t, []byte(fileContent), readOp.Data[0])
	if readOp.Callback != nil {
		readOp.Callback()
	}
}

func TestLargeReadRCU_Success(t *testing.T) {
	multiMiBContent := bytes.Repeat([]byte("rcu-vectored-read-payload-012345"), (2*util.MiB+512*util.KiB)/32)
	testCases := []struct {
		name           string
		bucketType     gcs.BucketType
		content        string
		expectedChunks int
	}{
		{
			name:           "flat_rcu_small",
			bucketType:     gcs.BucketType{RCU: true, Hierarchical: false},
			content:        "flat rcu bucket content for vectored read verification.",
			expectedChunks: 1,
		},
		{
			name:           "hns_rcu_small",
			bucketType:     gcs.BucketType{RCU: true, Hierarchical: true},
			content:        "hns rcu bucket content for vectored read verification.",
			expectedChunks: 1,
		},
		{
			name:           "hns_rcu_multi_mib",
			bucketType:     gcs.BucketType{RCU: true, Hierarchical: true},
			content:        string(multiMiBContent),
			expectedChunks: 3, // 2.5 MiB across 1 MiB pooled buffers
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			server, readOp := setupLargeRead(ctx, t, tc.bucketType, true, tc.content)

			err := server.ReadFile(ctx, readOp)

			require.NoError(t, err)
			assert.Equal(t, len(tc.content), readOp.BytesRead)
			require.Len(t, readOp.Data, tc.expectedChunks)
			assert.Equal(t, []byte(tc.content), bytes.Join(readOp.Data, nil))
			require.NotNil(t, readOp.Callback)
			readOp.Callback()
		})
	}
}

func TestLargeReadRCU_NotSupportedWhenKernelReaderDisabled(t *testing.T) {
	ctx := context.Background()
	server, readOp := setupLargeRead(ctx, t, gcs.BucketType{RCU: true, Hierarchical: true}, false, "rcu bucket content.")

	err := server.ReadFile(ctx, readOp)

	assert.ErrorIs(t, err, syscall.ENOTSUP)
}

func TestLargeReadRegional_NotSupportedForZonal(t *testing.T) {
	// Arrange
	ctx := context.Background()
	server, readOp := setupLargeRead(ctx, t, gcs.BucketType{Zonal: true, Hierarchical: false}, true, "zonal bucket content.")

	// Act
	err := server.ReadFile(ctx, readOp)

	// Assert
	assert.ErrorIs(t, err, syscall.ENOTSUP)
}

func TestLargeReadRegional_NotSupportedWhenKernelReaderDisabled(t *testing.T) {
	// Arrange
	ctx := context.Background()
	server, readOp := setupLargeRead(ctx, t, gcs.BucketType{}, false, "regional bucket content.")

	// Act
	err := server.ReadFile(ctx, readOp)

	// Assert
	assert.ErrorIs(t, err, syscall.ENOTSUP)
}

func TestNewFileSystem_FuseMaxRequestSizeKbNotSupportedForZonal(t *testing.T) {
	// Arrange
	ctx := context.Background()
	bucketName := "zonal-bucket"
	bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, gcs.BucketType{Zonal: true, Hierarchical: false})
	v := viper.New()
	v.Set("file-system.fuse-max-request-size-kb", 16384)
	serverCfg := &fs.ServerConfig{
		NewConfig: &cfg.Config{
			FileSystem: cfg.FileSystemConfig{
				FuseMaxRequestSizeKb: 16384,
			},
		},
		ViperConfig: v,
		CacheClock:  &timeutil.SimulatedClock{},
		BucketName:  bucketName,
		BucketManager: &fakeBucketManager{
			buckets: map[string]gcs.Bucket{
				bucketName: bucket,
			},
		},
		SequentialReadSizeMb: 200,
		TraceHandle:          tracing.NewOTELTracer(),
		MetricHandle:         metrics.NewNoopMetrics(),
	}

	// Act
	_, err := fs.NewFileSystem(ctx, serverCfg)

	// Assert
	assert.ErrorContains(t, err, "fuse-max-request-size-kb flag is not supported for zonal buckets")
}

func TestNewFileSystem_FuseMaxRequestSizeKbNotSetAllowedForZonal(t *testing.T) {
	// Arrange
	ctx := context.Background()
	bucketName := "zonal-bucket"
	bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, gcs.BucketType{Zonal: true, Hierarchical: false})
	serverCfg := &fs.ServerConfig{
		NewConfig: &cfg.Config{
			FileSystem: cfg.FileSystemConfig{
				FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
			},
		},
		ViperConfig: viper.New(),
		CacheClock:  &timeutil.SimulatedClock{},
		BucketName:  bucketName,
		BucketManager: &fakeBucketManager{
			buckets: map[string]gcs.Bucket{
				bucketName: bucket,
			},
		},
		SequentialReadSizeMb: 200,
		TraceHandle:          tracing.NewOTELTracer(),
		MetricHandle:         metrics.NewNoopMetrics(),
	}

	// Act
	_, err := fs.NewFileSystem(ctx, serverCfg)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()), serverCfg.NewConfig.FileSystem.FuseMaxRequestSizeKb)
}

func TestNewFileSystem_FuseMaxRequestSizeKbSupportedForRCU(t *testing.T) {
	testCases := []struct {
		name              string
		bucketType        gcs.BucketType
		explicitSizeKb    int64
		expectedSizeKb    int64
		expectedReadAhead int64
	}{
		{
			name:              "flat_rcu_default_optimized_to_16mib",
			bucketType:        gcs.BucketType{RCU: true, Hierarchical: false},
			expectedSizeKb:    int64(cfg.BucketTypeRCU.DefaultFuseMaxRequestSizeKb()),
			expectedReadAhead: int64(cfg.BucketTypeRCU.DefaultMaxReadAheadKb()),
		},
		{
			name:              "hns_rcu_default_optimized_to_16mib",
			bucketType:        gcs.BucketType{RCU: true, Hierarchical: true},
			expectedSizeKb:    int64(cfg.BucketTypeRCU.DefaultFuseMaxRequestSizeKb()),
			expectedReadAhead: int64(cfg.BucketTypeRCU.DefaultMaxReadAheadKb()),
		},
		{
			name:              "flat_rcu_explicit_16mib",
			bucketType:        gcs.BucketType{RCU: true, Hierarchical: false},
			explicitSizeKb:    16384,
			expectedSizeKb:    16384,
			expectedReadAhead: int64(cfg.BucketTypeRCU.DefaultMaxReadAheadKb()),
		},
		{
			name:              "hns_rcu_explicit_128mib_adjusts_readahead",
			bucketType:        gcs.BucketType{RCU: true, Hierarchical: true},
			explicitSizeKb:    131072,
			expectedSizeKb:    131072,
			expectedReadAhead: 131072,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			bucketName := "rcu-bucket"
			bucket := fake.NewFakeBucket(timeutil.RealClock(), bucketName, tc.bucketType)
			v := viper.New()
			initialSizeKb := int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb())
			if tc.explicitSizeKb > 0 {
				v.Set("file-system.fuse-max-request-size-kb", tc.explicitSizeKb)
				initialSizeKb = tc.explicitSizeKb
			}
			serverCfg := &fs.ServerConfig{
				NewConfig: &cfg.Config{
					FileSystem: cfg.FileSystemConfig{
						FuseMaxRequestSizeKb: initialSizeKb,
					},
				},
				ViperConfig: v,
				CacheClock:  &timeutil.SimulatedClock{},
				BucketName:  bucketName,
				BucketManager: &fakeBucketManager{
					buckets: map[string]gcs.Bucket{
						bucketName: bucket,
					},
				},
				SequentialReadSizeMb: 200,
				TraceHandle:          tracing.NewOTELTracer(),
				MetricHandle:         metrics.NewNoopMetrics(),
			}

			_, err := fs.NewFileSystem(ctx, serverCfg)

			require.NoError(t, err)
			assert.True(t, serverCfg.NewConfig.FileSystem.EnableKernelReader)
			assert.Equal(t, tc.expectedSizeKb, serverCfg.NewConfig.FileSystem.FuseMaxRequestSizeKb)
			assert.Equal(t, tc.expectedReadAhead, serverCfg.NewConfig.FileSystem.MaxReadAheadKb)
		})
	}
}
