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
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testMaxSupportedTTLInSeconds = math.MaxInt64 / int64(time.Second)

////////////////////
// Helpers
////////////////////

func createTempConfigFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "config.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f.Name()
}

////////////////////
// Tests
////////////////////

func TestDefaultMaxParallelDownloads(t *testing.T) {
	var actual *cfg.Config
	cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
		actual = mountInfo.config
		return nil
	})
	require.Nil(t, err)
	cmd.SetArgs(convertToPosixArgs([]string{"abc", "pqr"}, cmd))

	if assert.Nil(t, cmd.Execute()) {
		assert.LessOrEqual(t, int64(16), actual.FileCache.MaxParallelDownloads)
	}
}

func TestCobraArgsNumInRange(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectError bool
	}{
		{
			name:        "Too many args",
			args:        []string{"gcsfuse", "abc", "pqr", "xyz"},
			expectError: true,
		},
		{
			name:        "Too few args",
			args:        []string{"gcsfuse"},
			expectError: true,
		},
		{
			name:        "Two args is okay",
			args:        []string{"gcsfuse", "abc"},
			expectError: false,
		},
		{
			name:        "Three args is okay",
			args:        []string{"gcsfuse", "abc", "pqr"},
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := newRootCmd(func(*mountInfo, string, string) error { return nil })
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if tc.expectError {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}
		})
	}
}

func TestArgsParsing_MountPoint(t *testing.T) {
	wd, err := os.Getwd()
	require.Nil(t, err)
	hd, err := os.UserHomeDir()
	require.Nil(t, err)
	tests := []struct {
		name               string
		args               []string
		expectedBucket     string
		expectedMountpoint string
	}{
		{
			name:               "Both bucket and mountpoint specified.",
			args:               []string{"gcsfuse", "abc", "pqr"},
			expectedBucket:     "abc",
			expectedMountpoint: path.Join(wd, "pqr"),
		},
		{
			name:               "Only mountpoint specified",
			args:               []string{"gcsfuse", "pqr"},
			expectedBucket:     "",
			expectedMountpoint: path.Join(wd, "pqr"),
		},
		{
			name:               "Absolute path for mountpoint specified",
			args:               []string{"gcsfuse", "/pqr"},
			expectedBucket:     "",
			expectedMountpoint: "/pqr",
		},
		{
			name:               "Relative path from user's home specified as mountpoint",
			args:               []string{"gcsfuse", "~/pqr"},
			expectedBucket:     "",
			expectedMountpoint: path.Join(hd, "pqr"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var bucketName, mountPoint string
			cmd, err := newRootCmd(func(_ *mountInfo, b string, m string) error {
				bucketName = b
				mountPoint = m
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedBucket, bucketName)
				assert.Equal(t, tc.expectedMountpoint, mountPoint)
			}
		})
	}
}

func TestArgsParsing_MountOptions(t *testing.T) {
	tests := []struct {
		name                 string
		args                 []string
		expectedMountOptions []string
	}{
		{
			name:                 "Multiple mount options specified with multiple -o flags.",
			args:                 []string{"gcsfuse", "--o", "rw,nodev", "--o", "user=jacobsa,noauto", "abc", "pqr"},
			expectedMountOptions: []string{"rw", "nodev", "user=jacobsa", "noauto"},
		},
		{
			name:                 "Only one mount option specified.",
			args:                 []string{"gcsfuse", "--o", "rw", "abc", "pqr"},
			expectedMountOptions: []string{"rw"},
		},
		{
			name:                 "Multiple mount option specified with single flag.",
			args:                 []string{"gcsfuse", "--o", "rw,nodev", "abc", "pqr"},
			expectedMountOptions: []string{"rw", "nodev"},
		},
		{
			name:                 "Multiple mount options specified with single -o flags.",
			args:                 []string{"gcsfuse", "--o", "rw,nodev,user=jacobsa,noauto", "abc", "pqr"},
			expectedMountOptions: []string{"rw", "nodev", "user=jacobsa", "noauto"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mountOptions []string
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				mountOptions = mountInfo.config.FileSystem.FuseOptions
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedMountOptions, mountOptions)
			}
		})
	}
}

// Lets test for ImplicitDirs which is goverened by implicit-dirs flags
func TestArgsParsing_ImplicitDirsFlag(t *testing.T) {
	tests := []struct {
		name             string
		args             []string
		expectedImplicit bool
	}{
		{
			name:             "normal",
			args:             []string{"gcsfuse", "--implicit-dirs", "abc", "pqr"},
			expectedImplicit: true,
		},
		{
			name:             "default",
			args:             []string{"gcsfuse", "abc", "pqr"},
			expectedImplicit: false,
		},
		{
			name:             "normal_false",
			args:             []string{"gcsfuse", "--implicit-dirs=false", "abc", "pqr"},
			expectedImplicit: false,
		},
		{
			name:             "default false on high performance machine with autoconfig disabled",
			args:             []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=true", "abc", "pqr"},
			expectedImplicit: false,
		},
		{
			name:             "default true on high performance machine with autoconfig enabled",
			args:             []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "abc", "pqr"},
			expectedImplicit: true,
		},
		{
			name:             "default overriden on high performance machine",
			args:             []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "--implicit-dirs=false", "abc", "pqr"},
			expectedImplicit: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotImplicit bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotImplicit = mountInfo.config.ImplicitDirs
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedImplicit, gotImplicit)
			}
		})
	}
}
func TestArgsParsing_WriteConfigFlags(t *testing.T) {
	tests := []struct {
		name                          string
		args                          []string
		expectedCreateEmptyFile       bool
		expectedEnableStreamingWrites bool
		expectedEnableRapidAppends    bool
		expectedWriteBlockSizeMB      float64
		expectedWriteGlobalMaxBlocks  int64
		expectedWriteMaxBlocksPerFile int64
		expectedRapidWrite            cfg.RapidWriteStrategy
		expectedFinalizeFileForRapid  bool
		expectedEnableParallelUpload  bool
	}{
		{
			name:                          "Test create-empty-file flag true works when streaming writes are explicitly disabled.",
			args:                          []string{"gcsfuse", "--create-empty-file=true", "--enable-streaming-writes=false", "abc", "pqr"},
			expectedCreateEmptyFile:       true,
			expectedEnableStreamingWrites: false,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test create-empty-file flag false.",
			args:                          []string{"gcsfuse", "--create-empty-file=false", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test default flags.",
			args:                          []string{"gcsfuse", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test enable-streaming-writes flag true.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test enable-streaming-writes flag false.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes=false", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: false,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test enable-rapid-appends flag true.",
			args:                          []string{"gcsfuse", "--enable-rapid-appends=false", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    false,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test positive write-block-size-mb flag.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes", "--write-block-size-mb=10", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      10,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test fractional write-block-size-mb flag.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes", "--write-block-size-mb=0.5", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      0.5,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test positive write-global-max-blocks flag.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes", "--write-global-max-blocks=10", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  10,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test positive write-max-blocks-per-file flag.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes", "--write-max-blocks-per-file=10", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 10,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test high performance config values.",
			args:                          []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "abc", "pqr"},
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  1600,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test high performance config values with --write-global-max-blocks flag overriden.",
			args:                          []string{"gcsfuse", "--write-global-max-blocks=2000", "--disable-autoconfig=false", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  2000,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
		},
		{
			name:                          "Test_optimization_fallback_to_machine-type_config_with_un-overridden_profile_on_high-end_machine",
			args:                          []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  1600,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test_optimization_fallback_to_default_config_with_un-overridden_profile_on_low-end_machine",
			args:                          []string{"gcsfuse", "--machine-type=low-end-machine", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test_optimization_overriden_by_user_config_with_profile_set_on_high-end_machine",
			args:                          []string{"gcsfuse", "--write-global-max-blocks=200", "--machine-type=a3-highgpu-8g", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  200,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test_optimizationoverriden_by_user_config_with_profile_set_on_low-end_machine",
			args:                          []string{"gcsfuse", "--write-global-max-blocks=16", "--machine-type=low-end-machine", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  16,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test_rapid-write_explicitly_disabled_with_checkpointing_profile",
			args:                          []string{"gcsfuse", "--rapid-write=disabled", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test rapid-write and finalize-file-for-rapid flags.",
			args:                          []string{"gcsfuse", "--rapid-write=enabled", "--finalize-file-for-rapid=true", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedFinalizeFileForRapid:  true,
		},
		{
			name:                          "Test experimental-enable-parallel-upload flag true.",
			args:                          []string{"gcsfuse", "--experimental-enable-parallel-upload", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
			expectedEnableParallelUpload:  true,
		},
		{
			name:                          "Test experimental-enable-parallel-upload flag with rapid-write enabled.",
			args:                          []string{"gcsfuse", "--rapid-write=enabled", "--experimental-enable-parallel-upload=true", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyEnabled,
			expectedEnableParallelUpload:  true,
		},
		{
			name:                          "Test experimental-enable-parallel-upload flag false.",
			args:                          []string{"gcsfuse", "--experimental-enable-parallel-upload=false", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: true,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
			expectedEnableParallelUpload:  false,
		},
		{
			name:                          "Test experimental-enable-parallel-upload flag is accepted when streaming writes are disabled.",
			args:                          []string{"gcsfuse", "--enable-streaming-writes=false", "--experimental-enable-parallel-upload=true", "abc", "pqr"},
			expectedCreateEmptyFile:       false,
			expectedEnableStreamingWrites: false,
			expectedEnableRapidAppends:    true,
			expectedWriteBlockSizeMB:      32,
			expectedWriteGlobalMaxBlocks:  4,
			expectedWriteMaxBlocksPerFile: 1,
			expectedRapidWrite:            cfg.RapidWriteStrategyDisabled,
			expectedEnableParallelUpload:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var wc cfg.WriteConfig
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				wc = mountInfo.config.Write
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedCreateEmptyFile, wc.CreateEmptyFile)
				assert.Equal(t, tc.expectedEnableStreamingWrites, wc.EnableStreamingWrites)
				assert.Equal(t, tc.expectedWriteBlockSizeMB, wc.BlockSizeMb)
				assert.Equal(t, tc.expectedWriteGlobalMaxBlocks, wc.GlobalMaxBlocks)
				assert.Equal(t, tc.expectedEnableRapidAppends, wc.EnableRapidAppends)
				assert.Equal(t, tc.expectedRapidWrite, wc.RapidWrite)
				assert.Equal(t, tc.expectedFinalizeFileForRapid, wc.FinalizeFileForRapid)
				assert.Equal(t, tc.expectedEnableParallelUpload, wc.ExperimentalEnableParallelUpload)
			}
		})
	}
}

func TestArgsParsing_ReadConfigFlags(t *testing.T) {
	tests := []struct {
		name                             string
		args                             []string
		expectedReadBlockSizeMB          int64
		expectedReadGlobalMaxBlocks      int64
		expectedReadMaxBlocksPerHandle   int64
		expectedReadStartBlocksPerHandle int64
		expectedReadMinBlocksPerHandle   int64
	}{
		{
			name:                             "Test default flags.",
			args:                             []string{"gcsfuse", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test enable buffered read flag true.",
			args:                             []string{"gcsfuse", "--enable-buffered-read", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test enable buffered read flag false.",
			args:                             []string{"gcsfuse", "--enable-buffered-read=false", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test positive read-block-size-mb flag.",
			args:                             []string{"gcsfuse", "--read-block-size-mb=10", "abc", "pqr"},
			expectedReadBlockSizeMB:          10,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test positive read-global-max-blocks flag.",
			args:                             []string{"gcsfuse", "--read-global-max-blocks=10", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      10,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test positive read-max-blocks-per-handle flag.",
			args:                             []string{"gcsfuse", "--read-max-blocks-per-handle=10", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   10,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test positive read-start-blocks-per-handle flag.",
			args:                             []string{"gcsfuse", "--read-start-blocks-per-handle=10", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 10,
			expectedReadMinBlocksPerHandle:   4,
		},
		{
			name:                             "Test positive read-min-blocks-per-handle flag.",
			args:                             []string{"gcsfuse", "--read-min-blocks-per-handle=10", "abc", "pqr"},
			expectedReadBlockSizeMB:          16,
			expectedReadGlobalMaxBlocks:      40,
			expectedReadMaxBlocksPerHandle:   20,
			expectedReadStartBlocksPerHandle: 1,
			expectedReadMinBlocksPerHandle:   10,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var rc cfg.ReadConfig
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				rc = mountInfo.config.Read
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedReadBlockSizeMB, rc.BlockSizeMb)
				assert.Equal(t, tc.expectedReadGlobalMaxBlocks, rc.GlobalMaxBlocks)
				assert.Equal(t, tc.expectedReadMaxBlocksPerHandle, rc.MaxBlocksPerHandle)
				assert.Equal(t, tc.expectedReadStartBlocksPerHandle, rc.StartBlocksPerHandle)
				assert.Equal(t, tc.expectedReadMinBlocksPerHandle, rc.MinBlocksPerHandle)
			}
		})
	}
}

func TestArgsParsing_FileCacheFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "file_cache_flags",
			args: []string{"gcsfuse", "--file-cache-cache-file-for-range-read", "--file-cache-download-chunk-size-mb=20", "--file-cache-enable-crc", "--cache-dir=/some/valid/dir", "--file-cache-exclude-regex=.*", "--file-cache-include-regex=.*", "--file-cache-enable-parallel-downloads", "--file-cache-max-parallel-downloads=40", "--file-cache-max-size-mb=100", "--file-cache-parallel-downloads-per-file=2", "--file-cache-enable-o-direct=false", "--file-cache-experimental-disable-size-calculation-fix=true", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				CacheDir: "/some/valid/dir",
				FileCache: cfg.FileCacheConfig{
					CacheFileForRangeRead:                  true,
					DownloadChunkSizeMb:                    20,
					EnableCrc:                              true,
					EnableParallelDownloads:                true,
					ExcludeRegex:                           ".*",
					IncludeRegex:                           ".*",
					ExperimentalParallelDownloadsDefaultOn: true,
					MaxParallelDownloads:                   40,
					MaxSizeMb:                              100,
					ParallelDownloadsPerFile:               2,
					SharedCacheChunkSizeMb:                 8,
					WriteBufferSize:                        4 * 1024 * 1024,
					EnableODirect:                          false,
					ExperimentalDisableSizeCalculationFix:  true,
				},
			},
		},
		{
			name: "default_file_cache_flags",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileCache: cfg.FileCacheConfig{
					CacheFileForRangeRead:                  false,
					DownloadChunkSizeMb:                    200,
					EnableCrc:                              false,
					EnableParallelDownloads:                false,
					ExcludeRegex:                           "",
					IncludeRegex:                           "",
					ExperimentalParallelDownloadsDefaultOn: true,
					MaxParallelDownloads:                   int64(max(16, 2*runtime.NumCPU())),
					MaxSizeMb:                              -1,
					ParallelDownloadsPerFile:               16,
					SharedCacheChunkSizeMb:                 8,
					WriteBufferSize:                        4 * 1024 * 1024,
					EnableODirect:                          false,
					ExperimentalDisableSizeCalculationFix:  false,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.FileCache, gotConfig.FileCache)
			}
		})
	}
}

func TestArgParsing_ExperimentalMetadataPrefetchFlag(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		expectedValue string
	}{
		{
			name:          "set to sync",
			args:          []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount=sync", "abc", "pqr"},
			expectedValue: "sync",
		},
		{
			name:          "set to async",
			args:          []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount=async", "abc", "pqr"},
			expectedValue: "async",
		},
		{
			name:          "set to async, space-separated",
			args:          []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount", "async", "abc", "pqr"},
			expectedValue: "async",
		},
		{
			name:          "set to disabled",
			args:          []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount=disabled", "abc", "pqr"},
			expectedValue: "disabled",
		},
		{
			name:          "Test default.",
			args:          []string{"gcsfuse", "abc", "pqr"},
			expectedValue: "disabled",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var experimentalMetadataPrefetch string
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				experimentalMetadataPrefetch = mountInfo.config.MetadataCache.ExperimentalMetadataPrefetchOnMount
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedValue, experimentalMetadataPrefetch)
			}
		})
	}
}

func TestArgParsing_ExperimentalMetadataPrefetchFlag_Failed(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "Test invalid value 1",
			args: []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount=foo", "abc", "pqr"},
		},
		{
			name: "Test invalid value 2",
			args: []string{"gcsfuse", "--experimental-metadata-prefetch-on-mount=123", "abc", "pqr"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			assert.Error(t, err)
		})
	}
}

