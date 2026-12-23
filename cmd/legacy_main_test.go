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
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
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
	"github.com/spf13/viper"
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
	testCases := []struct {
		name        string
		mountConfig *cfg.Config
	}{
		{
			name:        "DefaultConfig",
			mountConfig: &cfg.Config{},
		},
		{
			name: "ConfigFieldsSet",
			mountConfig: &cfg.Config{
				AppName:   "my-app",
				EnableHns: true,
				FileCache: cfg.FileCacheConfig{EnableParallelDownloads: true},
			},
		},
	}

	for _, tc := range testCases {
		t.T().Run(tc.name, func(t *testing.T) {
			header := getMountConfigsHeader(tc.mountConfig)

			// GCS decodes this header with absl::WebSafeBase64Unescape, so it must be
			// bare unpadded base64url that round-trips to the ConfigPayload.
			decoded, err := base64.RawURLEncoding.DecodeString(header)
			require.NoError(t, err)
			payload := &pb.ConfigPayload{}
			require.NoError(t, proto.Unmarshal(decoded, payload))
			assert.True(t, proto.Equal(tc.mountConfig.ToProto(), payload.GetConfig()))
		})
	}
}

func (t *MainTest) TestGetMountConfigsHeaderIsEmptyForNilConfig() {
	header := getMountConfigsHeader(nil)

	assert.Empty(t.T(), header)
}

func TestLogGCSFuseMountInformation_OmitsURLUserinfoAndQueryValues(t *testing.T) {
	var buf bytes.Buffer
	logger.SetOutput(&buf)
	defer logger.SetOutput(os.Stdout)
	const userinfoValue = "MARKER_USERINFO_7f3a"
	const queryValue = "MARKER_QUERY_91bd"
	endpoint := "https://svc:" + userinfoValue + "@storage.example.invalid/storage/v1/"
	tokenURL := "https://token.example.invalid/token?key=" + queryValue
	mi := &mountInfo{
		cliFlags:        map[string]string{"custom-endpoint": endpoint, "token-url": tokenURL},
		configFileFlags: map[string]any{"gcs-auth": map[string]any{"token-url": tokenURL}},
		config: &cfg.Config{
			GcsConnection: cfg.GcsConnectionConfig{CustomEndpoint: endpoint},
			GcsAuth:       cfg.GcsAuthConfig{TokenUrl: tokenURL},
		},
	}

	logGCSFuseMountInformation(mi)

	out := buf.String()
	require.Contains(t, out, "GCSFuse Config")
	assert.NotContains(t, out, userinfoValue)
	assert.NotContains(t, out, queryValue)
	assert.Contains(t, out, "storage.example.invalid")
	assert.Contains(t, out, "token.example.invalid")
	// The caller's values are left unchanged.
	assert.Equal(t, endpoint, mi.cliFlags["custom-endpoint"])
	assert.Equal(t, tokenURL, mi.config.GcsAuth.TokenUrl)
	assert.Equal(t, tokenURL, mi.configFileFlags["gcs-auth"].(map[string]any)["token-url"])
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() {
		os.Stdout = origStdout
	}()

	fn()

	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	return string(out)
}

func TestForwardedEnvVars_RedactsURLSecretsInStdout(t *testing.T) {
	testCases := []struct {
		name         string
		envKey       string
		envVal       string
		secret       string
		wantInStdout string
	}{
		{
			name:         "https_proxy with scheme",
			envKey:       "https_proxy",
			envVal:       "http://alice:SECRETVAL1@proxy.example.invalid:3128",
			secret:       "SECRETVAL1",
			wantInStdout: "http://proxy.example.invalid:3128",
		},
		{
			name:         "https_proxy schemeless",
			envKey:       "https_proxy",
			envVal:       "alice:SECRETVAL2@proxy.example.invalid:3128",
			secret:       "SECRETVAL2",
			wantInStdout: "proxy.example.invalid:3128",
		},
		{
			name:         "STORAGE_EMULATOR_HOST with userinfo",
			envKey:       "STORAGE_EMULATOR_HOST",
			envVal:       "http://svc:SECRETVAL3@emulator.example.invalid:9000",
			secret:       "SECRETVAL3",
			wantInStdout: "http://emulator.example.invalid:9000",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.envKey, tc.envVal)
			var env []string
			out := captureStdout(t, func() {
				env = forwardedEnvVars()
			})

			assert.NotContains(t, out, tc.secret)
			assert.Contains(t, out, tc.wantInStdout)
			assert.Contains(t, env, tc.envKey+"="+tc.envVal)
		})
	}
}

func TestRedactURLsInValue_ConfigFileFlags(t *testing.T) {
	const secret = "CANARYSECRET"
	cfgFile := filepath.Join(t.TempDir(), "config.yaml")
	content := "gcs-auth:\n" +
		"  token-url: https://u:" + secret + "@token.example.invalid/t?key=" + secret + "\n" +
		"file-system:\n" +
		"  fuse-options:\n" +
		"    - https://example.invalid/?k=" + secret + "\n" +
		"    - allow_other\n"
	require.NoError(t, os.WriteFile(cfgFile, []byte(content), 0600))
	v := viper.New()
	v.SetConfigFile(cfgFile)
	require.NoError(t, v.ReadInConfig())
	flags := getConfigFileFlags(v)

	out := fmt.Sprintf("%v", redactURLsInValue(flags))

	assert.NotContains(t, out, secret)
	assert.Contains(t, out, "token.example.invalid")
	assert.Contains(t, out, "allow_other")
	assert.Contains(t, fmt.Sprintf("%v", flags), secret, "input must not be modified")
}
