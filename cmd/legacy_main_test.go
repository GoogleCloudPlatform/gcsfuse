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
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/cfg/pb"
	"github.com/googlecloudplatform/gcsfuse/v4/common"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
)

func Test_Main(t *testing.T) {
	suite.Run(t, new(MainTest))
}

////////////////////////////////////////////////////////////////////////
// Boilerplate
////////////////////////////////////////////////////////////////////////

type MainTest struct {
	suite.Suite
}

func (t *MainTest) TestCreateStorageHandle() {
	newConfig := &cfg.Config{
		GcsConnection: cfg.GcsConnectionConfig{ClientProtocol: cfg.HTTP1},
		GcsAuth:       cfg.GcsAuthConfig{KeyFile: "testdata/test_creds.json"},
	}

	storageHandle, err := createStorageHandle(newConfig, "AppName", "", metrics.NewNoopMetrics(), false, false)

	assert.Nil(t.T(), err)
	assert.NotNil(t.T(), storageHandle)
}

func (t *MainTest) TestCreateStorageHandle_WithClientProtocolAsGRPC() {
	newConfig := &cfg.Config{
		GcsConnection: cfg.GcsConnectionConfig{ClientProtocol: cfg.GRPC},
		GcsAuth:       cfg.GcsAuthConfig{KeyFile: "testdata/test_creds.json"},
	}

	storageHandle, err := createStorageHandle(newConfig, "AppName", "", metrics.NewNoopMetrics(), false, false)

	assert.Nil(t.T(), err)
	assert.NotNil(t.T(), storageHandle)
}

func (t *MainTest) TestCreateStorageHandle_WithClientProtocolAsGRPCIsGKE() {
	newConfig := &cfg.Config{
		GcsConnection: cfg.GcsConnectionConfig{ClientProtocol: cfg.GRPC},
		GcsAuth:       cfg.GcsAuthConfig{KeyFile: "testdata/test_creds.json"},
	}

	storageHandle, err := createStorageHandle(newConfig, "AppName", "", metrics.NewNoopMetrics(), true, false)

	assert.Nil(t.T(), err)
	assert.NotNil(t.T(), storageHandle)
}

func (t *MainTest) TestGetUserAgentWhenMetadataImageTypeEnvVarIsSet() {
	t.T().Setenv("GCSFUSE_METADATA_IMAGE_TYPE", "DLVM")
	mountConfig := &cfg.Config{}

	userAgent := getUserAgent("AppName", getConfigForUserAgent(mountConfig), "testFS-123")

	expectedUserAgent := strings.TrimSpace(fmt.Sprintf("gcsfuse/%s AppName (GPN:gcsfuse-DLVM) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion()))
	assert.Equal(t.T(), expectedUserAgent, userAgent)
}

func (t *MainTest) TestGetUserAgentWhenMetadataImageTypeEnvVarIsNotSet() {
	mountConfig := &cfg.Config{}

	userAgent := getUserAgent("AppName", getConfigForUserAgent(mountConfig), "testFS-123")

	expectedUserAgent := strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion()))
	assert.Equal(t.T(), expectedUserAgent, userAgent)
}

func (t *MainTest) TestGetUserAgentConfigWithNoFileCache() {
	mountConfig := &cfg.Config{}

	userAgent := getUserAgent("AppName", getConfigForUserAgent(mountConfig), "testFS-123")

	expectedUserAgent := strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion()))
	assert.Equal(t.T(), expectedUserAgent, userAgent)
}