func TestArgsParsing_GCSAuthFlags(t *testing.T) {
	wd, err := os.Getwd()
	require.Nil(t, err)
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "Test gcs auth flags.",
			args: []string{"gcsfuse", "--anonymous-access", "--key-file=key.file", "--reuse-token-from-url", "--s2a-address=/var/run/s2a/s2a.sock", "--s2a-spiffe-id=spiffe://example.com/sa", "--token-url=www.abc.com", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsAuth: cfg.GcsAuthConfig{
					AnonymousAccess:   true,
					KeyFile:           cfg.ResolvedPath(path.Join(wd, "key.file")),
					ReuseTokenFromUrl: true,
					S2aAddress:        "/var/run/s2a/s2a.sock",
					S2aSpiffeId:       "spiffe://example.com/sa",
					TokenUrl:          "www.abc.com",
				},
			},
		},
		{
			name: "Test default gcs auth flags.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsAuth: cfg.GcsAuthConfig{
					AnonymousAccess:   false,
					KeyFile:           "",
					ReuseTokenFromUrl: true,
					S2aAddress:        "",
					S2aSpiffeId:       "",
					TokenUrl:          "",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.GcsAuth, gotConfig.GcsAuth)
			}
		})
	}
}

func TestArgsParsing_GCSAuthFlagsThrowsError(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "Invalid value for anonymous-access flag",
			args: []string{"gcsfuse", "--anonymous-access=a", "abc", "pqr"},
		},
		{
			name: "Invalid value for reuse-token-from-url flag",
			args: []string{"gcsfuse", "--reuse-token-from-url", "b", "abc", "pqr"},
		},
		{
			name: "Invalid value for token-url flag",
			args: []string{"gcsfuse", "--token-url=a_b://abc", "abc", "pqr"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := newRootCmd(func(_ *mountInfo, _, _ string) error {
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			assert.Error(t, cmd.Execute())
		})
	}
}

func TestArgsParsing_GCSConnectionFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "Test gcs connection flags.",
			args: []string{"gcsfuse", "--billing-project=abc", "--client-protocol=http2", "--custom-endpoint=www.abc.com", "--experimental-enable-json-read", "--experimental-grpc-conn-pool-size=20", "--http-client-timeout=20s", "--limit-bytes-per-sec=30", "--limit-ops-per-sec=10", "--max-conns-per-host=1000", "--max-idle-conns-per-host=20", "--sequential-read-size-mb=70", "abc", "pqr", "--grpc-path-strategy=direct-path-only"},
			expectedConfig: &cfg.Config{
				GcsConnection: cfg.GcsConnectionConfig{
					BillingProject:             "abc",
					ClientProtocol:             "http2",
					CustomEndpoint:             "www.abc.com",
					ExperimentalEnableJsonRead: true,
					GrpcPathStrategy:           "direct-path-only",
					GrpcConnPoolSize:           20,
					HttpClientTimeout:          20 * time.Second,
					LimitBytesPerSec:           30,
					LimitOpsPerSec:             10,
					MaxConnsPerHost:            1000,
					MaxIdleConnsPerHost:        20,
					SequentialReadSizeMb:       70,
					EnableHttpDnsCache:         true,
				},
			},
		},
		{
			name: "Test default gcs connection flags.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsConnection: cfg.GcsConnectionConfig{
					BillingProject:             "",
					ClientProtocol:             "",
					CustomEndpoint:             "",
					ExperimentalEnableJsonRead: false,
					GrpcPathStrategy:           "direct-path-with-fallback",
					GrpcConnPoolSize:           1,
					HttpClientTimeout:          0,
					LimitBytesPerSec:           -1,
					LimitOpsPerSec:             -1,
					MaxConnsPerHost:            0,
					MaxIdleConnsPerHost:        100,
					SequentialReadSizeMb:       200,
					EnableHttpDnsCache:         true,
				},
			},
		},
		{
			name: "test_dns_cache_disabled",
			args: []string{"gcsfuse", "--enable-http-dns-cache=false", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsConnection: cfg.GcsConnectionConfig{
					BillingProject:             "",
					ClientProtocol:             "",
					CustomEndpoint:             "",
					ExperimentalEnableJsonRead: false,
					GrpcPathStrategy:           "direct-path-with-fallback",
					GrpcConnPoolSize:           1,
					HttpClientTimeout:          0,
					LimitBytesPerSec:           -1,
					LimitOpsPerSec:             -1,
					MaxConnsPerHost:            0,
					MaxIdleConnsPerHost:        100,
					SequentialReadSizeMb:       200,
					EnableHttpDnsCache:         false,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.GcsConnection, gotConfig.GcsConnection)
			}
		})
	}
}
func TestArgsParsing_GCSConnectionFlagsThrowsError(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "Invalid value for sequential read size flag 1",
			args: []string{"gcsfuse", "--sequential-read-size-mb=2040", "abc", "pqr"},
		},
		{
			name: "Invalid value for sequential read size flag 2",
			args: []string{"gcsfuse", "--sequential-read-size-mb=0", "abc", "pqr"},
		},
		{
			name: "Invalid value for client-protocol flag",
			args: []string{"gcsfuse", "--client-protocol=http3", "abc", "pqr"},
		},
		{
			name: "Invalid value for custom-endpoint flag",
			args: []string{"gcsfuse", "--custom-endpoint=a_b://abc", "abc", "pqr"},
		},
		{
			name: "Invalid value for http-client-timeout flag",
			args: []string{"gcsfuse", "--http-client-timeout=200", "abc", "pqr"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := newRootCmd(func(_ *mountInfo, _, _ string) error {
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			assert.Error(t, cmd.Execute())
		})
	}
}

