// Copyright 2027 Google LLC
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
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/fake"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/gcs"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/jacobsa/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// Enough files for the moves to overlap.
const parallelRenameFiles = 100

// failingMoveBucket fails the move of any object whose name ends in "failing".
type failingMoveBucket struct {
	gcs.Bucket
}

func (b failingMoveBucket) MoveObject(ctx context.Context, req *gcs.MoveObjectRequest) (*gcs.Object, error) {
	if strings.HasSuffix(req.SrcName, "failing") {
		return nil, errors.New("injected failure")
	}
	return b.Bucket.MoveObject(ctx, req)
}

type ParallelDirRenameTest struct {
	suite.Suite
	fsTest
}

func TestParallelDirRenameTest(t *testing.T) { suite.Run(t, new(ParallelDirRenameTest)) }

func (t *ParallelDirRenameTest) SetupSuite() {
	bucket = failingMoveBucket{fake.NewFakeBucket(timeutil.RealClock(), "some_bucket", gcs.BucketType{})}
	t.serverCfg.RenameDirLimit = 2 * parallelRenameFiles
	t.serverCfg.ImplicitDirectories = true
	t.serverCfg.NewConfig = &cfg.Config{EnableAtomicRenameObject: true}
	t.SetUpTestSuite()
}

func (t *ParallelDirRenameTest) TearDownSuite() {
	t.TearDownTestSuite()
}

func (t *ParallelDirRenameTest) TearDownTest() {
	t.TearDown()
}

func (t *ParallelDirRenameTest) TestRenameDirWithManyFiles() {
	objects := map[string]string{"old/": "", "old/sub/": ""}
	for i := range parallelRenameFiles {
		objects[fmt.Sprintf("old/sub/file%d", i)] = fmt.Sprintf("content%d", i)
	}
	require.NoError(t.T(), t.createObjects(objects))

	err := os.Rename(path.Join(mntDir, "old"), path.Join(mntDir, "new"))

	require.NoError(t.T(), err)
	_, err = os.Stat(path.Join(mntDir, "old"))
	assert.True(t.T(), os.IsNotExist(err))
	entries, err := os.ReadDir(path.Join(mntDir, "new", "sub"))
	require.NoError(t.T(), err)
	assert.Len(t.T(), entries, parallelRenameFiles)
	for i := range parallelRenameFiles {
		contents, err := storageutil.ReadObject(ctx, bucket, fmt.Sprintf("new/sub/file%d", i))
		require.NoError(t.T(), err)
		assert.Equal(t.T(), fmt.Sprintf("content%d", i), string(contents))
	}
}

func (t *ParallelDirRenameTest) TestRenameDirReturnsErrorOfFailedMove() {
	objects := map[string]string{"src/": "", "src/failing": "x"}
	for i := range parallelRenameFiles {
		objects[fmt.Sprintf("src/file%d", i)] = "x"
	}
	require.NoError(t.T(), t.createObjects(objects))

	err := os.Rename(path.Join(mntDir, "src"), path.Join(mntDir, "dst"))

	require.Error(t.T(), err)
	// The source directory and the object that failed to move are still there.
	_, err = storageutil.ReadObject(ctx, bucket, "src/failing")
	assert.NoError(t.T(), err)
	_, err = os.Stat(path.Join(mntDir, "src"))
	assert.NoError(t.T(), err)
}