func (t *MainTest) TestGetUserAgentConfig() {
	testCases := []struct {
		name              string
		mountConfig       *cfg.Config
		expectedUserAgent string
	}{
		{
			name: "Config with file cache disabled when cache dir is given but maxsize is set 0.",
			mountConfig: &cfg.Config{
				CacheDir: "//tmp//folder//",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb: 0,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache disabled where maxsize is set but cache dir is not set.",
			mountConfig: &cfg.Config{
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb: -1,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache enabled but random read disabled.",
			mountConfig: &cfg.Config{
				CacheDir: "//tmp//folder//",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb: -1,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache and random read enabled.",
			mountConfig: &cfg.Config{
				CacheDir: "//tmp//folder//",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:             -1,
					CacheFileForRangeRead: true,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:1:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache disabled and enable parallel downloads set.",
			mountConfig: &cfg.Config{
				CacheDir: "",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:               -1,
					EnableParallelDownloads: true,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache and parallel downloads enabled.",
			mountConfig: &cfg.Config{
				CacheDir: "/cache/path",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:               -1,
					EnableParallelDownloads: true,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:0:1:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "Config with file cache, random reads and parallel downloads enabled.",
			mountConfig: &cfg.Config{
				CacheDir: "/cache/path",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:               -1,
					CacheFileForRangeRead:   true,
					EnableParallelDownloads: true,
				},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:1:1:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "streaming_writes_enabled",
			mountConfig: &cfg.Config{
				CacheDir: "/cache/path",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:               -1,
					CacheFileForRangeRead:   false,
					EnableParallelDownloads: true,
				},
				Write: cfg.WriteConfig{EnableStreamingWrites: true},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:0:1:1:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "streaming_writes_disabled",
			mountConfig: &cfg.Config{
				CacheDir: "/cache/path",
				FileCache: cfg.FileCacheConfig{
					MaxSizeMb:               -1,
					CacheFileForRangeRead:   true,
					EnableParallelDownloads: false,
				},
				Write: cfg.WriteConfig{EnableStreamingWrites: false},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:1:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "buffered_read_enabled",
			mountConfig: &cfg.Config{
				Read: cfg.ReadConfig{EnableBufferedRead: true},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:1:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "buffered_read_disabled",
			mountConfig: &cfg.Config{
				Read: cfg.ReadConfig{EnableBufferedRead: false},
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "file_cache_enabled_and_buffered_read_enabled",
			mountConfig: &cfg.Config{
				CacheDir:  "/cache/path",
				FileCache: cfg.FileCacheConfig{MaxSizeMb: -1},
				Read:      cfg.ReadConfig{EnableBufferedRead: true},
			},
			// Note: getConfigForUserAgent runs before config rationalization, which
			// would disable buffered-read when file-cache is enabled.
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:1:0:0:0:1:0) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "profile_enabled_aiml_training",
			mountConfig: &cfg.Config{
				Profile: cfg.ProfileAIMLTraining,
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:1) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "profile_enabled_aiml_serving",
			mountConfig: &cfg.Config{
				Profile: cfg.ProfileAIMLServing,
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:1) (mount-id:testFS-123)", common.GetVersion())),
		},
		{
			name: "profile_enabled_aiml_checkpointing",
			mountConfig: &cfg.Config{
				Profile: cfg.ProfileAIMLCheckpointing,
			},
			expectedUserAgent: strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-AppName) (Cfg:0:0:0:0:0:1) (mount-id:testFS-123)", common.GetVersion())),
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			userAgent := getUserAgent("AppName", getConfigForUserAgent(tc.mountConfig), "testFS-123")

			assert.Equal(t, tc.expectedUserAgent, userAgent)
		})
	}
}

func (t *MainTest) TestGetUserAgentWhenMetadataImageTypeEnvVarSetAndAppNameNotSet() {
	t.T().Setenv("GCSFUSE_METADATA_IMAGE_TYPE", "DLVM")
	expectedUserAgent := strings.TrimSpace(fmt.Sprintf("gcsfuse/%s (GPN:gcsfuse-DLVM) (Cfg:0:0:0:0:0:0) (mount-id:testFS-123)", common.GetVersion()))
	mountConfig := &cfg.Config{}

	userAgent := getUserAgent("", getConfigForUserAgent(mountConfig), "testFS-123")

	assert.Equal(t.T(), expectedUserAgent, userAgent)
}

func (t *MainTest) TestCallListRecursiveOnExistingDirectory() {
	// Set up a mini file-system to test on.
	rootdir, err := os.MkdirTemp("/tmp", "TestCallListRecursive-*")
	if err != nil {
		t.T().Fatalf("Failed to set up test. error = %v", err)
	}
	defer os.RemoveAll(rootdir)

	_, err = os.CreateTemp(rootdir, "abc-*.txt")
	if err != nil {
		t.T().Fatalf("Failed to set up test. error = %v", err)
	}
	err = callListRecursive(rootdir)

	assert.Nil(t.T(), err)
}

func (t *MainTest) TestCallListRecursiveOnNonExistingDirectory() {
	// Set up a mini file-system to test on, which must fail.
	rootdir := "/path/to/non/existing/directory"

	err := callListRecursive(rootdir)

	assert.ErrorContains(t.T(), err, "does not exist")
}

func (t *MainTest) TestIsDynamicMount() {
	testCases := []struct {
		name       string
		bucketName string
		isDynamic  bool
	}{
		{
			name:       "Empty bucket name",
			bucketName: "",
			isDynamic:  true,
		},
		{
			name:       "Underscore bucket name",
			bucketName: "_",
			isDynamic:  true,
		},
		{
			name:       "Regular bucket name",
			bucketName: "abc",
			isDynamic:  false,
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			isDynamic := isDynamicMount(tc.bucketName)

			assert.Equal(t, tc.isDynamic, isDynamic)
		})
	}
}

func (t *MainTest) TestFSName() {
	testCases := []struct {
		name       string
		bucketName string
		fsName     string
	}{
		{
			name:       "Empty bucket name",
			bucketName: "",
			fsName:     DynamicMountFSName,
		},
		{
			name:       "Underscore bucket name",
			bucketName: "_",
			fsName:     DynamicMountFSName,
		},
		{
			name:       "Regular bucket name",
			bucketName: "abc",
			fsName:     "abc",
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			actualFSName := fsName(tc.bucketName)

			assert.Equal(t, tc.fsName, actualFSName)
		})
	}
}

func (t *MainTest) TestForwardedEnvVars_AlwaysPresent() {
	// These variables are always added to the forwarded environment.
	homeDir, err := os.UserHomeDir()
	require.NoError(t.T(), err)
	parentDir, err := os.Getwd()
	require.NoError(t.T(), err)
	expectedForwardedEnvVars := []string{
		"GCSFUSE_IN_BACKGROUND_MODE=true",
		"GCSFUSE_MOUNT_UUID=" + logger.MountUUID(),
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + homeDir,
		util.GCSFUSE_PARENT_PROCESS_DIR + "=" + parentDir,
	}

	forwardedEnvVars := forwardedEnvVars()

	assert.Subset(t.T(), forwardedEnvVars, expectedForwardedEnvVars)
}

func (t *MainTest) TestForwardedEnvVars_Precedence() {
	// This test handles cases where the presence of one env var affects another.
	testCases := []struct {
		name                           string
		inputEnvVars                   map[string]string
		expectedForwardedEnvVars       []string
		unexpectedForwardedEnvVarNames []string
	}{
		{
			name:                           "https_proxy is forwarded over http_proxy",
			inputEnvVars:                   map[string]string{"https_proxy": "https-proxy-123", "http_proxy": "http-proxy-123"},
			expectedForwardedEnvVars:       []string{"https_proxy=https-proxy-123"},
			unexpectedForwardedEnvVarNames: []string{"http_proxy"},
		},
		{
			name:                           "http_proxy is forwarded when https_proxy is not set",
			inputEnvVars:                   map[string]string{"http_proxy": "http-proxy-123"},
			expectedForwardedEnvVars:       []string{"http_proxy=http-proxy-123"},
			unexpectedForwardedEnvVarNames: []string{"https_proxy"},
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			for k, v := range tc.inputEnvVars {
				t.Setenv(k, v)
			}

			forwardedEnvVars := forwardedEnvVars()

			assert.Subset(t, forwardedEnvVars, tc.expectedForwardedEnvVars)
			// Verify that none of the unexpected variables were forwarded.
			for _, forwardedVar := range forwardedEnvVars {
				name, _, ok := strings.Cut(forwardedVar, "=")
				require.True(t, ok, "Invalid env var format: %s", forwardedVar)
				assert.NotContains(t, tc.unexpectedForwardedEnvVarNames, name, "unexpected env var %q was forwarded", name)
			}
		})
	}
}

func (t *MainTest) TestForwardedEnvVars_PassedWhenSet() {
	// These variables are only forwarded if they are set in the environment.
	testCases := []struct {
		name                     string
		inputEnvVars             map[string]string
		expectedForwardedEnvVars []string
	}{
		{
			name:                     "GCE metadata env vars",
			inputEnvVars:             map[string]string{"GCE_METADATA_HOST": "www.metadata-host.com", "GCE_METADATA_ROOT": "metadata-root", "GCE_METADATA_IP": "99.100.101.102"},
			expectedForwardedEnvVars: []string{"GCE_METADATA_HOST=www.metadata-host.com", "GCE_METADATA_ROOT=metadata-root", "GCE_METADATA_IP=99.100.101.102"},
		},
		{
			name:                     "Storage emulator env vars",
			inputEnvVars:             map[string]string{"STORAGE_EMULATOR_HOST": "http://localhost:9000", "STORAGE_EMULATOR_HOST_GRPC": "localhost:8888"},
			expectedForwardedEnvVars: []string{"STORAGE_EMULATOR_HOST=http://localhost:9000", "STORAGE_EMULATOR_HOST_GRPC=localhost:8888"},
		},
		{
			name:                     "GOOGLE_APPLICATION_CREDENTIALS",
			inputEnvVars:             map[string]string{"GOOGLE_APPLICATION_CREDENTIALS": "goog-app-cred"},
			expectedForwardedEnvVars: []string{"GOOGLE_APPLICATION_CREDENTIALS=goog-app-cred"},
		},
		{
			name:                     "GOOGLE_CLOUD_PROJECT",
			inputEnvVars:             map[string]string{"GOOGLE_CLOUD_PROJECT": "my-test-project"},
			expectedForwardedEnvVars: []string{"GOOGLE_CLOUD_PROJECT=my-test-project"},
		},
		{
			name:                     "GRPC debug env vars",
			inputEnvVars:             map[string]string{"GRPC_GO_LOG_VERBOSITY_LEVEL": "99", "GRPC_GO_LOG_SEVERITY_LEVEL": "INFO"},
			expectedForwardedEnvVars: []string{"GRPC_GO_LOG_VERBOSITY_LEVEL=99", "GRPC_GO_LOG_SEVERITY_LEVEL=INFO"},
		},
		{
			name:                     "no_proxy",
			inputEnvVars:             map[string]string{"no_proxy": "no-proxy-123"},
			expectedForwardedEnvVars: []string{"no_proxy=no-proxy-123"},
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			for k, v := range tc.inputEnvVars {
				t.Setenv(k, v)
			}

			forwardedEnvVars := forwardedEnvVars()

			assert.Subset(t, forwardedEnvVars, tc.expectedForwardedEnvVars)
		})
	}
}

func (t *MainTest) TestForwardedEnvVars_NotPassedWhenUnset() {
	// These variables should NOT be forwarded if they are not set.
	unexpectedForwardedEnvVars := []string{
		"GCE_METADATA_HOST",
		"GCE_METADATA_ROOT",
		"GCE_METADATA_IP",
		"GOOGLE_APPLICATION_CREDENTIALS",
		"GOOGLE_CLOUD_PROJECT",
		"GRPC_GO_LOG_VERBOSITY_LEVEL",
		"GRPC_GO_LOG_SEVERITY_LEVEL",
		"STORAGE_EMULATOR_HOST",
		"STORAGE_EMULATOR_HOST_GRPC",
		"no_proxy",
	}

	forwardedEnvVars := forwardedEnvVars()

	// Verify that none of the unexpected/unset variables were forwarded.
	for _, forwardedVar := range forwardedEnvVars {
		name, _, ok := strings.Cut(forwardedVar, "=")
		require.True(t.T(), ok, "Invalid env var format: %s", forwardedVar)
		assert.NotContains(t.T(), unexpectedForwardedEnvVars, name, "unexpected env var %q was forwarded", name)
	}
}

func (t *MainTest) TestGetMountConfigsHeader() {
	const (
		longMountID = "1234567890123456789012345678901234567890123456789012345678901234" +
			"1234567890123456789012345678901234567890123456789012345678901234" +
			"1234567890123456789012345678901234567890123456789012345678901234" +
			"1234567890123456789012345678901234567890123456789012345678901234"
	)
	testCases := []struct {
		name            string
		mountConfig     *cfg.Config
		mountInstanceID string
		expectedAppName string
		expectedMountID string
	}{
		{
			name:            "DefaultConfig",
			mountConfig:     &cfg.Config{},
			mountInstanceID: "testFS-123",
			expectedMountID: "testFS-123",
		},
		{
			name: "AppNameAndConfigFieldsSet",
			mountConfig: &cfg.Config{
				AppName:   "my-app",
				EnableHns: true,
				FileCache: cfg.FileCacheConfig{EnableParallelDownloads: true},
			},
			mountInstanceID: "testFS-123",
			expectedAppName: "my-app",
			expectedMountID: "testFS-123",
		},
		{
			name:            "NonPrintableAndNonASCIIAppNameIsKept",
			mountConfig:     &cfg.Config{AppName: "app\nnamé"},
			mountInstanceID: "testFS-123",
			expectedAppName: "app\nnamé",
			expectedMountID: "testFS-123",
		},
		{
			name:            "InvalidUTF8IsReplaced",
			mountConfig:     &cfg.Config{AppName: "app\xff"},
			mountInstanceID: "testFS-\xfe",
			expectedAppName: "app\uFFFD",
			expectedMountID: "testFS-\uFFFD",
		},
		{
			name:            "LongAppNameIsCapped",
			mountConfig:     &cfg.Config{AppName: "123456789012345678901234567890123456"},
			mountInstanceID: "testFS-123",
			expectedAppName: "12345678901234567890123456789012345",
			expectedMountID: "testFS-123",
		},
		{
			name:            "LongMountIDIsCapped",
			mountConfig:     &cfg.Config{},
			mountInstanceID: longMountID + "a",
			expectedMountID: longMountID,
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			header := getMountConfigsHeader(tc.mountConfig, tc.mountInstanceID)

			// GCS decodes this header with absl::WebSafeBase64Unescape, so it must be
			// bare unpadded base64url that round-trips to the ConfigPayload.
			decoded, err := base64.RawURLEncoding.DecodeString(header)
			require.NoError(t, err)
			payload := &pb.ConfigPayload{}
			require.NoError(t, proto.Unmarshal(decoded, payload))
			assert.True(t, proto.Equal(tc.mountConfig.ToProto(), payload.GetConfig()))
			assert.Equal(t, tc.expectedAppName, payload.GetAppName())
			assert.Equal(t, tc.expectedMountID, payload.GetMountId())
		})
	}
}

func (t *MainTest) TestGetMountConfigsHeaderIsEmptyForNilConfig() {
	header := getMountConfigsHeader(nil, "testFS-123")

	assert.Empty(t.T(), header)
}

func (t *MainTest) TestDaemonArgsRoundTrip_BackgroundAndForegroundModes() {
	wd, err := os.Getwd()
	require.NoError(t.T(), err)

	yamlForegroundFalse := createTempConfigFile(t.T(), "foreground: false\nimplicit-dirs: true\n")
	yamlForegroundTrue := createTempConfigFile(t.T(), "foreground: true\nimplicit-dirs: true\n")

	t.T().Run("Background mode invocations yield Foreground=true in daemon child", func(t *testing.T) {
		testCases := []struct {
			name               string
			args               []string
			expectedBucket     string
			expectedMountPoint string
		}{
			{
				name:               "No explicit foreground flag",
				args:               []string{"gcsfuse", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Explicit --foreground=false",
				args:               []string{"gcsfuse", "--foreground=false", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Single-hyphen -foreground=false",
				args:               []string{"gcsfuse", "-foreground=false", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Boolean false variant --foreground=0",
				args:               []string{"gcsfuse", "--foreground=0", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Boolean false variant --foreground=FALSE",
				args:               []string{"gcsfuse", "--foreground=FALSE", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Repeated foreground flags ending in false (--foreground=true --foreground=false)",
				args:               []string{"gcsfuse", "--foreground=true", "--foreground=false", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Repeated foreground flags ending in false (--foreground --foreground=false)",
				args:               []string{"gcsfuse", "--foreground", "--foreground=false", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "YAML foreground: false without CLI foreground flag",
				args:               []string{"gcsfuse", "--config-file=" + yamlForegroundFalse, "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "YAML foreground: true overridden by CLI --foreground=false",
				args:               []string{"gcsfuse", "--config-file=" + yamlForegroundTrue, "--foreground=false", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Double dash option terminator before positional args",
				args:               []string{"gcsfuse", "--foreground=false", "--", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Positional args starting with hyphen after double dash",
				args:               []string{"gcsfuse", "--foreground=false", "--", "-foreground=false", "--foreground=false"},
				expectedBucket:     "-foreground=false",
				expectedMountPoint: filepath.Join(wd, "--foreground=false"),
			},
			{
				name:               "Interspersed flags after positional args",
				args:               []string{"gcsfuse", "my-bucket", "rel-mnt", "--implicit-dirs", "--foreground=false"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Flag values equal to --foreground=false, -foreground, and --",
				args:               []string{"gcsfuse", "--app-name", "--foreground=false", "--only-dir", "-foreground", "-o", "--", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Dynamic mount without bucket name",
				args:               []string{"gcsfuse", "--foreground=false", "rel-mnt"},
				expectedBucket:     "",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "Dynamic mount with underscore bucket name",
				args:               []string{"gcsfuse", "--foreground=false", "_", "rel-mnt"},
				expectedBucket:     "_",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "String flag with spaces and equals",
				args:               []string{"gcsfuse", "--foreground=false", "--app-name", "a=b c", "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "StringSlice flag with embedded comma and quotes",
				args:               []string{"gcsfuse", "--foreground=false", "--o", `"a,b",c`, "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name:               "StringSlice flag with single empty string element",
				args:               []string{"gcsfuse", "--foreground=false", "--o", `""`, "my-bucket", "rel-mnt"},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
			{
				name: "Complex mixed flag types round-trip",
				args: []string{
					"gcsfuse",
					"--foreground=false",
					"--implicit-dirs",
					"--enable-hns=false",
					"--max-conns-per-host=-1",
					"--limit-bytes-per-sec=-12.5",
					"--http-client-timeout=1m30s",
					"--file-mode=0644",
					"--app-name=my app",
					"--only-dir=sub/dir",
					"-o", "rw,nodev",
					"-o", "user=foo",
					"--trace-exporters=",
					"my-bucket",
					"rel-mnt",
				},
				expectedBucket:     "my-bucket",
				expectedMountPoint: filepath.Join(wd, "rel-mnt"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				// Step 1: Parse in parent process.
				var parentMI *mountInfo
				var parentBucket, parentMountPoint string
				parentCmd, err := newRootCmd(func(mi *mountInfo, b, mp string) error {
					parentMI = mi
					parentBucket = b
					parentMountPoint = mp
					return nil
				})
				require.NoError(t, err)
				parentCmd.SetArgs(convertToPosixArgs(tc.args, parentCmd))
				require.NoError(t, parentCmd.Execute())
				require.NotNil(t, parentMI)
				assert.False(t, parentMI.config.Foreground, "parent should be in background mode")
				assert.Equal(t, tc.expectedBucket, parentBucket)
				assert.Equal(t, tc.expectedMountPoint, parentMountPoint)

				// Step 2: Simulate daemon child launched with prepended --foreground
				// and forwarded background environment variables.
				daemonArgs := append([]string{"--foreground"}, tc.args[1:]...)
				assert.Equal(t, "--foreground", daemonArgs[0])

				t.Setenv(logger.GCSFuseInBackgroundMode, "true")
				t.Setenv(util.GCSFUSE_PARENT_PROCESS_DIR, wd)
				var childMI *mountInfo
				var childBucket, childMountPoint string
				childCmd, err := newRootCmd(func(mi *mountInfo, b, mp string) error {
					childMI = mi
					childBucket = b
					childMountPoint = mp
					return nil
				})
				require.NoError(t, err)
				childArgv := append([]string{"gcsfuse"}, daemonArgs...)
				childCmd.SetArgs(convertToPosixArgs(childArgv, childCmd))
				require.NoError(t, childCmd.Execute())
				require.NotNil(t, childMI)

				// Child must always run in foreground mode so it never spawns another daemon.
				assert.True(t, childMI.config.Foreground, "daemon child must have Foreground=true")
				assert.True(t, childMI.viperConfig.GetBool("foreground"), "viperConfig must report foreground=true")
				assert.Equal(t, parentBucket, childBucket)
				assert.Equal(t, parentMountPoint, childMountPoint)

				// Every config field other than Foreground must match between parent and child.
				expectedChildCfg := *parentMI.config
				expectedChildCfg.Foreground = true
				assert.Equal(t, expectedChildCfg, *childMI.config)

				// Child CLI flags must exclude injected "foreground" and preserve all other CLI flags.
				expectedChildCLIFlags := make(map[string]string, len(parentMI.cliFlags))
				for k, v := range parentMI.cliFlags {
					if k != "foreground" {
						expectedChildCLIFlags[k] = v
					}
				}
				assert.Equal(t, expectedChildCLIFlags, childMI.cliFlags)
				assert.Equal(t, parentMI.configFileFlags, childMI.configFileFlags)
			})
		}
	})

	t.T().Run("Foreground mode invocations stay in foreground without daemonizing", func(t *testing.T) {
		testCases := []struct {
			name string
			args []string
		}{
			{
				name: "Explicit --foreground",
				args: []string{"gcsfuse", "--foreground", "my-bucket", "rel-mnt"},
			},
			{
				name: "Explicit --foreground=true",
				args: []string{"gcsfuse", "--foreground=true", "my-bucket", "rel-mnt"},
			},
			{
				name: "Single-hyphen -foreground",
				args: []string{"gcsfuse", "-foreground", "my-bucket", "rel-mnt"},
			},
			{
				name: "Single-hyphen -foreground=true",
				args: []string{"gcsfuse", "-foreground=true", "my-bucket", "rel-mnt"},
			},
			{
				name: "Repeated foreground flags ending in true",
				args: []string{"gcsfuse", "--foreground=false", "--foreground=true", "my-bucket", "rel-mnt"},
			},
			{
				name: "YAML foreground: true without CLI flag",
				args: []string{"gcsfuse", "--config-file=" + yamlForegroundTrue, "my-bucket", "rel-mnt"},
			},
			{
				name: "YAML foreground: false overridden by CLI --foreground=true",
				args: []string{"gcsfuse", "--config-file=" + yamlForegroundFalse, "--foreground=true", "my-bucket", "rel-mnt"},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				var mi *mountInfo
				cmd, err := newRootCmd(func(info *mountInfo, _, _ string) error {
					mi = info
					return nil
				})
				require.NoError(t, err)
				cmd.SetArgs(convertToPosixArgs(tc.args, cmd))
				require.NoError(t, cmd.Execute())
				require.NotNil(t, mi)
				assert.True(t, mi.config.Foreground)
			})
		}
	})
}

func (t *MainTest) TestMount_BackgroundMode() {
	t.T().Run("Defensive guard blocks recursive daemon spawn", func(t *testing.T) {
		t.Setenv(logger.GCSFuseInBackgroundMode, "true")
		t.Setenv(logger.MountUUIDEnvKey, "test-uuid")

		err := Mount(&mountInfo{config: &cfg.Config{}}, "my-bucket", "/abs/mnt")

		require.Error(t, err)
		assert.ErrorContains(t, err, "recursive daemon spawn detected")
	})

	t.T().Run("Invalid log file path fails before daemonizing", func(t *testing.T) {
		origArgs := os.Args
		t.Cleanup(func() { os.Args = origArgs })
		os.Args = []string{"gcsfuse", "--foreground=false", "my-bucket", "/abs/mnt"}

		nonExistentDir := filepath.Join(t.TempDir(), "does-not-exist", "gcsfuse.log")
		mi := &mountInfo{
			config: &cfg.Config{
				Logging: cfg.LoggingConfig{FilePath: cfg.ResolvedPath(nonExistentDir)},
			},
		}

		err := Mount(mi, "my-bucket", "/abs/mnt")

		require.Error(t, err)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
}