func TestArgsParsing_FileSystemFlags(t *testing.T) {
	expectedDefaultFileSystemConfig := cfg.FileSystemConfig{
		DirMode:                       0755,
		DisableParallelDirops:         false,
		ExperimentalEnableDentryCache: false,
		ExperimentalEnableReaddirplus: false,
		FileMode:                      0644,
		FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
		FuseMaxWriteSizeKb:            1024,
		FuseNumReaders:                8,
		FuseOptions:                   []string{},
		Gid:                           -1,
		IgnoreInterrupts:              true,
		KernelListCacheTtlSecs:        0,
		InactiveMrdCacheSize:          1000,
		RenameDirLimit:                0,
		TempDir:                       "",
		ExperimentalODirect:           false,
		Uid:                           -1,
		StrongConsistencyOnOpen:       false,
	}
	expectedAIMLCheckpointingFileSystemConfig := expectedDefaultFileSystemConfig
	expectedAIMLCheckpointingFileSystemConfig.RenameDirLimit = 200000
	expectedAIMLTrainingFileSystemConfig := expectedDefaultFileSystemConfig

	hd, err := os.UserHomeDir()
	require.NoError(t, err)
	tests := []struct {
		name             string
		args             []string
		expectedConfig   *cfg.Config
		checkMachineType bool
	}{
		{
			name: "normal",
			args: []string{"gcsfuse", "--dir-mode=0777", "--disable-parallel-dirops", "--experimental-enable-dentry-cache", "--experimental-enable-readdirplus", "--file-mode=0666", "--o", "ro", "--gid=7", "--ignore-interrupts=false", "--kernel-list-cache-ttl-secs=300", "--rename-dir-limit=10", "--temp-dir=~/temp", "--uid=8", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:            1024,
					FuseNumReaders:                8,
					DirMode:                       0777,
					DisableParallelDirops:         true,
					ExperimentalEnableDentryCache: true,
					ExperimentalEnableReaddirplus: true,
					FileMode:                      0666,
					FuseOptions:                   []string{"ro"},
					Gid:                           7,
					IgnoreInterrupts:              false,
					KernelListCacheTtlSecs:        300,
					InactiveMrdCacheSize:          1000,
					RenameDirLimit:                10,
					TempDir:                       cfg.ResolvedPath(path.Join(hd, "temp")),
					ExperimentalODirect:           false,
					Uid:                           8,
				},
			},
		},
		{
			name: "mode_flags_without_0_prefix",
			args: []string{"gcsfuse", "--dir-mode=777", "--file-mode=666", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:            1024,
					FuseNumReaders:                8,
					DirMode:                       0777,
					DisableParallelDirops:         false,
					ExperimentalEnableDentryCache: false,
					ExperimentalEnableReaddirplus: false,
					FileMode:                      0666,
					FuseOptions:                   []string{},
					Gid:                           -1,
					IgnoreInterrupts:              true,
					KernelListCacheTtlSecs:        0,
					InactiveMrdCacheSize:          1000,
					RenameDirLimit:                0,
					TempDir:                       "",
					ExperimentalODirect:           false,
					Uid:                           -1,
				},
			},
		},
		{
			name: "high performance defaults with rename dir options with autoconfig enabled",
			args: []string{"gcsfuse", "--dir-mode=777", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "--file-mode=666", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:            1024,
					FuseNumReaders:                8,
					DirMode:                       0777,
					DisableParallelDirops:         false,
					ExperimentalEnableDentryCache: false,
					ExperimentalEnableReaddirplus: false,
					FileMode:                      0666,
					FuseOptions:                   []string{},
					Gid:                           -1,
					IgnoreInterrupts:              true,
					KernelListCacheTtlSecs:        0,
					InactiveMrdCacheSize:          1000,
					RenameDirLimit:                200000,
					TempDir:                       "",
					ExperimentalODirect:           false,
					Uid:                           -1,
				},
				MachineType: "a3-highgpu-8g",
			},
			checkMachineType: true,
		},
		{
			name: "high performance defaults with rename dir options with autoconfig disabled",
			args: []string{"gcsfuse", "--dir-mode=777", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=true", "--file-mode=666", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:            1024,
					FuseNumReaders:                8,
					DirMode:                       0777,
					DisableParallelDirops:         false,
					ExperimentalEnableDentryCache: false,
					ExperimentalEnableReaddirplus: false,
					FileMode:                      0666,
					FuseOptions:                   []string{},
					Gid:                           -1,
					IgnoreInterrupts:              true,
					KernelListCacheTtlSecs:        0,
					InactiveMrdCacheSize:          1000,
					RenameDirLimit:                0,
					TempDir:                       "",
					ExperimentalODirect:           false,
					Uid:                           -1,
				},
				MachineType: "a3-highgpu-8g",
			},
			checkMachineType: true,
		},
		{
			name: "high performance defaults with overriden rename dir options",
			args: []string{"gcsfuse", "--dir-mode=777", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "--rename-dir-limit=15000", "--file-mode=666", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:          int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:            1024,
					FuseNumReaders:                8,
					DirMode:                       0777,
					DisableParallelDirops:         false,
					ExperimentalEnableDentryCache: false,
					ExperimentalEnableReaddirplus: false,
					FileMode:                      0666,
					FuseOptions:                   []string{},
					Gid:                           -1,
					IgnoreInterrupts:              true,
					KernelListCacheTtlSecs:        0,
					InactiveMrdCacheSize:          1000,
					RenameDirLimit:                15000,
					TempDir:                       "",
					ExperimentalODirect:           false,
					Uid:                           -1,
				},
				MachineType: "a3-highgpu-8g",
			},
			checkMachineType: true,
		},
		{
			name: "profile_checkpointing_with_low_machine_type",
			args: []string{"gcsfuse", "--profile=" + cfg.ProfileAIMLCheckpointing, "--machine-type=machine-type-1", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedAIMLCheckpointingFileSystemConfig,
				Profile:     cfg.ProfileAIMLCheckpointing,
				MachineType: "machine-type-1",
			},
			checkMachineType: true,
		},
		{
			name: "profile_checkpointing_with_high_machine_type",
			args: []string{"gcsfuse", "--profile=" + cfg.ProfileAIMLCheckpointing, "--machine-type=a3-highgpu-8g", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedAIMLCheckpointingFileSystemConfig,
				Profile:     cfg.ProfileAIMLCheckpointing,
				MachineType: "a3-highgpu-8g",
			},
			checkMachineType: true,
		},
		{
			name: "profile_training_with_machine_type",
			args: []string{"gcsfuse", "--profile=" + cfg.ProfileAIMLTraining, "--machine-type=machine-type-1", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedAIMLTrainingFileSystemConfig,
				Profile:     cfg.ProfileAIMLTraining,
				MachineType: "machine-type-1",
			},
			checkMachineType: true,
		},
		{
			name: "profile_checkpointing_without_machine_type",
			args: []string{"gcsfuse", "--profile=" + cfg.ProfileAIMLCheckpointing, "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: expectedAIMLCheckpointingFileSystemConfig,
				Profile:    cfg.ProfileAIMLCheckpointing,
			},
		},
		{
			name: "machine_type_without_profile",
			args: []string{"gcsfuse", "--machine-type=machine-type-1", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedDefaultFileSystemConfig,
				MachineType: "machine-type-1",
			},
		},
		{
			name: "default",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedDefaultFileSystemConfig,
				MachineType: "",
				Profile:     "",
			},
		},
		{
			name: "Test file system o-direct flag enabled.",
			args: []string{"gcsfuse", "--experimental-o-direct", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  true,
					Uid:                  -1,
				},
			},
		},
		{
			name: "Test file system max-read-ahead-kb flag enabled.",
			args: []string{"gcsfuse", "--max-read-ahead-kb=1024", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					MaxReadAheadKb:       1024,
				},
			},
		},
		{
			name: "Test file system max-read-ahead-kb flag disabled.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					Uid:                  -1,
					MaxReadAheadKb:       0,
				},
			},
		},
		{
			name: "Test file system max-background flag enabled.",
			args: []string{"gcsfuse", "--max-background=512", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					MaxBackground:        512,
					CongestionThreshold:  384,
				},
			},
		},
		{
			name: "Test file system max-background flag disabled.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					MaxBackground:        0,
				},
			},
		},
		{
			name: "Test file system congestion-threshold flag enabled.",
			args: []string{"gcsfuse", "--congestion-threshold=256", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					CongestionThreshold:  256,
				},
			},
		},
		{
			name: "Test file system congestion-threshold flag disabled.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					CongestionThreshold:  0,
				},
			},
		},
		{
			name: "Test file system enable-kernel-reader flag enabled.",
			args: []string{"gcsfuse", "--enable-kernel-reader", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					EnableKernelReader:   true,
					MaxReadAheadKb:       1024,
				},
			},
		},
		{
			name: "Test file system enable-kernel-reader flag disabled.",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					EnableKernelReader:   false,
				},
			},
		},
		{
			name: "Test file system strong-consistency-on-open flag enabled.",
			args: []string{"gcsfuse", "--strong-consistency-on-open", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb:    int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:      1024,
					FuseNumReaders:          8,
					DirMode:                 0755,
					FileMode:                0644,
					FuseOptions:             []string{},
					Gid:                     -1,
					IgnoreInterrupts:        true,
					InactiveMrdCacheSize:    1000,
					ExperimentalODirect:     false,
					Uid:                     -1,
					StrongConsistencyOnOpen: true,
				},
			},
		},
		{
			name: "Test file system kernel-params-file flag.",
			args: []string{"gcsfuse", "--kernel-params-file=/tmp/params", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					KernelParamsFile:     "/tmp/params",
				},
			},
		},
		{
			name: "Test file system kernel-params-file from config file.",
			args: []string{"gcsfuse", "--config-file", createTempConfigFile(t, "file-system:\n  kernel-params-file: /tmp/config_params"), "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       8,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
					KernelParamsFile:     "/tmp/config_params",
				},
			},
		},
		{
			name: "Test file system fuse-num-readers flag.",
			args: []string{"gcsfuse", "--fuse-num-readers=4", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       4,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
				},
			},
		},
		{
			name: "Test file system fuse-num-readers from config file.",
			args: []string{"gcsfuse", "--config-file", createTempConfigFile(t, "file-system:\n  fuse-num-readers: 4"), "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseMaxRequestSizeKb: int64(cfg.BucketTypeZonal.DefaultFuseMaxRequestSizeKb()),
					FuseMaxWriteSizeKb:   1024,
					FuseNumReaders:       4,
					DirMode:              0755,
					FileMode:             0644,
					FuseOptions:          []string{},
					Gid:                  -1,
					IgnoreInterrupts:     true,
					InactiveMrdCacheSize: 1000,
					ExperimentalODirect:  false,
					Uid:                  -1,
				},
			},
		},
		{
			name: "cli_flag_overrides_config_file",
			args: []string{"gcsfuse", "--config-file", createTempConfigFile(t, "machine-type: config-file-type"), "--machine-type=cli-type", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedDefaultFileSystemConfig,
				MachineType: "cli-type",
			},
			checkMachineType: true,
		},
		{
			name: "config_file_overrides_metadata_server",
			args: []string{"gcsfuse", "--config-file", createTempConfigFile(t, "machine-type: config-file-type"), "abc", "pqr"},
			expectedConfig: &cfg.Config{
				FileSystem:  expectedDefaultFileSystemConfig,
				MachineType: "config-file-type",
			},
			checkMachineType: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.FileSystem, gotConfig.FileSystem)
				if tc.checkMachineType {
					assert.Equal(t, tc.expectedConfig.MachineType, gotConfig.MachineType)
				}
				assert.Equal(t, tc.expectedConfig.Profile, gotConfig.Profile)
			}
		})
	}
}

