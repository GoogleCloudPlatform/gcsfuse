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

// Provide tests for cases where bucket with requester-pays feature is
// mounted and used through gcsfuse.
package requester_pays_bucket

import (
	"context"
	"log"
	"os"
	"path"
	"strings"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/client"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/creds_tests"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/mounting/only_dir_mounting"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/mounting/static_mounting"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/test_suite"
)

const (
	testDirName        = "RequesterPaysBucketTests"
	onlyDirTestDirName = "OnlyDirRequesterPaysBucketTests"

	// requesterPaysServiceAccountName is the name of the service account used for requester-pays testing.
	// This service account must exist in the active GCP project where tests are run
	// (e.g., "gcs-fuse-test" or "gcs-fuse-test-ml").
	// The test expects a JSON key for this SA to be stored in Secret Manager
	// within the same project, under the secret name specified by requesterPaysCredsSecretName.
	// Note: requester-pays-tester e2e test package needs Storage Admin on the project that owns the
	// test bucket, and Service Usage Consumer on the billing project (see
	// determineBillingProject). For example, for gcs-fuse-test-ml the bucket is in
	// gcs-fuse-test-ml but billing goes to gcs-fuse-test; for CD projects both are
	// the same project.
	requesterPaysServiceAccountName = "requester-pays-tester"
	requesterPaysCredsSecretName    = "requester-pays-tester"
)

// To prevent global variable pollution, enhance code clarity,
// and avoid inadvertent errors. We strongly suggest that, all new package-level
// variables (which would otherwise be declared with `var` at the package root) should
// be added as fields to this 'env' struct instead.
type env struct {
	testDirPath   string
	storageClient *storage.Client
	ctx           context.Context
	bucketName    string
	cfg           *test_suite.TestConfig
	bucketType    string
	// runQuotaProjectTests is true while TestMain runs the quota project tests.
	// Those tests create their own mounts, so nothing is mounted for the package then.
	runQuotaProjectTests bool
}

var (
	testEnv env
)

////////////////////////////////////////////////////////////////////////
// TestMain
////////////////////////////////////////////////////////////////////////

