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

package monitoring

import (
	"log"
	"os"
	"path"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/operations"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const parallelUploadContent = "parallel upload content"

type PromParallelUploadTest struct {
	PromTestBase
}

func (p *PromParallelUploadTest) TestWriteMetrics() {
	filePath := path.Join(testEnv.testDirPath, "write.txt")

	operations.CreateFileWithContent(filePath, setup.FilePermission_0600, parallelUploadContent, p.T())

	assertNonZeroCountMetric(p.T(), "gcs_request_count", "gcs_method", "CreateObjectChunkWriter", p.prometheusPort)
	assertNonZeroCountMetric(p.T(), "gcs_request_count", "gcs_method", "FinalizeUpload", p.prometheusPort)
}

func (p *PromParallelUploadTest) TestUnlinkMetrics() {
	filePath := path.Join(testEnv.testDirPath, "unlink.txt")
	fh := operations.CreateFile(filePath, setup.FilePermission_0600, p.T())
	operations.WriteWithoutClose(fh, parallelUploadContent, p.T())

	// Unlinking a file during its upload aborts the upload.
	err := os.Remove(filePath)

	require.NoError(p.T(), err)
	operations.CloseFileShouldNotThrowError(p.T(), fh)
	assertNonZeroCountMetric(p.T(), "gcs_request_count", "gcs_method", "AbortUpload", p.prometheusPort)
}

func TestPromParallelUploadSuite(t *testing.T) {
	ts := &PromParallelUploadTest{}
	ts.suiteName = "TestPromParallelUploadSuite"
	flagSets := setup.BuildFlagSets(*testEnv.cfg, testEnv.bucketType, t.Name())
	for _, flags := range flagSets {
		ts.flags = flags
		ts.prometheusPort = parsePortFromFlags(flags)
		log.Printf("Running monitoring tests with flags: %s", ts.flags)
		suite.Run(t, ts)
	}
}