func TestArgsParsing_FileSystemFlagsThrowsError(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "invalid_dir_mode_999",
			args: []string{"gcsfuse", "--dir-mode=999", "abc", "pqr"},
		},
		{
			name: "invalid_dir_mode_0999",
			args: []string{"gcsfuse", "--dir-mode=0999", "abc", "pqr"},
		},
		{
			name: "invalid_file_mode_888",
			args: []string{"gcsfuse", "--file-mode=888", "abc", "pqr"},
		},
		{
			name: "invalid_file_mode_0888",
			args: []string{"gcsfuse", "--file-mode=0888", "abc", "pqr"},
		},
		{
			name: "invalid_disable_parallel_dirops",
			args: []string{"gcsfuse", "--disable-parallel-dirops=abc", "abc", "pqr"},
		},
		{
			name: "invalid_experimental_enable_readdirplus",
			args: []string{"gcsfuse", "--experimental-enable-readdirplus=abc", "abc", "pqr"},
		},
		{
			name: "invalid_experimental_enable_dentry_cache",
			args: []string{"gcsfuse", "--experimental-enable-dentry-cache=abc", "abc", "pqr"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := newRootCmd(func(_ *mountInfo, _, _ string) error {
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			assert.Error(t, cmd.Execute())
		})
	}
}

func TestArgsParsing_ListFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "normal",
			args: []string{"gcsfuse", "--enable-empty-managed-folders", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				List: cfg.ListConfig{EnableEmptyManagedFolders: true},
			},
		},
		{
			name: "default",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				List: cfg.ListConfig{EnableEmptyManagedFolders: false},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.List, gotConfig.List)
			}
		})
	}
}

func TestArgsParsing_EnableHNSFlags(t *testing.T) {
	tests := []struct {
		name              string
		args              []string
		expectedEnableHNS bool
	}{
		{
			name:              "normal",
			args:              []string{"gcsfuse", "--enable-hns=false", "abc", "pqr"},
			expectedEnableHNS: false,
		},
		{
			name:              "default",
			args:              []string{"gcsfuse", "abc", "pqr"},
			expectedEnableHNS: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableHNS bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableHNS = mountInfo.config.EnableHns
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedEnableHNS, gotEnableHNS)
			}
		})
	}
}

func TestArgsParsing_EnableTypeCacheDeprecationFlags(t *testing.T) {
	tests := []struct {
		name                               string
		args                               []string
		expectedEnableTypeCacheDeprecation bool
	}{
		{
			name:                               "explicitly_disabled",
			args:                               []string{"gcsfuse", "--enable-type-cache-deprecation=false", "abc", "pqr"},
			expectedEnableTypeCacheDeprecation: false,
		},
		{
			name:                               "default",
			args:                               []string{"gcsfuse", "abc", "pqr"},
			expectedEnableTypeCacheDeprecation: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableTypeCacheDeprecation bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableTypeCacheDeprecation = mountInfo.config.EnableTypeCacheDeprecation
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedEnableTypeCacheDeprecation, gotEnableTypeCacheDeprecation)
			}
		})
	}
}

func TestArgsParsing_EnableUnsupportedPathSupport(t *testing.T) {
	tests := []struct {
		name                           string
		args                           []string
		expectedUnsupportedPathSupport bool
	}{
		{
			name:                           "normal",
			args:                           []string{"gcsfuse", "--enable-unsupported-path-support=false", "abc", "pqr"},
			expectedUnsupportedPathSupport: false,
		},
		{
			name:                           "default",
			args:                           []string{"gcsfuse", "abc", "pqr"},
			expectedUnsupportedPathSupport: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotUnsupportedPathSupport bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotUnsupportedPathSupport = mountInfo.config.EnableUnsupportedPathSupport
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedUnsupportedPathSupport, gotUnsupportedPathSupport)
			}
		})
	}
}

func TestArgsParsing_EnableStandardSymlinks(t *testing.T) {
	tests := []struct {
		name                           string
		args                           []string
		expectedEnableStandardSymlinks bool
	}{
		{
			name:                           "default",
			args:                           []string{"gcsfuse", "abc", "pqr"},
			expectedEnableStandardSymlinks: true,
		},
		{
			name:                           "normal",
			args:                           []string{"gcsfuse", "--enable-standard-symlinks=false", "abc", "pqr"},
			expectedEnableStandardSymlinks: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableStandardSymlinks bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableStandardSymlinks = mountInfo.config.EnableStandardSymlinks
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedEnableStandardSymlinks, gotEnableStandardSymlinks)
			}
		})
	}
}

func TestArgsParsing_DisableSymlinks(t *testing.T) {
	tests := []struct {
		name                    string
		args                    []string
		expectedDisableSymlinks bool
	}{
		{
			name:                    "default",
			args:                    []string{"gcsfuse", "abc", "pqr"},
			expectedDisableSymlinks: false,
		},
		{
			name:                    "enabled",
			args:                    []string{"gcsfuse", "--disable-symlinks=true", "abc", "pqr"},
			expectedDisableSymlinks: true,
		},
		{
			name:                    "disabled",
			args:                    []string{"gcsfuse", "--disable-symlinks=false", "abc", "pqr"},
			expectedDisableSymlinks: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotDisableSymlinks bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotDisableSymlinks = mountInfo.config.FileSystem.DisableSymlinks
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedDisableSymlinks, gotDisableSymlinks)
			}
		})
	}
}

func TestArgsParsing_EnableGoogleLibAuthFlag(t *testing.T) {
	tests := []struct {
		name                        string
		args                        []string
		expectedEnableGoogleLibAuth bool
	}{
		{
			name:                        "default",
			args:                        []string{"gcsfuse", "abc", "pqr"},
			expectedEnableGoogleLibAuth: true,
		},
		{
			name:                        "normal",
			args:                        []string{"gcsfuse", "--enable-google-lib-auth=false", "abc", "pqr"},
			expectedEnableGoogleLibAuth: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableGoogleLibAuth bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableGoogleLibAuth = mountInfo.config.EnableGoogleLibAuth
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedEnableGoogleLibAuth, gotEnableGoogleLibAuth)
			}
		})
	}
}

func TestArgsParsing_EnableAtomicRenameObjectFlag(t *testing.T) {
	tests := []struct {
		name                             string
		args                             []string
		expectedEnableAtomicRenameObject bool
	}{
		{
			name:                             "default",
			args:                             []string{"gcsfuse", "abc", "pqr"},
			expectedEnableAtomicRenameObject: true,
		},
		{
			name:                             "normal",
			args:                             []string{"gcsfuse", "--enable-atomic-rename-object=false", "abc", "pqr"},
			expectedEnableAtomicRenameObject: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableAtomicRenameObject bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableAtomicRenameObject = mountInfo.config.EnableAtomicRenameObject
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedEnableAtomicRenameObject, gotEnableAtomicRenameObject)
			}
		})
	}
}

func TestArgsParsing_EnableNewReaderFlag(t *testing.T) {
	tests := []struct {
		name                    string
		args                    []string
		expectedEnableNewReader bool
	}{
		{
			name:                    "default",
			args:                    []string{"gcsfuse", "abc", "pqr"},
			expectedEnableNewReader: true,
		},
		{
			name:                    "normal",
			args:                    []string{"gcsfuse", "--enable-new-reader=false", "abc", "pqr"},
			expectedEnableNewReader: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotEnableNewReader bool
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotEnableNewReader = mountInfo.config.EnableNewReader
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			assert.Equal(t, tc.expectedEnableNewReader, gotEnableNewReader)
		})
	}
}

func TestArgsParsing_MetricsFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected *cfg.MetricsConfig
	}{
		{
			name: "cloud-metrics-export-interval-secs-positive",
			args: []string{"gcsfuse", "--cloud-metrics-export-interval-secs=10", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				CloudMetricsExportIntervalSecs: 10,
				EnableNewMetricsSchema:         true,
				Workers:                        3,
				BufferSize:                     256,
				ExperimentalEnableGrpcMetrics:  true,
			},
		},
		{
			name: "stackdriver-export-interval-positive",
			args: []string{"gcsfuse", "--stackdriver-export-interval=10h", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				CloudMetricsExportIntervalSecs: 10 * 3600,
				EnableNewMetricsSchema:         true,
				StackdriverExportInterval:      time.Duration(10) * time.Hour,
				Workers:                        3,
				BufferSize:                     256,
				ExperimentalEnableGrpcMetrics:  true,
			},
		},
		{
			name: "disable_new_metrics_schema",
			args: []string{"gcsfuse", "--metrics-enable-new-metrics-schema=false", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				EnableNewMetricsSchema:        false,
				Workers:                       3,
				BufferSize:                    256,
				ExperimentalEnableGrpcMetrics: true,
			},
		},
		{
			name: "metrics_workers_non_default",
			args: []string{"gcsfuse", "--metrics-workers=10", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				EnableNewMetricsSchema:        true,
				Workers:                       10,
				BufferSize:                    256,
				ExperimentalEnableGrpcMetrics: true,
			},
		},
		{
			name: "metrics_buffer_size_non_default",
			args: []string{"gcsfuse", "--metrics-buffer-size=1024", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				EnableNewMetricsSchema:        true,
				Workers:                       3,
				BufferSize:                    1024,
				ExperimentalEnableGrpcMetrics: true,
			},
		},
		{
			name: "enable_grpc_metrics_non_default",
			args: []string{"gcsfuse", "--experimental-enable-grpc-metrics=false", "abc", "pqr"},
			expected: &cfg.MetricsConfig{
				EnableNewMetricsSchema:        true,
				Workers:                       3,
				BufferSize:                    256,
				ExperimentalEnableGrpcMetrics: false,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expected, &gotConfig.Metrics)
			}
		})
	}
}