func TestMain(m *testing.M) {
	setup.ParseSetUpFlags()

	if setup.IsZonalBucketRun() {
		log.Fatal("Test not supported for zonal bucket as they don't support requester-pays feature")
	}

	// Load and parse the common configuration.
	cfg := test_suite.ReadConfigFile(setup.ConfigFile())
	if len(cfg.RequesterPaysBucket) == 0 {
		log.Fatal("No configuration found for RequesterPaysBucket in config file.")
	}

	testEnv.ctx = context.Background()

	// When not running in GKE environment.
	if cfg.RequesterPaysBucket[0].GKEMountedDirectory == "" {
		// Replace --billing-project= placeholder in flags with the billing project.
		targetBillingProject := determineBillingProject(creds_tests.ActiveProjectID(testEnv.ctx))
		for i := range cfg.RequesterPaysBucket[0].Configs {
			for j, flag := range cfg.RequesterPaysBucket[0].Configs[i].Flags {
				cfg.RequesterPaysBucket[0].Configs[i].Flags[j] = setup.ReplaceOrAppendFlag(flag, "${BILLING_PROJECT}", "--billing-project=", targetBillingProject)
			}
		}
		// Setup service account credentials for requester-pays testing.
		_, localKeyFilePath := creds_tests.CreateCredentialsForSA(testEnv.ctx, requesterPaysServiceAccountName, requesterPaysCredsSecretName)
		defer func() {
			if err := os.Remove(localKeyFilePath); err != nil {
				log.Printf("Failed to delete temp credentials file %s: %v", localKeyFilePath, err)
			}
		}()
		setup.SetKeyFile(localKeyFilePath)
		for i := range cfg.RequesterPaysBucket[0].Configs {
			for j, flag := range cfg.RequesterPaysBucket[0].Configs[i].Flags {
				cfg.RequesterPaysBucket[0].Configs[i].Flags[j] = setup.ReplaceOrAppendFlag(flag, "${KEY_FILE}", "--key-file=", localKeyFilePath)
			}
		}
	}

	// Extract billing project from flags.
	var billingProject string
	for _, flag := range cfg.RequesterPaysBucket[0].Configs[0].Flags {
		if strings.Contains(flag, "--billing-project=") {
			parts := strings.Split(flag, "--billing-project=")
			if len(parts) > 1 {
				// Split by comma first in case flags are comma-separated.
				val := strings.Split(parts[1], ",")[0]
				// Then take the first field in case they are space-separated.
				fields := strings.Fields(val)
				if len(fields) > 0 {
					billingProject = fields[0]
				}
				break
			}
		}
	}
	if billingProject == "" {
		log.Fatal("Billing project is not set. It must be set using environment variables in GKE envrionment and by replacing the '${BILLING_PROJECT}' string in non-GKE environements.")
	}
	setup.SetBillingProject(billingProject)

	// Create storage client before running tests.
	closeStorageClient := client.CreateStorageClientWithCancel(&testEnv.ctx, &testEnv.storageClient)
	defer func() {
		err := closeStorageClient()
		if err != nil {
			log.Fatalf("closeStorageClient failed: %v", err)
		}
	}()

	testEnv.bucketName = strings.Split(cfg.RequesterPaysBucket[0].TestBucket, "/")[0]
	wasEnabled := client.MustEnableRequesterPays(testEnv.storageClient, testEnv.ctx, testEnv.bucketName)
	if wasEnabled {
		defer client.MustDisableRequesterPays(testEnv.storageClient, testEnv.ctx, testEnv.bucketName)
	}

	// To run mountedDirectory tests, we need both testBucket and mountedDirectory
	// flags to be set, as RequesterPaysBucket tests validates content from the bucket.
	if cfg.RequesterPaysBucket[0].GKEMountedDirectory != "" && cfg.RequesterPaysBucket[0].TestBucket != "" {
		os.Exit(setup.RunTestsForMountedDirectory(cfg.RequesterPaysBucket[0].GKEMountedDirectory, m))
	}

	// Run tests for testBucket
	// Build the flag sets dynamically from the config.
	bucketType := setup.TestEnvironment(testEnv.ctx, &cfg.RequesterPaysBucket[0])
	flags := setup.BuildFlagSets(cfg.RequesterPaysBucket[0], bucketType, "")
	setup.SetUpTestDirForTestBucket(&cfg.RequesterPaysBucket[0])
	testEnv.cfg = &cfg.RequesterPaysBucket[0]
	testEnv.bucketType = bucketType

	log.Println("Running static mounting tests...")
	successCode := static_mounting.RunTestsWithConfigFile(&cfg.RequesterPaysBucket[0], flags, m)

	if successCode == 0 {
		// The quota project tests create their own mounts, so run them once here,
		// while nothing is mounted for the package.
		log.Printf("Running quota project tests ...")
		testEnv.runQuotaProjectTests = true
		successCode = setup.ExecuteTest(m)
		testEnv.runQuotaProjectTests = false
	}

	if successCode == 0 {
		log.Printf("Running only-dir mounting tests ...")
		successCode = only_dir_mounting.RunTestsWithConfigFile(&cfg.RequesterPaysBucket[0], flags, onlyDirTestDirName, m)
	}

	// If failed, then save the gcsfuse log file(s).
	setup.SaveLogFileInCaseOfFailure(successCode)

	// Clean up test directory created.
	setup.CleanupDirectoryOnGCS(testEnv.ctx, testEnv.storageClient, path.Join(setup.TestBucket(), testDirName))
	os.Exit(successCode)
}

// legacyBillingProject is the billing project used by the legacy test projects.
const legacyBillingProject = "gcs-fuse-test"

// determineBillingProject returns the project billed for requester-pays requests. The
// legacy test projects (gcs-fuse-test, gcs-fuse-test-ml) keep billing
// gcs-fuse-test. Any other project, such as the dedicated CD pipeline projects,
// bills itself, so it only needs Service Usage Consumer on its own project.
func determineBillingProject(activeProject string) string {
	if activeProject == "gcs-fuse-test" || activeProject == "gcs-fuse-test-ml" {
		return legacyBillingProject
	}
	return activeProject
}
