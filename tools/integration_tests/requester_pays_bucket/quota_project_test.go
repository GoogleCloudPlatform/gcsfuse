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

package requester_pays_bucket

import (
	"encoding/json"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/mounting/static_mounting"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const (
	// quotaProjectEnvVar is the environment variable from which the auth library
	// reads the quota project of the credentials.
	quotaProjectEnvVar = "GOOGLE_CLOUD_QUOTA_PROJECT"
	// invalidQuotaProject is a project ID that does not exist.
	invalidQuotaProject = "gcsfuse-no-such-quota-project"
	// invalidUserProjectError is what GCS returns for a request that names
	// invalidQuotaProject as its user project.
	invalidUserProjectError = "User project specified in the request is invalid"
	keyFileFlagPrefix       = "--key-file="

	clientProtocolFlagPrefix = "--client-protocol="
)

////////////////////////////////////////////////////////////////////////
// Helpers
////////////////////////////////////////////////////////////////////////

// skipUnlessQuotaProjectRun skips the test unless TestMain is running the quota
// project tests. These tests create their own mounts, so they only run while
// nothing is mounted for the package.
func skipUnlessQuotaProjectRun(t *testing.T) {
	t.Helper()
	if !testEnv.runQuotaProjectTests {
		t.Skip("Quota project tests run on their own, after the static mounting tests.")
	}
}

// flagSetsForTest returns the flag sets that the config file lists for the
// calling test by name. It leaves out the configs that name no test, which
// setup.BuildFlagSets returns for every test of the package.
func flagSetsForTest(t *testing.T) [][]string {
	t.Helper()
	cfg := *testEnv.cfg
	cfg.Configs = nil
	for _, config := range testEnv.cfg.Configs {
		if config.Run == t.Name() {
			cfg.Configs = append(cfg.Configs, config)
		}
	}
	flagSets := setup.BuildFlagSets(cfg, testEnv.bucketType, t.Name())
	require.NotEmpty(t, flagSets, "No flags found for %s in the config file.", t.Name())
	return flagSets
}

// keyFileWithQuotaProject returns the path of a copy of the service account key
// file that names quotaProject as its quota project.
func keyFileWithQuotaProject(t *testing.T, quotaProject string) string {
	t.Helper()
	content, err := os.ReadFile(setup.KeyFile())
	require.NoError(t, err)
	var key map[string]any
	require.NoError(t, json.Unmarshal(content, &key))
	key["quota_project_id"] = quotaProject
	content, err = json.Marshal(key)
	require.NoError(t, err)
	keyFile := path.Join(t.TempDir(), "key_with_quota_project.json")
	require.NoError(t, os.WriteFile(keyFile, content, setup.FilePermission_0600))
	return keyFile
}

// withKeyFile returns a copy of flags in which the key file is keyFile.
func withKeyFile(flags []string, keyFile string) []string {
	result := make([]string, 0, len(flags)+1)
	for _, flag := range flags {
		if !strings.HasPrefix(flag, keyFileFlagPrefix) {
			result = append(result, flag)
		}
	}
	return append(result, keyFileFlagPrefix+keyFile)
}

// clientProtocol returns the client protocol that flags select. It names the
// subtest of a flag set.
func clientProtocol(flags []string) string {
	for _, flag := range flags {
		if strings.HasPrefix(flag, clientProtocolFlagPrefix) {
			return strings.TrimPrefix(flag, clientProtocolFlagPrefix)
		}
	}
	return "default"
}

// mountAndReadLog tries to mount the test bucket with the given flags. It
// returns what GCSFuse logged during the attempt, and the mount error.
func mountAndReadLog(t *testing.T, flags []string) (gcsfuseLog string, mountErr error) {
	t.Helper()
	// Log to a file of its own, so that the log holds nothing from earlier mounts.
	cfg := *testEnv.cfg
	cfg.LogFile = path.Join(t.TempDir(), "gcsfuse.log")

	mountErr = static_mounting.MountGcsfuseWithStaticMountingWithConfigFile(&cfg, flags)
	if mountErr == nil {
		// Unmount, so that a mount that should have failed does not break later tests.
		setup.UnmountGCSFuseWithConfig(&cfg)
	}

	content, err := os.ReadFile(cfg.LogFile)
	require.NoError(t, err)
	return string(content), mountErr
}