func TestArgsParsing_MetricsViewConfig(t *testing.T) {
	tests := []struct {
		name     string
		cfgFile  string
		expected *cfg.MetricsConfig
	}{
		{
			name:     "default",
			cfgFile:  "empty.yml",
			expected: &cfg.MetricsConfig{EnableNewMetricsSchema: true, Workers: 3, BufferSize: 256, ExperimentalEnableGrpcMetrics: true},
		},
		{
			name:     "cloud-metrics-export-interval-secs-positive",
			cfgFile:  "metrics_export_interval_positive.yml",
			expected: &cfg.MetricsConfig{CloudMetricsExportIntervalSecs: 100, EnableNewMetricsSchema: true, Workers: 3, BufferSize: 256, ExperimentalEnableGrpcMetrics: true},
		},
		{
			name:    "stackdriver-export-interval-positive",
			cfgFile: "stackdriver_export_interval_positive.yml",
			expected: &cfg.MetricsConfig{
				CloudMetricsExportIntervalSecs: 12 * 3600,
				EnableNewMetricsSchema:         true,
				StackdriverExportInterval:      12 * time.Hour,
				Workers:                        3,
				BufferSize:                     256,
				ExperimentalEnableGrpcMetrics:  true,
			},
		},
		{
			name:     "disable-new-metrics-schema",
			cfgFile:  "disable_new_metrics_schema.yml",
			expected: &cfg.MetricsConfig{EnableNewMetricsSchema: false, Workers: 3, BufferSize: 256, ExperimentalEnableGrpcMetrics: true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs([]string{"gcsfuse", fmt.Sprintf("--config-file=testdata/metrics_config/%s", tc.cfgFile), "abc", "pqr"}, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expected, &gotConfig.Metrics)
			}
		})
	}
}

func TestArgsParsingTraceConfig(t *testing.T) {
	tests := []struct {
		name     string
		cfgFile  string
		expected *cfg.TraceConfig
	}{
		{
			name:     "default",
			cfgFile:  "empty.yml",
			expected: &cfg.TraceConfig{Exporters: []string{"gcpexporter"}, SamplingRatio: 0, ProjectId: ""},
		},
		{
			name:     "sanitize_trace_exporters.yml",
			cfgFile:  "sanitize_trace_exporters.yml",
			expected: &cfg.TraceConfig{Exporters: []string{"gcpexporter", "stdout"}, SamplingRatio: 0.5, ProjectId: "gcp-sample-test"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs([]string{"gcsfuse", fmt.Sprintf("--config-file=testdata/monitoring_config/%s", tc.cfgFile), "abc", "pqr"}, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			assert.Equal(t, tc.expected, &gotConfig.Trace)
		})
	}
}

func TestArgsParsing_MetadataCacheFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "normal",
			args: []string{"gcsfuse", "--stat-cache-capacity=2000", "--stat-cache-ttl=2m", "--type-cache-ttl=1m20s", "--enable-nonexistent-type-cache", "--experimental-metadata-prefetch-on-mount=async", "--metadata-prefetch-max-workers=3", "--enable-metadata-prefetch=true", "--metadata-prefetch-entries-limit=500", "--stat-cache-max-size-mb=15", "--metadata-cache-ttl-secs=25", "--metadata-cache-negative-ttl-secs=20", "--type-cache-max-size-mb=30", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         2000,
					DeprecatedStatCacheTtl:              2 * time.Minute,
					DeprecatedTypeCacheTtl:              80 * time.Second,
					EnableNonexistentTypeCache:          true,
					MetadataPrefetchMaxWorkers:          3,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        500,
					ExperimentalMetadataPrefetchOnMount: "async",
					StatCacheMaxSizeMb:                  15,
					TtlSecs:                             25,
					NegativeTtlSecs:                     20,
					TypeCacheMaxSizeMb:                  30,
				},
			},
		},
		{
			name: "default",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         20460,
					DeprecatedStatCacheTtl:              60 * time.Second,
					DeprecatedTypeCacheTtl:              60 * time.Second,
					EnableNonexistentTypeCache:          false,
					ExperimentalMetadataPrefetchOnMount: "disabled",
					MetadataPrefetchMaxWorkers:          10,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        5000,
					StatCacheMaxSizeMb:                  34,
					TtlSecs:                             60,
					NegativeTtlSecs:                     5,
					TypeCacheMaxSizeMb:                  4,
				},
			},
		},
		{
			name: "high_performance_default_config_values_with_autoconfig_disabled",
			args: []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=true", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         20460,
					DeprecatedStatCacheTtl:              60 * time.Second,
					DeprecatedTypeCacheTtl:              60 * time.Second,
					EnableNonexistentTypeCache:          false,
					ExperimentalMetadataPrefetchOnMount: "disabled",
					MetadataPrefetchMaxWorkers:          10,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        5000,
					StatCacheMaxSizeMb:                  34,
					TtlSecs:                             60,
					NegativeTtlSecs:                     5,
					TypeCacheMaxSizeMb:                  4,
				},
			},
		},
		{
			name: "high_performance_default_config_values_with_autoconfig_enabled",
			args: []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         20460,
					DeprecatedStatCacheTtl:              60 * time.Second,
					DeprecatedTypeCacheTtl:              60 * time.Second,
					EnableNonexistentTypeCache:          false,
					ExperimentalMetadataPrefetchOnMount: "disabled",
					MetadataPrefetchMaxWorkers:          10,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        5000,
					StatCacheMaxSizeMb:                  1024,
					TtlSecs:                             9223372036,
					NegativeTtlSecs:                     0,
					TypeCacheMaxSizeMb:                  4,
				},
			},
		},
		{
			name: "high_performance_default_config_values_obey_customer_flags",
			args: []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "--enable-metadata-prefetch", "--stat-cache-capacity=2000", "--stat-cache-ttl=2m", "--type-cache-ttl=1m20s", "--enable-nonexistent-type-cache", "--experimental-metadata-prefetch-on-mount=async", "--stat-cache-max-size-mb=15", "--metadata-cache-ttl-secs=25", "--metadata-cache-negative-ttl-secs=20", "--type-cache-max-size-mb=30", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         2000,
					DeprecatedStatCacheTtl:              2 * time.Minute,
					DeprecatedTypeCacheTtl:              80 * time.Second,
					EnableNonexistentTypeCache:          true,
					MetadataPrefetchMaxWorkers:          10,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        5000,
					ExperimentalMetadataPrefetchOnMount: "async",
					StatCacheMaxSizeMb:                  15,
					TtlSecs:                             25,
					NegativeTtlSecs:                     20,
					TypeCacheMaxSizeMb:                  30,
				},
			},
		},
		{
			name: "high_performance_default_config_values_use_deprecated_flags",
			args: []string{"gcsfuse", "--machine-type=a3-highgpu-8g", "--disable-autoconfig=false", "--stat-cache-capacity=2000", "--stat-cache-ttl=2m", "--type-cache-ttl=4m", "--enable-nonexistent-type-cache", "--experimental-metadata-prefetch-on-mount=async", "--metadata-cache-negative-ttl-secs=20", "--type-cache-max-size-mb=30", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				MetadataCache: cfg.MetadataCacheConfig{
					DeprecatedStatCacheCapacity:         2000,
					DeprecatedStatCacheTtl:              2 * time.Minute,
					DeprecatedTypeCacheTtl:              4 * time.Minute,
					EnableNonexistentTypeCache:          true,
					ExperimentalMetadataPrefetchOnMount: "async",
					MetadataPrefetchMaxWorkers:          10,
					EnableMetadataPrefetch:              true,
					MetadataPrefetchEntriesLimit:        5000,
					StatCacheMaxSizeMb:                  4,
					TtlSecs:                             120,
					NegativeTtlSecs:                     20,
					TypeCacheMaxSizeMb:                  30,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.MetadataCache, gotConfig.MetadataCache)
			}
		})
	}
}

func TestArgParsing_GCSRetries(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "Test with non default chunkTransferTimeout",
			args: []string{"gcsfuse", "--chunk-transfer-timeout-secs=30", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsRetries: cfg.GcsRetriesConfig{
					ChunkRetryDeadlineSecs:   120,
					ChunkTransferTimeoutSecs: 30,
					EnableMountRetries:       false,
					MaxRetryAttempts:         math.MaxInt,
					MaxRetrySleep:            30 * time.Second,
					Multiplier:               2,
					ReadStall: cfg.ReadStallGcsRetriesConfig{
						Enable:              true,
						InitialReqTimeout:   20 * time.Second,
						MinReqTimeout:       1500 * time.Millisecond,
						MaxReqTimeout:       1200 * time.Second,
						ReqIncreaseRate:     15,
						ReqTargetPercentile: 0.99,
					},
				},
			},
		},
		{
			name: "Test with non default chunkRetryDeadline",
			args: []string{"gcsfuse", "--chunk-retry-deadline-secs=360", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsRetries: cfg.GcsRetriesConfig{
					ChunkRetryDeadlineSecs:   360,
					ChunkTransferTimeoutSecs: 10,
					EnableMountRetries:       false,
					MaxRetryAttempts:         math.MaxInt,
					MaxRetrySleep:            30 * time.Second,
					Multiplier:               2,
					ReadStall: cfg.ReadStallGcsRetriesConfig{
						Enable:              true,
						InitialReqTimeout:   20 * time.Second,
						MinReqTimeout:       1500 * time.Millisecond,
						MaxReqTimeout:       1200 * time.Second,
						ReqIncreaseRate:     15,
						ReqTargetPercentile: 0.99,
					},
				},
			},
		},
		{
			name: "Test with enable-mount-retries explicitly true",
			args: []string{"gcsfuse", "--enable-mount-retries=true", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				GcsRetries: cfg.GcsRetriesConfig{
					ChunkRetryDeadlineSecs:   120,
					ChunkTransferTimeoutSecs: 10,
					EnableMountRetries:       true,
					MaxRetryAttempts:         math.MaxInt,
					MaxRetrySleep:            30 * time.Second,
					Multiplier:               2,
					ReadStall: cfg.ReadStallGcsRetriesConfig{
						Enable:              true,
						InitialReqTimeout:   20 * time.Second,
						MinReqTimeout:       1500 * time.Millisecond,
						MaxReqTimeout:       1200 * time.Second,
						ReqIncreaseRate:     15,
						ReqTargetPercentile: 0.99,
					},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig.GcsRetries, gotConfig.GcsRetries)
			}
		})
	}
}

