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

// Package parallel_uploads tests writes to Rapid Cache Ultra buckets that are
// mounted with gRPC parallel uploads.
package parallel_uploads

import (
	"context"
	"log"
	"os"
	"path"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/client"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/mounting/static_mounting"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/test_suite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const testDirName = "ParallelUploadsTest"

type env struct {
	ctx           context.Context
	storageClient *storage.Client
	cfg           *test_suite.TestConfig
	bucketType    string
	testDirPath   string
}

var testEnv env

// parallelUploadSuite mounts the bucket with its flags for its tests.
type parallelUploadSuite struct {
	suite.Suite
	flags []string
}

func (s *parallelUploadSuite) SetupSuite() {
	setup.MountGCSFuseWithGivenMountWithConfigFunc(testEnv.cfg, s.flags, static_mounting.MountGcsfuseWithStaticMountingWithConfigFile)
}

func (s *parallelUploadSuite) TearDownSuite() {
	setup.UnmountGCSFuseWithConfig(testEnv.cfg)
}

func (s *parallelUploadSuite) SetupTest() {
	testEnv.testDirPath = client.SetupTestDirectory(testEnv.ctx, testEnv.storageClient, testDirName)
}

func (s *parallelUploadSuite) TearDownTest() {
	setup.SaveGCSFuseLogFileInCaseOfFailure(s.T())
}

// runSuite runs the suite that newSuite returns once for each flag set of the
// test in the config.
func runSuite(t *testing.T, newSuite func(flags []string) suite.TestingSuite) {
	for _, flags := range setup.BuildFlagSets(*testEnv.cfg, testEnv.bucketType, t.Name()) {
		log.Printf("Running %s with flags: %s", t.Name(), flags)
		suite.Run(t, newSuite(flags))
	}
}

// assertFinalizedRapidObject checks that the object of fileName in the test
// directory is finalized and has the RAPID storage class, and returns its
// attributes.
func assertFinalizedRapidObject(t *testing.T, fileName string) *storage.ObjectAttrs {
	t.Helper()
	attrs, err := client.StatObject(testEnv.ctx, testEnv.storageClient, path.Join(testDirName, fileName))
	require.NoError(t, err)
	assert.Equal(t, "RAPID", attrs.StorageClass)
	assert.False(t, attrs.Finalized.IsZero(), "object %q isn't finalized", fileName)
	return attrs
}

func TestMain(m *testing.M) {
	setup.ParseSetUpFlags()

	cfg := test_suite.ReadConfigFile(setup.ConfigFile())
	if len(cfg.ParallelUploads) == 0 {
		log.Fatal("No configuration found for ParallelUploads in config file.")
	}
	testEnv.ctx = context.Background()
	testEnv.cfg = &cfg.ParallelUploads[0]
	testEnv.bucketType = setup.TestEnvironment(testEnv.ctx, testEnv.cfg)

	closeStorageClient := client.CreateStorageClientWithCancel(&testEnv.ctx, &testEnv.storageClient)
	defer func() {
		if err := closeStorageClient(); err != nil {
			log.Fatalf("closeStorageClient failed: %v", err)
		}
	}()

	// The tests check objects in the bucket, so mounted directory runs need the
	// test bucket too.
	if testEnv.cfg.GKEMountedDirectory != "" && testEnv.cfg.TestBucket != "" {
		os.Exit(setup.RunTestsForMountedDirectory(testEnv.cfg.GKEMountedDirectory, m))
	}

	setup.SetUpTestDirForTestBucket(testEnv.cfg)

	log.Println("Running static mounting tests...")
	successCode := m.Run()

	setup.CleanupDirectoryOnGCS(testEnv.ctx, testEnv.storageClient, path.Join(setup.TestBucket(), testDirName))
	os.Exit(successCode)
}
