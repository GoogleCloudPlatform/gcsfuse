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
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"github.com/stretchr/testify/assert"
)

func TestGetFuseMountConfig_MountOptionsFormattedCorrectly(t *testing.T) {
	testCases := []struct {
		name                string
		inputFuseOptions    []string
		expectedFuseOptions map[string]string
		wantReadOnly        bool
	}{
		{
			name:                "read-only in comma-separated options",
			inputFuseOptions:    []string{"nodev,ro"},
			expectedFuseOptions: map[string]string{"nodev": "", "ro": ""},
			wantReadOnly:        true,
		},
		{
			name:                "read-only in repeated options",
			inputFuseOptions:    []string{"ro", "nodev"},
			expectedFuseOptions: map[string]string{"nodev": "", "ro": ""},
			wantReadOnly:        true,
		},
		{
			name:                "conflicting flags suppress cleanup without changing FUSE options",
			inputFuseOptions:    []string{"ro", "rw"},
			expectedFuseOptions: map[string]string{"ro": "", "rw": ""},
			wantReadOnly:        true,
		},
		{
			name:             "Fuse options input with comma [legacy flag format].",
			inputFuseOptions: []string{"rw,nodev", "user=jacobsa,noauto"},
			expectedFuseOptions: map[string]string{
				"noauto": "",
				"nodev":  "",
				"rw":     "",
				"user":   "jacobsa",
			},
		},
		{
			name:             "Fuse options input without comma [new config format].",
			inputFuseOptions: []string{"rw", "nodev", "user=jacobsa", "noauto"},
			expectedFuseOptions: map[string]string{
				"noauto": "",
				"nodev":  "",
				"rw":     "",
				"user":   "jacobsa",
			},
		},
	}

	fsName := "mybucket"
	for _, tc := range testCases {
		newConfig := &cfg.Config{
			FileSystem: cfg.FileSystemConfig{
				FuseOptions: tc.inputFuseOptions,
			},
		}

		options, readOnly := parseFuseOptions(newConfig.FileSystem.FuseOptions)
		assert.Equal(t, tc.wantReadOnly, readOnly, tc.name)
		fuseMountCfg := getFuseMountConfig(fsName, newConfig, options)

		assert.Equal(t, fsName, fuseMountCfg.FSName)
		assert.Equal(t, "gcsfuse", fuseMountCfg.Subtype)
		assert.Equal(t, "gcsfuse", fuseMountCfg.VolumeName)
		assert.Equal(t, tc.expectedFuseOptions, fuseMountCfg.Options)
		assert.True(t, fuseMountCfg.EnableParallelDirOps) // Default true unless explicitly disabled
	}
}

func TestGetFuseMountConfig_LoggerInitializationInFuse(t *testing.T) {
	testCases := []struct {
		name                  string
		gcsFuseLogLevel       string
		shouldInitializeTrace bool
		shouldInitializeError bool
	}{
		{
			name:                  "GcsFuseOffLogLevelShouldNotInitializeAnyLogger",
			gcsFuseLogLevel:       "OFF",
			shouldInitializeTrace: false,
			shouldInitializeError: false,
		},
		{
			name:                  "GcsFuseErrorLogLevelShouldInitializeErrorLoggerOnly",
			gcsFuseLogLevel:       "ERROR",
			shouldInitializeTrace: false,
			shouldInitializeError: true,
		},
		{
			name:                  "GcsFuseDebugLogLevelShouldInitializeErrorLoggerOnly",
			gcsFuseLogLevel:       "DEBUG",
			shouldInitializeTrace: false,
			shouldInitializeError: true,
		},
		{
			name:                  "GcsFuseTraceLogLevelShouldInitializeBothLogger",
			gcsFuseLogLevel:       "TRACE",
			shouldInitializeTrace: true,
			shouldInitializeError: true,
		},
	}

	fsName := "mybucket"
	for _, tc := range testCases {
		newConfig := &cfg.Config{
			Logging: cfg.LoggingConfig{
				Severity: cfg.LogSeverity(tc.gcsFuseLogLevel),
			},
		}

		fuseMountCfg := getFuseMountConfig(fsName, newConfig, nil)

		assert.Equal(t, tc.shouldInitializeError, fuseMountCfg.ErrorLogger != nil)
		assert.Equal(t, tc.shouldInitializeTrace, fuseMountCfg.DebugLogger != nil)
	}
}