func TestArgsParsing_ProfilerFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig cfg.CloudProfilerConfig
	}{
		{
			name: "Default profiler config (disabled)",
			args: []string{"gcsfuse", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       false, // Profiler is disabled by default
				Label:         "gcsfuse-0.0.0",
				Mutex:         false, // Default for --cloud-profiler-mutex
				Cpu:           true,  // Default for --cloud-profiler-cpu
				AllocatedHeap: true,  // Default for --cloud-profiler-allocated-heap
				Heap:          true,  // Default for --cloud-profiler-heap
				Goroutines:    false, // Default for --cloud-profiler-goroutines
				ServiceName:   "gcsfuse",
			},
		},
		{
			name: "Profiler enabled, sub-profilers default",
			args: []string{"gcsfuse", "--enable-cloud-profiler", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       true,
				Label:         "gcsfuse-0.0.0",
				Mutex:         false,
				Cpu:           true,
				AllocatedHeap: true,
				Heap:          true,
				Goroutines:    false,
				ServiceName:   "gcsfuse",
			},
		},
		{
			name: "Profiler enabled, all sub-profilers explicitly true and label set",
			args: []string{"gcsfuse", "--enable-cloud-profiler", "--cloud-profiler-label=v1.0.0", "--cloud-profiler-mutex=true", "--cloud-profiler-cpu=true", "--cloud-profiler-allocated-heap=true", "--cloud-profiler-heap=true", "--cloud-profiler-goroutines=true", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       true,
				Label:         "v1.0.0",
				Mutex:         true,
				Cpu:           true,
				AllocatedHeap: true,
				Heap:          true,
				Goroutines:    true,
				ServiceName:   "gcsfuse",
			},
		},
		{
			name: "Profiler enabled, all sub-profilers explicitly false",
			args: []string{"gcsfuse", "--enable-cloud-profiler", "--cloud-profiler-mutex=false", "--cloud-profiler-cpu=false", "--cloud-profiler-allocated-heap=false", "--cloud-profiler-heap=false", "--cloud-profiler-goroutines=false", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       true,
				Label:         "gcsfuse-0.0.0",
				Mutex:         false,
				Cpu:           false,
				AllocatedHeap: false,
				Heap:          false,
				Goroutines:    false,
				ServiceName:   "gcsfuse",
			},
		},
		{
			name: "Profiler explicitly disabled, some sub-profiler flags set",
			args: []string{"gcsfuse", "--enable-cloud-profiler=false", "--cloud-profiler-mutex=true", "--cloud-profiler-cpu=false", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       false, // Master switch is off
				Label:         "gcsfuse-0.0.0",
				Mutex:         true,  // Flag was parsed
				Cpu:           false, // Flag was parsed
				AllocatedHeap: true,  // Default for its flag
				Heap:          true,  // Default for its flag
				Goroutines:    false, // Default for its flag
				ServiceName:   "gcsfuse",
			},
		},
		{
			name: "Profiler enabled, custom service name set",
			args: []string{"gcsfuse", "--enable-cloud-profiler", "--cloud-profiler-service-name=custom_service", "bucket", "mountpoint"},
			expectedConfig: cfg.CloudProfilerConfig{
				Enabled:       true,
				Label:         "gcsfuse-0.0.0",
				Mutex:         false,
				Cpu:           true,
				AllocatedHeap: true,
				Heap:          true,
				Goroutines:    false,
				ServiceName:   "custom_service",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotProfilerConfig cfg.CloudProfilerConfig
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotProfilerConfig = mountInfo.config.CloudProfiler
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			if assert.NoError(t, err) {
				assert.Equal(t, tc.expectedConfig, gotProfilerConfig)
			}
		})
	}
}

func TestArgsParsing_ReadInactiveTimeoutConfig(t *testing.T) {
	tests := []struct {
		name            string
		cfgFile         string
		expectedTimeout time.Duration
	}{
		{
			name:            "default",
			cfgFile:         "empty.yaml",
			expectedTimeout: 10 * time.Second,
		},
		{
			name:            "override_default",
			cfgFile:         "override.yaml",
			expectedTimeout: 30 * time.Second,
		},
		{
			name:            "override_with_grpc",
			cfgFile:         "override_with_grpc.yaml",
			expectedTimeout: 30 * time.Second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs([]string{"gcsfuse", fmt.Sprintf("--config-file=testdata/read_config/%s", tc.cfgFile), "abc", "pqr"}, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			assert.Equal(t, tc.expectedTimeout, gotConfig.Read.InactiveStreamTimeout)
		})
	}
}

func TestArgsParsing_WorkloadInsightFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "default",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				WorkloadInsight: cfg.WorkloadInsightConfig{
					Visualize:               false,
					OutputFile:              "",
					ForwardMergeThresholdMb: 0,
				},
			},
		},
		{
			name: "visual with output file",
			args: []string{"gcsfuse", "--visualize-workload-insight=true", "--workload-insight-output-file=/tmp/insight.html", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				WorkloadInsight: cfg.WorkloadInsightConfig{
					Visualize:  true,
					OutputFile: "/tmp/insight.html",
				},
			},
		},
		{
			name: "visual without output file",
			args: []string{"gcsfuse", "--visualize-workload-insight=true", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				WorkloadInsight: cfg.WorkloadInsightConfig{
					Visualize:               true,
					OutputFile:              "",
					ForwardMergeThresholdMb: 0,
				},
			},
		},
		{
			name: "visual with forward merge threshold",
			args: []string{"gcsfuse", "--visualize-workload-insight=true", "--workload-insight-forward-merge-threshold-mb=50", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				WorkloadInsight: cfg.WorkloadInsightConfig{
					Visualize:               true,
					OutputFile:              "",
					ForwardMergeThresholdMb: 50,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			assert.Equal(t, tc.expectedConfig.WorkloadInsight, gotConfig.WorkloadInsight)
		})
	}
}

func TestArgsParsing_WorkloadInsightConfigFile(t *testing.T) {
	tests := []struct {
		name               string
		cfgFile            string
		expectedVisualize  bool
		expectedOutputFile string
	}{
		{
			name:               "default",
			cfgFile:            "empty.yaml",
			expectedVisualize:  false,
			expectedOutputFile: "",
		},
		{
			name:               "visual with output file",
			cfgFile:            "visual_with_output_file.yaml",
			expectedVisualize:  true,
			expectedOutputFile: "/tmp/insight.html",
		},
		{
			name:               "visual without output file",
			cfgFile:            "visual_without_output_file.yaml",
			expectedVisualize:  true,
			expectedOutputFile: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs([]string{"gcsfuse", fmt.Sprintf("--config-file=testdata/workload_insight_config/%s", tc.cfgFile), "abc", "pqr"}, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			assert.Equal(t, tc.expectedVisualize, gotConfig.WorkloadInsight.Visualize)
			assert.Equal(t, tc.expectedOutputFile, gotConfig.WorkloadInsight.OutputFile)
		})
	}
}

func TestMountInfoPopulation(t *testing.T) {
	testCases := []struct {
		name                    string
		cliArgs                 []string
		configFilePath          string
		validateMountInfo       func(t *testing.T, mi *mountInfo)
		expectedResolvedGid     int64
		expectedResolvedAppName string
	}{
		{
			name:    "CLI flags only",
			cliArgs: []string{"--app-name=cli-app", "--foreground", "--gid=1001"},
			validateMountInfo: func(t *testing.T, mi *mountInfo) {
				assert.Contains(t, mi.cliFlags, "app-name")
				assert.Equal(t, "cli-app", mi.cliFlags["app-name"])
				assert.Contains(t, mi.cliFlags, "foreground")
				assert.Equal(t, "true", mi.cliFlags["foreground"])
				assert.Contains(t, mi.cliFlags, "gid")
				assert.Equal(t, "1001", mi.cliFlags["gid"])
				assert.Empty(t, mi.configFileFlags)
			},
			expectedResolvedGid:     1001,
			expectedResolvedAppName: "cli-app",
		},
		{
			name:           "Config file only",
			configFilePath: "testdata/mount_info_population/config_file_only.yaml",
			validateMountInfo: func(t *testing.T, mi *mountInfo) {
				assert.NotContains(t, mi.cliFlags, "app-name")
				assert.NotContains(t, mi.cliFlags, "gid")
				assert.Contains(t, mi.configFileFlags, "app-name")
				assert.Equal(t, "config-app", mi.configFileFlags["app-name"])
				fsFlags, ok := mi.configFileFlags["file-system"].(map[string]any)
				require.True(t, ok)
				assert.Equal(t, 1002, fsFlags["gid"])
			},
			expectedResolvedGid:     1002,
			expectedResolvedAppName: "config-app",
		},
		{
			name:           "CLI flags override config file",
			cliArgs:        []string{"--app-name=cli-app-override", "--gid=1003"},
			configFilePath: "testdata/mount_info_population/cli_override_config.yaml",
			validateMountInfo: func(t *testing.T, mi *mountInfo) {
				// Check CLI flags
				assert.Equal(t, "cli-app-override", mi.cliFlags["app-name"])
				assert.Equal(t, "1003", mi.cliFlags["gid"])

				// Check config file flags
				assert.Equal(t, "config-app", mi.configFileFlags["app-name"])
				fsFlags, ok := mi.configFileFlags["file-system"].(map[string]any)
				require.True(t, ok)
				assert.Equal(t, 1002, fsFlags["gid"])
				logFlags, ok := mi.configFileFlags["logging"].(map[string]any)
				require.True(t, ok)
				assert.Equal(t, "error", logFlags["severity"])
			},
			expectedResolvedGid:     1003,               // CLI overrides config
			expectedResolvedAppName: "cli-app-override", // CLI overrides config
		},
		{
			name: "Defaults when no flags or config",
			validateMountInfo: func(t *testing.T, mi *mountInfo) {
				assert.Empty(t, mi.cliFlags)
				assert.Empty(t, mi.configFileFlags)
			},
			expectedResolvedGid:     -1, // Default value
			expectedResolvedAppName: "", // Default value
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var capturedMountInfo *mountInfo
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				capturedMountInfo = mountInfo
				return nil
			})
			require.NoError(t, err)

			args := []string{"gcsfuse"}
			if tc.configFilePath != "" {
				// Use the provided config file path from testdata.
				args = append(args, "--config-file", tc.configFilePath)
			}
			args = append(args, tc.cliArgs...)
			args = append(args, "my-bucket", "/mnt/gcs")
			cmd.SetArgs(convertToPosixArgs(args, cmd))

			require.NoError(t, cmd.Execute())

			require.NotNil(t, capturedMountInfo)
			tc.validateMountInfo(t, capturedMountInfo)
			assert.Equal(t, tc.expectedResolvedGid, capturedMountInfo.config.FileSystem.Gid)
			assert.Equal(t, tc.expectedResolvedAppName, capturedMountInfo.config.AppName)
		})
	}
}

func TestGetCliFlags(t *testing.T) {
	testCases := []struct {
		name              string
		setupFlags        func(t *testing.T, fs *pflag.FlagSet)
		backgroundMode    bool
		expectedCliFlags  map[string]string
		unexpectedCliFlag string
	}{
		{
			name:             "No flags set",
			setupFlags:       func(t *testing.T, fs *pflag.FlagSet) {},
			backgroundMode:   false,
			expectedCliFlags: map[string]string{},
		},
		{
			name: "Some flags set",
			setupFlags: func(t *testing.T, fs *pflag.FlagSet) {
				fs.String("app-name", "", "")
				require.NoError(t, fs.Set("app-name", "test-app"))
			},
			backgroundMode: false,
			expectedCliFlags: map[string]string{
				"app-name": "test-app",
			},
		},
		{
			name: "Foreground flag set in foreground mode",
			setupFlags: func(t *testing.T, fs *pflag.FlagSet) {
				fs.Bool("foreground", false, "")
				require.NoError(t, fs.Set("foreground", "true"))
			},
			backgroundMode:   false,
			expectedCliFlags: map[string]string{"foreground": "true"},
		},
		{
			name: "Foreground flag set in background mode",
			setupFlags: func(t *testing.T, fs *pflag.FlagSet) {
				fs.Bool("foreground", false, "")
				require.NoError(t, fs.Set("foreground", "true"))
			},
			backgroundMode:    true,
			expectedCliFlags:  map[string]string{},
			unexpectedCliFlag: "foreground",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.backgroundMode {
				t.Setenv(logger.GCSFuseInBackgroundMode, "true")
			}
			flagSet := pflag.NewFlagSet("test", pflag.ContinueOnError)
			tc.setupFlags(t, flagSet)

			cliFlags := getCliFlags(flagSet)

			assert.Equal(t, tc.expectedCliFlags, cliFlags)
			if tc.unexpectedCliFlag != "" {
				_, ok := cliFlags[tc.unexpectedCliFlag]
				assert.False(t, ok, "unexpected flag %q found", tc.unexpectedCliFlag)
			}
		})
	}
}