// runOperationsWithQuotaProject runs the operations suite on a mount whose
// credentials name quotaProject as their quota project. It does so twice, with
// the quota project in the key file and with it in the environment.
func runOperationsWithQuotaProject(t *testing.T, flags []string, quotaProject string) {
	t.Helper()

	t.Run("InKeyFile", func(t *testing.T) {
		t.Setenv(quotaProjectEnvVar, "")
		keyFile := keyFileWithQuotaProject(t, quotaProject)

		static_mounting.RunSuiteForStaticMounting(testEnv.cfg, withKeyFile(flags, keyFile), t, func() {
			suite.Run(t, new(operationTests))
		})
	})

	t.Run("InEnvironment", func(t *testing.T) {
		t.Setenv(quotaProjectEnvVar, quotaProject)

		static_mounting.RunSuiteForStaticMounting(testEnv.cfg, flags, t, func() {
			suite.Run(t, new(operationTests))
		})
	})
}

////////////////////////////////////////////////////////////////////////
// Tests
////////////////////////////////////////////////////////////////////////

// TestOperationsWithQuotaProject checks that GCSFuse sends the quota project of
// the credentials as the project to bill. The mount has no billing project, and
// a requester-pays bucket rejects requests that name no project to bill, so the
// suite only passes if the quota project is sent.
//
// The suite also renames a folder. That is a long-running operation, which GCS
// rejects when it names a project other than the bucket's own, so on such a
// bucket the suite only passes if GCSFuse keeps the quota project out of that
// one request.
func TestOperationsWithQuotaProject(t *testing.T) {
	skipUnlessQuotaProjectRun(t)

	for _, flags := range flagSetsForTest(t) {
		t.Run(clientProtocol(flags), func(t *testing.T) {
			runOperationsWithQuotaProject(t, flags, setup.BillingProject())
		})
	}
}

// TestMountFailsWithInvalidQuotaProject checks that the quota project of the
// credentials reaches GCS. A quota project that does not exist can only fail the
// mount with this error if GCSFuse sends it.
func TestMountFailsWithInvalidQuotaProject(t *testing.T) {
	skipUnlessQuotaProjectRun(t)

	for _, flags := range flagSetsForTest(t) {
		t.Run(clientProtocol(flags), func(t *testing.T) {
			t.Run("InKeyFile", func(t *testing.T) {
				t.Setenv(quotaProjectEnvVar, "")
				keyFile := keyFileWithQuotaProject(t, invalidQuotaProject)

				gcsfuseLog, err := mountAndReadLog(t, withKeyFile(flags, keyFile))

				require.Error(t, err, "The mount succeeded with a quota project that does not exist.")
				assert.Contains(t, gcsfuseLog, invalidUserProjectError)
			})

			t.Run("InEnvironment", func(t *testing.T) {
				t.Setenv(quotaProjectEnvVar, invalidQuotaProject)

				gcsfuseLog, err := mountAndReadLog(t, flags)

				require.Error(t, err, "The mount succeeded with a quota project that does not exist.")
				assert.Contains(t, gcsfuseLog, invalidUserProjectError)
			})
		})
	}
}

// TestBillingProjectOverridesQuotaProject checks that --billing-project takes
// precedence over the quota project of the credentials. The quota project does
// not exist, so the suite only passes if GCSFuse sends the billing project
// instead of it.
func TestBillingProjectOverridesQuotaProject(t *testing.T) {
	skipUnlessQuotaProjectRun(t)

	for _, flags := range flagSetsForTest(t) {
		t.Run(clientProtocol(flags), func(t *testing.T) {
			runOperationsWithQuotaProject(t, flags, invalidQuotaProject)
		})
	}
}
