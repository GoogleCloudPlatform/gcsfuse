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

package parallel_uploads

import (
	"os"
	"path"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/client"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/operations"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const unfinalizedContent = "unfinalized content"

type semanticsSuite struct {
	parallelUploadSuite
}

func (s *semanticsSuite) TestObjectIsHiddenUntilClose() {
	fileName := "hidden" + setup.GenerateRandomString(5)
	fh := operations.CreateFile(path.Join(testEnv.testDirPath, fileName), setup.FilePermission_0600, s.T())
	operations.WriteWithoutClose(fh, "content", s.T())

	operations.SyncFile(fh, s.T())

	// The object exists only once the upload is finalized on close, even after
	// fsync.
	client.ValidateObjectNotFoundErrOnGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, s.T())
	operations.CloseFileShouldNotThrowError(s.T(), fh)
	client.ValidateObjectContentsFromGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, "content", s.T())
	assertFinalizedRapidObject(s.T(), fileName)
}

func (s *semanticsSuite) TestStagedWritesUseParallelUploads() {
	s.Run("OutOfOrderWrite", func() {
		fileName := "outOfOrder" + setup.GenerateRandomString(5)
		fh := operations.CreateFile(path.Join(testEnv.testDirPath, fileName), setup.FilePermission_0600, s.T())
		operations.WriteWithoutClose(fh, "foobar", s.T())

		// An out-of-order write moves the file to staged writes.
		operations.WriteAt("foo", 3, fh, s.T())
		operations.CloseFileShouldNotThrowError(s.T(), fh)

		client.ValidateObjectContentsFromGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, "foofoo", s.T())
		assertFinalizedRapidObject(s.T(), fileName)
	})
	s.Run("EditExistingObject", func() {
		fileName := "edit" + setup.GenerateRandomString(5)
		client.CreateObjectInGCSTestDir(testEnv.ctx, testEnv.storageClient, testDirName, fileName, "0123456789", s.T())
		fh := operations.OpenFileInMode(s.T(), path.Join(testEnv.testDirPath, fileName), os.O_RDWR)

		// Writes to an existing non-empty object use staged writes.
		operations.WriteAt("ab", 2, fh, s.T())
		operations.CloseFileShouldNotThrowError(s.T(), fh)

		client.ValidateObjectContentsFromGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, "01ab456789", s.T())
		assertFinalizedRapidObject(s.T(), fileName)
	})
}

func (s *semanticsSuite) TestUnfinalizedObjectInterop() {
	s.Run("Read", func() {
		fileName := "read" + setup.GenerateRandomString(5)
		_ = client.CreateUnfinalizedObject(testEnv.ctx, s.T(), testEnv.storageClient, path.Join(testDirName, fileName), unfinalizedContent)

		content, err := os.ReadFile(path.Join(testEnv.testDirPath, fileName))

		require.NoError(s.T(), err)
		assert.Equal(s.T(), unfinalizedContent, string(content))
	})
	s.Run("Overwrite", func() {
		fileName := "overwrite" + setup.GenerateRandomString(5)
		_ = client.CreateUnfinalizedObject(testEnv.ctx, s.T(), testEnv.storageClient, path.Join(testDirName, fileName), unfinalizedContent)

		// os.WriteFile opens the file with O_TRUNC.
		err := os.WriteFile(path.Join(testEnv.testDirPath, fileName), []byte("new content"), setup.FilePermission_0600)

		require.NoError(s.T(), err)
		client.ValidateObjectContentsFromGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, "new content", s.T())
		assertFinalizedRapidObject(s.T(), fileName)
	})
	s.Run("Append", func() {
		fileName := "append" + setup.GenerateRandomString(5)
		_ = client.CreateUnfinalizedObject(testEnv.ctx, s.T(), testEnv.storageClient, path.Join(testDirName, fileName), unfinalizedContent)

		err := operations.WriteFileInAppendMode(path.Join(testEnv.testDirPath, fileName), " appended")

		require.NoError(s.T(), err)
		client.ValidateObjectContentsFromGCS(testEnv.ctx, testEnv.storageClient, testDirName, fileName, unfinalizedContent+" appended", s.T())
		assertFinalizedRapidObject(s.T(), fileName)
	})
}

func TestParallelUploadSemantics(t *testing.T) {
	runSuite(t, func(flags []string) suite.TestingSuite {
		return &semanticsSuite{parallelUploadSuite{flags: flags}}
	})
}