func TestGetConfigFileFlags(t *testing.T) {
	testCases := []struct {
		name      string
		defaults  map[string]any
		filePath  string
		noFile    bool
		expected  map[string]any
		expectNil bool
	}{
		{
			name:      "No config file",
			noFile:    true,
			expectNil: true,
		},
		{
			name:     "Empty config file",
			defaults: map[string]any{"key1": "default"},
			filePath: "testdata/get_config_file_flags/empty.yaml",
			expected: map[string]any{},
		},
		{
			name:     "Default values are ignored",
			defaults: map[string]any{"default_key": "default_value"},
			filePath: "testdata/get_config_file_flags/simple_values.yaml",
			expected: map[string]any{"key1": "value1", "key2": 123},
		},
		{
			name:     "Config file with nested values",
			filePath: "testdata/get_config_file_flags/nested_values.yaml",
			expected: map[string]any{
				"logging": map[string]any{
					"file-path": "/var/log/gcsfuse.log",
					"format":    "json",
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			inputViper := viper.New()

			if !tc.noFile {
				// Set defaults on the input viper to simulate the real scenario
				for key, value := range tc.defaults {
					inputViper.SetDefault(key, value)
				}

				// Configure viper to use the testdata file and read it
				inputViper.SetConfigFile(tc.filePath)
				inputViper.SetConfigType("yaml") // Ensure inputViper also knows the config type
				require.NoError(t, inputViper.ReadInConfig())
			}

			got := getConfigFileFlags(inputViper)

			if tc.expectNil {
				assert.Nil(t, got)
			} else {
				assert.Equal(t, tc.expected, got)
			}
		})
	}
}

func TestArgsParsing_DummyIOFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedConfig *cfg.Config
	}{
		{
			name: "default",
			args: []string{"gcsfuse", "abc", "pqr"},
			expectedConfig: &cfg.Config{
				DummyIo: cfg.DummyIoConfig{
					Enable:        false,
					ReaderLatency: 0,
					PerMbLatency:  0,
				},
			},
		},
		{
			name: "normal",
			args: []string{"gcsfuse", "--dummy-io-reader-latency=150ms", "--dummy-io-per-mb-latency=20ms", "--enable-dummy-io", "pqr"},
			expectedConfig: &cfg.Config{
				DummyIo: cfg.DummyIoConfig{
					Enable:        true,
					ReaderLatency: 150 * time.Millisecond,
					PerMbLatency:  20 * time.Millisecond,
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs(tc.args, cmd))

			err = cmd.Execute()

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedConfig.DummyIo, gotConfig.DummyIo)
		})
	}
}

func TestArgsParsing_DummyIOConfigFile(t *testing.T) {
	tests := []struct {
		name           string
		cfgFile        string
		expectedConfig *cfg.Config
	}{
		{
			name:    "default",
			cfgFile: "empty_file.yaml",
			expectedConfig: &cfg.Config{
				DummyIo: cfg.DummyIoConfig{
					Enable:        false,
					ReaderLatency: 0,
					PerMbLatency:  0,
				},
			},
		},
		{
			name:    "normal",
			cfgFile: "valid_config.yaml",
			expectedConfig: &cfg.Config{
				DummyIo: cfg.DummyIoConfig{
					Enable:        true,
					ReaderLatency: 150 * time.Millisecond,
					PerMbLatency:  20 * time.Millisecond,
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotConfig *cfg.Config
			cmd, err := newRootCmd(func(mountInfo *mountInfo, _, _ string) error {
				gotConfig = mountInfo.config
				return nil
			})
			require.Nil(t, err)
			cmd.SetArgs(convertToPosixArgs([]string{"gcsfuse", fmt.Sprintf("--config-file=testdata/%s", tc.cfgFile), "abc", "pqr"}, cmd))

			err = cmd.Execute()

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedConfig.DummyIo, gotConfig.DummyIo)
		})
	}
}