func TestGetFuseMountConfig_EnableReaddirplus(t *testing.T) {
	testCases := []struct {
		name              string
		enableReaddirplus bool
		expectedValue     bool
	}{
		{
			name:              "ExperimentalEnableReaddirplusFlagFalse",
			enableReaddirplus: false,
			expectedValue:     false,
		},
		{
			name:              "ExperimentalEnableReaddirplusFlagTrue",
			enableReaddirplus: true,
			expectedValue:     true,
		},
	}

	fsName := "mybucket"
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			newConfig := &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					ExperimentalEnableReaddirplus: tc.enableReaddirplus,
				},
			}

			fuseMountCfg := getFuseMountConfig(fsName, newConfig, nil)

			assert.Equal(t, tc.expectedValue, fuseMountCfg.EnableReaddirplus)
		})
	}
}

func TestGetFuseMountConfig_MaxPagesAndMaxWrite(t *testing.T) {
	testCases := []struct {
		name                 string
		enableKernelReader   bool
		fuseMaxRequestSizeKb int64
		fuseMaxWriteSizeKb   int64
		expectedMaxPages     uint16
		expectedMaxWrite     uint32
	}{
		{
			name:                 "KernelReaderEnabled_RequestSizeGreaterThanWriteSize_NoCapping",
			enableKernelReader:   true,
			fuseMaxRequestSizeKb: 16384,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(16384)),
			expectedMaxWrite:     uint32(util.MiB),
		},
		{
			name:                 "KernelReaderEnabled_RequestSizeLessThanWriteSize_Capped",
			enableKernelReader:   true,
			fuseMaxRequestSizeKb: 512,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(512)),
			expectedMaxWrite:     uint32(512 * 1024),
		},
		{
			name:                 "KernelReaderEnabled_RequestSizeEqualToWriteSize",
			enableKernelReader:   true,
			fuseMaxRequestSizeKb: 1024,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(1024)),
			expectedMaxWrite:     uint32(util.MiB),
		},
		{
			name:                 "KernelReaderDisabled_RequestSizeGreaterThanWriteSize_NoCapping",
			enableKernelReader:   false,
			fuseMaxRequestSizeKb: 16384,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(1024)),
			expectedMaxWrite:     uint32(util.MiB),
		},
		{
			name:                 "KernelReaderDisabled_RequestSizeLessThanWriteSize_NoCapping",
			enableKernelReader:   false,
			fuseMaxRequestSizeKb: 512,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(1024)),
			expectedMaxWrite:     uint32(util.MiB),
		},
		{
			name:                 "KernelReaderDisabled_RequestSizeEqualToWriteSize",
			enableKernelReader:   false,
			fuseMaxRequestSizeKb: 1024,
			fuseMaxWriteSizeKb:   1024,
			expectedMaxPages:     uint16(cfg.MaxPagesForRequestSizeKb(1024)),
			expectedMaxWrite:     uint32(util.MiB),
		},
	}

	fsName := "mybucket"
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			newConfig := &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					EnableKernelReader:   tc.enableKernelReader,
					FuseMaxRequestSizeKb: tc.fuseMaxRequestSizeKb,
					FuseMaxWriteSizeKb:   tc.fuseMaxWriteSizeKb,
				},
			}

			fuseMountCfg := getFuseMountConfig(fsName, newConfig, nil)

			assert.Equal(t, tc.expectedMaxPages, fuseMountCfg.MaxPages)
			assert.Equal(t, tc.expectedMaxWrite, fuseMountCfg.MaxWrite)
		})
	}
}

func TestGetFuseMountConfig_NumReaders(t *testing.T) {
	testCases := []struct {
		name               string
		fuseNumReaders     int64
		expectedNumReaders int
	}{
		{
			name:               "SingleReader",
			fuseNumReaders:     1,
			expectedNumReaders: 1,
		},
		{
			name:               "MultipleReaders",
			fuseNumReaders:     8,
			expectedNumReaders: 8,
		},
	}

	fsName := "mybucket"
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			newConfig := &cfg.Config{
				FileSystem: cfg.FileSystemConfig{
					FuseNumReaders: tc.fuseNumReaders,
				},
			}

			fuseMountCfg := getFuseMountConfig(fsName, newConfig, nil)

			assert.Equal(t, tc.expectedNumReaders, fuseMountCfg.NumReaders)
		})
	}
}
