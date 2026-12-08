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
	"crypto/rand"
	"hash/crc32"
	"io"
	"os"
	"path"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/operations"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// partSize is the part size of a parallel upload with the default
// --write-block-size-mb.
const partSize = 32 * operations.MiB

type writesSuite struct {
	parallelUploadSuite
}

// writeRandomFile writes size bytes of random data to filePath through the
// mount, and returns the CRC32C of the data.
func writeRandomFile(t *testing.T, filePath string, size int64) uint32 {
	t.Helper()
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, setup.FilePermission_0600)
	require.NoError(t, err)
	crc := crc32.New(crc32.MakeTable(crc32.Castagnoli))
	w := io.MultiWriter(f, crc)
	chunk := make([]byte, operations.MiB)
	for written := int64(0); written < size; {
		n := min(int64(len(chunk)), size-written)
		_, err = rand.Read(chunk[:n])
		require.NoError(t, err)
		_, err = w.Write(chunk[:n])
		require.NoError(t, err)
		written += n
	}
	require.NoError(t, f.Close())
	return crc.Sum32()
}

func (s *writesSuite) TestWriteFilesOfDifferentSizes() {
	testCases := []struct {
		name string
		size int64
	}{
		{name: "Empty", size: 0},
		{name: "OneKiB", size: 1024},
		{name: "OnePartMinusOneByte", size: partSize - 1},
		{name: "OnePart", size: partSize},
		{name: "OnePartPlusOneByte", size: partSize + 1},
		{name: "HundredMiB", size: 100 * operations.MiB},
		{name: "OneGiB", size: 1024 * operations.MiB},
	}
	for _, tc := range testCases {
		s.Run(tc.name, func() {
			fileName := tc.name + setup.GenerateRandomString(5)

			crc := writeRandomFile(s.T(), path.Join(testEnv.testDirPath, fileName), tc.size)

			attrs := assertFinalizedRapidObject(s.T(), fileName)
			assert.Equal(s.T(), tc.size, attrs.Size)
			assert.Equal(s.T(), crc, attrs.CRC32C)
		})
	}
}

func TestParallelUploadWrites(t *testing.T) {
	runSuite(t, func(flags []string) suite.TestingSuite {
		return &writesSuite{parallelUploadSuite{flags: flags}}
	})
}