func TestArgParsing_ConfigFileOverridesFlagOptimizations(t *testing.T) {
	testCases := []struct {
		name          string
		configContent string
		args          []string
		validate      func(*testing.T, *mountInfo)
	}{
		{
			name: "machine_type_optimization_respects_config_file",
			configContent: `write:
  global-max-blocks: 123
`,
			args: []string{"--machine-type=a3-highgpu-8g"},
			validate: func(t *testing.T, mi *mountInfo) {
				assert.Equal(t, int64(123), mi.config.Write.GlobalMaxBlocks, "Should respect config file value 123, not optimize to 1600")
				assert.True(t, mi.viperConfig.IsSet("write.global-max-blocks"), "ViperConfig.IsSet should be true for write.global-max-blocks")
				assert.True(t, mi.config.ImplicitDirs, "Should optimize implicit-dirs to true based on machine-type")
				assert.False(t, mi.viperConfig.IsSet("implicit-dirs"))
			},
		},
		{
			name: "profile_optimization_respects_config_file",
			configContent: `implicit-dirs: false
`,
			args: []string{"--profile=" + cfg.ProfileAIMLTraining},
			validate: func(t *testing.T, mi *mountInfo) {
				assert.False(t, mi.config.ImplicitDirs, "Should respect config file value false, not optimize to true")
				assert.True(t, mi.viperConfig.IsSet("implicit-dirs"), "ViperConfig.IsSet should be true for implicit-dirs")
				assert.Equal(t, int64(testMaxSupportedTTLInSeconds), mi.config.MetadataCache.TtlSecs, "Should optimize metadata-cache.ttl-secs to -1 based on profile")
				assert.False(t, mi.viperConfig.IsSet("metadata-cache.ttl-secs"))
			},
		},
		{
			name: "machine_type_in_config_file_respects_other_config_file_configurations",
			configContent: `
machine-type: a3-highgpu-8g
write:
  global-max-blocks: 123`,
			validate: func(t *testing.T, mi *mountInfo) {
				assert.Equal(t, int64(123), mi.config.Write.GlobalMaxBlocks, "Should respect config file value 123, not optimize to 1600")
				assert.True(t, mi.viperConfig.IsSet("write.global-max-blocks"), "ViperConfig.IsSet should be true for write.global-max-blocks")
				assert.True(t, mi.config.ImplicitDirs, "Should optimize implicit-dirs to true based on machine-type")
				assert.False(t, mi.viperConfig.IsSet("implicit-dirs"))
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			configFile := createTempConfigFile(t, tc.configContent)
			defer os.Remove(configFile)
			var capturedMountInfo *mountInfo
			cmd, err := newRootCmd(func(mi *mountInfo, _, _ string) error {
				capturedMountInfo = mi
				return nil
			})
			require.NoError(t, err)
			cmdArgs := append([]string{"gcsfuse", "--config-file=" + configFile}, tc.args...)
			cmdArgs = append(cmdArgs, "bucket", "mountpoint")
			cmd.SetArgs(convertToPosixArgs(cmdArgs, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			require.NotNil(t, capturedMountInfo)
			tc.validate(t, capturedMountInfo)
		})
	}
}

func TestArgParsing_CliFlagsOverridesFlagOptimizations(t *testing.T) {
	testCases := []struct {
		name     string
		args     []string
		validate func(*testing.T, *mountInfo)
	}{
		{
			name: "machine_type_optimization_respects_cli_flag",
			args: []string{"--machine-type=a3-highgpu-8g", "--write-global-max-blocks=123"},
			validate: func(t *testing.T, mi *mountInfo) {
				assert.Equal(t, int64(123), mi.config.Write.GlobalMaxBlocks, "Should respect CLI value 123, not optimize to 1600")
				assert.True(t, mi.viperConfig.IsSet("write.global-max-blocks"), "ViperConfig.IsSet should be true for write.global-max-blocks")
				assert.True(t, mi.config.ImplicitDirs, "Should optimize implicit-dirs to true based on machine-type")
				assert.False(t, mi.viperConfig.IsSet("implicit-dirs"))
			},
		},
		{
			name: "profile_optimization_respects_cli_flag",
			args: []string{"--profile=" + cfg.ProfileAIMLTraining, "--implicit-dirs=false"},
			validate: func(t *testing.T, mi *mountInfo) {
				assert.False(t, mi.config.ImplicitDirs, "Should respect CLI value false, not optimize to true")
				assert.True(t, mi.viperConfig.IsSet("implicit-dirs"), "ViperConfig.IsSet should be true for implicit-dirs")
				assert.Equal(t, int64(testMaxSupportedTTLInSeconds), mi.config.MetadataCache.TtlSecs, "Should optimize metadata-cache.ttl-secs to -1 based on profile")
				assert.False(t, mi.viperConfig.IsSet("metadata-cache.ttl-secs"))
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var capturedMountInfo *mountInfo
			cmd, err := newRootCmd(func(mi *mountInfo, _, _ string) error {
				capturedMountInfo = mi
				return nil
			})
			require.NoError(t, err)
			cmdArgs := append([]string{"gcsfuse"}, tc.args...)
			cmdArgs = append(cmdArgs, "bucket", "mountpoint")
			cmd.SetArgs(convertToPosixArgs(cmdArgs, cmd))

			err = cmd.Execute()

			require.NoError(t, err)
			require.NotNil(t, capturedMountInfo)
			tc.validate(t, capturedMountInfo)
		})
	}
}

func executeRootCmdForTest(t *testing.T, argv []string) (*mountInfo, string, string) {
	t.Helper()
	var info *mountInfo
	var bucket, mountPoint string
	cmd, err := newRootCmd(func(mi *mountInfo, b, mp string) error {
		info = mi
		bucket = b
		mountPoint = mp
		return nil
	})
	require.NoError(t, err)
	cmd.SetArgs(convertToPosixArgs(argv, cmd))
	require.NoError(t, cmd.Execute())
	require.NotNil(t, info)
	return info, bucket, mountPoint
}

func TestDaemonArgs(t *testing.T) {
	testCases := []struct {
		name        string
		origArgs    []string
		dashTailLen int
		expected    []string
	}{
		{
			name:     "no_explicit_foreground_flag",
			origArgs: []string{"my-bucket", "./mnt"},
			expected: []string{"my-bucket", "./mnt", "--foreground"},
		},
		{
			name:     "explicit_foreground_false_overridden_by_trailing_foreground",
			origArgs: []string{"--foreground=false", "my-bucket", "./mnt"},
			expected: []string{"--foreground=false", "my-bucket", "./mnt", "--foreground"},
		},
		{
			name:        "dash_dash_terminator_without_foreground_flag",
			origArgs:    []string{"--", "my-bucket", "./mnt"},
			dashTailLen: 3,
			expected:    []string{"--foreground", "--", "my-bucket", "./mnt"},
		},
		{
			name:        "dash_dash_terminator_with_foreground_false",
			origArgs:    []string{"--foreground=false", "--", "my-bucket", "./mnt"},
			dashTailLen: 3,
			expected:    []string{"--foreground=false", "--foreground", "--", "my-bucket", "./mnt"},
		},
		{
			name:        "dash_dash_between_bucket_and_mount_point",
			origArgs:    []string{"--foreground=false", "my-bucket", "--", "./mnt"},
			dashTailLen: 2,
			expected:    []string{"--foreground=false", "my-bucket", "--foreground", "--", "./mnt"},
		},
		{
			name:     "flag_value_is_dash_dash_without_terminator",
			origArgs: []string{"--app-name", "--", "my-bucket", "./mnt"},
			expected: []string{"--app-name", "--", "my-bucket", "./mnt", "--foreground"},
		},
		{
			name:        "flag_value_is_dash_dash_with_real_terminator",
			origArgs:    []string{"--app-name", "--", "--foreground=false", "--", "my-bucket", "./mnt"},
			dashTailLen: 3,
			expected:    []string{"--app-name", "--", "--foreground=false", "--foreground", "--", "my-bucket", "./mnt"},
		},
		{
			name:     "trailing_foreground_false_after_mount_point",
			origArgs: []string{"my-bucket", "./mnt", "--foreground=false"},
			expected: []string{"my-bucket", "./mnt", "--foreground=false", "--foreground"},
		},
		{
			name:        "trailing_dash_dash_with_no_args_after",
			origArgs:    []string{"--foreground=false", "my-bucket", "./mnt", "--"},
			dashTailLen: 1,
			expected:    []string{"--foreground=false", "my-bucket", "./mnt", "--foreground", "--"},
		},
		{
			name:        "dynamic_mount_with_dash_dash",
			origArgs:    []string{"--foreground=false", "--", "./mnt"},
			dashTailLen: 2,
			expected:    []string{"--foreground=false", "--foreground", "--", "./mnt"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := daemonArgs(tc.origArgs, tc.dashTailLen)

			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestDaemonChild_ForegroundFlagOverrides(t *testing.T) {
	yamlForegroundFalse := createTempConfigFile(t, "foreground: false\n")

	testCases := []struct {
		name             string
		parentArgs       []string
		expectedParentFg bool
	}{
		{
			name:       "no_explicit_foreground_flag",
			parentArgs: []string{"gcsfuse", "my-bucket", "mnt"},
		},
		{
			name:       "double_hyphen_foreground_false",
			parentArgs: []string{"gcsfuse", "--foreground=false", "my-bucket", "mnt"},
		},
		{
			name:       "single_hyphen_foreground_false",
			parentArgs: []string{"gcsfuse", "-foreground=false", "my-bucket", "mnt"},
		},
		{
			name:             "explicit_foreground_true",
			parentArgs:       []string{"gcsfuse", "--foreground=true", "my-bucket", "mnt"},
			expectedParentFg: true,
		},
		{
			name:       "repeated_foreground_flags_ending_in_false",
			parentArgs: []string{"gcsfuse", "--foreground=true", "--foreground=false", "my-bucket", "mnt"},
		},
		{
			name:       "repeated_bare_foreground_then_false",
			parentArgs: []string{"gcsfuse", "--foreground", "--foreground=false", "my-bucket", "mnt"},
		},
		{
			name:       "trailing_foreground_false_after_mount_point",
			parentArgs: []string{"gcsfuse", "my-bucket", "mnt", "--foreground=false"},
		},
		{
			name:       "yaml_foreground_false_without_cli_flag",
			parentArgs: []string{"gcsfuse", "--config-file=" + yamlForegroundFalse, "my-bucket", "mnt"},
		},
		{
			name:       "yaml_foreground_false_with_cli_foreground_false",
			parentArgs: []string{"gcsfuse", "--config-file=" + yamlForegroundFalse, "--foreground=false", "my-bucket", "mnt"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parentInfo, parentBucket, parentMountPoint := executeRootCmdForTest(t, tc.parentArgs)
			assert.Equal(t, tc.expectedParentFg, parentInfo.config.Foreground)

			childArgv := append([]string{"gcsfuse"}, daemonArgs(tc.parentArgs[1:], parentInfo.dashTailLen)...)
			childInfo, childBucket, childMountPoint := executeRootCmdForTest(t, childArgv)

			assert.True(t, childInfo.config.Foreground)
			assert.Equal(t, parentBucket, childBucket)
			assert.Equal(t, parentMountPoint, childMountPoint)
		})
	}
}

func TestDaemonChild_DashTerminatorAndFlags(t *testing.T) {
	testCases := []struct {
		name             string
		parentArgs       []string
		expectedBucket   string
		expectedAppName  string
		expectedFuseOpts []string
	}{
		{
			name:           "dash_dash_terminator_without_foreground_flag",
			parentArgs:     []string{"gcsfuse", "--", "my-bucket", "mnt"},
			expectedBucket: "my-bucket",
		},
		{
			name:             "foreground_false_with_dash_dash_and_fuse_opts",
			parentArgs:       []string{"gcsfuse", "--foreground=false", "-o", "ro,allow_other", "--", "my-bucket", "mnt"},
			expectedBucket:   "my-bucket",
			expectedFuseOpts: []string{"ro", "allow_other"},
		},
		{
			name:           "dash_dash_between_bucket_and_mount_point",
			parentArgs:     []string{"gcsfuse", "--foreground=false", "my-bucket", "--", "mnt"},
			expectedBucket: "my-bucket",
		},
		{
			name:           "trailing_dash_dash_with_no_args_after",
			parentArgs:     []string{"gcsfuse", "--foreground=false", "my-bucket", "mnt", "--"},
			expectedBucket: "my-bucket",
		},
		{
			name:            "trailing_flags_after_mount_point",
			parentArgs:      []string{"gcsfuse", "my-bucket", "mnt", "--app-name=testapp", "--foreground=false"},
			expectedBucket:  "my-bucket",
			expectedAppName: "testapp",
		},
		{
			name:            "flag_value_is_dash_dash_without_terminator",
			parentArgs:      []string{"gcsfuse", "--app-name", "--", "my-bucket", "mnt"},
			expectedBucket:  "my-bucket",
			expectedAppName: "--",
		},
		{
			name:            "flag_value_is_dash_dash_followed_by_foreground_false",
			parentArgs:      []string{"gcsfuse", "--app-name", "--", "--foreground=false", "my-bucket", "mnt"},
			expectedBucket:  "my-bucket",
			expectedAppName: "--",
		},
		{
			name:            "flag_value_is_dash_dash_with_real_terminator",
			parentArgs:      []string{"gcsfuse", "--app-name", "--", "--foreground=false", "--", "my-bucket", "mnt"},
			expectedBucket:  "my-bucket",
			expectedAppName: "--",
		},
		{
			name:           "dynamic_mount_with_dash_dash",
			parentArgs:     []string{"gcsfuse", "--foreground=false", "--", "mnt"},
			expectedBucket: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parentInfo, parentBucket, parentMountPoint := executeRootCmdForTest(t, tc.parentArgs)
			assert.False(t, parentInfo.config.Foreground)
			assert.Equal(t, tc.expectedBucket, parentBucket)

			childArgv := append([]string{"gcsfuse"}, daemonArgs(tc.parentArgs[1:], parentInfo.dashTailLen)...)
			childInfo, childBucket, childMountPoint := executeRootCmdForTest(t, childArgv)

			assert.True(t, childInfo.config.Foreground)
			assert.Equal(t, tc.expectedBucket, childBucket)
			assert.Equal(t, parentMountPoint, childMountPoint)
			if tc.expectedAppName != "" {
				assert.Equal(t, tc.expectedAppName, childInfo.config.AppName)
			}
			if len(tc.expectedFuseOpts) > 0 {
				assert.Equal(t, tc.expectedFuseOpts, childInfo.config.FileSystem.FuseOptions)
			}
		})
	}
}

func TestDaemonChild_RelativeMountPointResolution(t *testing.T) {
	testCases := []struct {
		name           string
		parentDirName  string
		mountPointArg  string
		expectedSuffix string
	}{
		{
			name:           "simple_relative_mount_point",
			parentDirName:  "demo",
			mountPointArg:  "mnt",
			expectedSuffix: "demo/mnt",
		},
		{
			name:           "parent_dir_with_trailing_space",
			parentDirName:  "demo ",
			mountPointArg:  "mnt",
			expectedSuffix: "demo /mnt",
		},
		{
			name:           "parent_dir_with_trailing_space_and_dot_slash",
			parentDirName:  "demo ",
			mountPointArg:  "./mnt",
			expectedSuffix: "demo /mnt",
		},
		{
			name:           "parent_dir_with_trailing_space_and_current_dir",
			parentDirName:  "demo ",
			mountPointArg:  ".",
			expectedSuffix: "demo ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			baseDir := t.TempDir()
			parentDir := filepath.Join(baseDir, tc.parentDirName)
			require.NoError(t, os.MkdirAll(filepath.Join(parentDir, "mnt"), 0755))

			t.Chdir(parentDir)

			parentArgs := []string{"gcsfuse", "--foreground=false", "my-bucket", tc.mountPointArg}
			parentInfo, _, parentMountPoint := executeRootCmdForTest(t, parentArgs)
			assert.Equal(t, filepath.Join(baseDir, tc.expectedSuffix), parentMountPoint)

			// Simulate daemonize.Run changing working directory to "/" while
			// forwarding GCSFUSE_PARENT_PROCESS_DIR from the parent.
			t.Setenv(util.GCSFUSE_PARENT_PROCESS_DIR, parentDir)
			t.Chdir("/")

			childArgv := append([]string{"gcsfuse"}, daemonArgs(parentArgs[1:], parentInfo.dashTailLen)...)
			childInfo, _, childMountPoint := executeRootCmdForTest(t, childArgv)

			assert.True(t, childInfo.config.Foreground)
			assert.Equal(t, parentMountPoint, childMountPoint)
		})
	}
}

func TestMount_RefusesRecursiveDaemonize(t *testing.T) {
	t.Setenv(logger.GCSFuseInBackgroundMode, "true")
	t.Setenv(logger.MountUUIDEnvKey, "test-mount-uuid")
	mi := &mountInfo{
		config: &cfg.Config{
			Foreground: false,
			Logging:    cfg.DefaultLoggingConfig(),
		},
	}

	err := Mount(mi, "my-bucket", "/tmp/mnt")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "refusing to recursively daemonize")
}
