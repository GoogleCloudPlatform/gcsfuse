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

package flag_optimizations

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bucketTypeOptimizationsLogKey is the log attribute of the line that lists the
// flags that GCSFuse optimized for the bucket type at mount time.
const bucketTypeOptimizationsLogKey = "Applied optimizations for bucket-type: "

// truncateLogFile empties the GCSFuse log file, so that a test reads only the
// logs of its own mount.
func truncateLogFile(t *testing.T) {
	t.Helper()
	if err := os.Truncate(setup.LogFile(), 0); !errors.Is(err, os.ErrNotExist) {
		require.NoError(t, err)
	}
}

// optimizedMaxBlocksPerFile returns the value that the mount set for
// write.max-blocks-per-file because of the bucket type, and whether it set one.
func optimizedMaxBlocksPerFile(t *testing.T) (any, bool) {
	t.Helper()
	logs, err := os.ReadFile(setup.LogFile())
	require.NoError(t, err)
	for line := range strings.SplitSeq(string(logs), "\n") {
		var entry map[string]json.RawMessage
		if json.Unmarshal([]byte(line), &entry) != nil || entry[bucketTypeOptimizationsLogKey] == nil {
			continue
		}
		var optimizations map[string]struct {
			FinalValue any `json:"final_value"`
		}
		require.NoError(t, json.Unmarshal(entry["Full Config"], &optimizations))
		if optimization, ok := optimizations["write.max-blocks-per-file"]; ok {
			return optimization.FinalValue, true
		}
	}
	return nil, false
}

func TestRcuParallelUploadOptimizations(t *testing.T) {
	flagsSet := setup.BuildFlagSets(testEnv.cfg, testEnv.bucketType, t.Name())
	for _, flags := range flagsSet {
		t.Run(strings.Join(flags, "_"), func(t *testing.T) {
			truncateLogFile(t)
			mustMountGCSFuseAndSetupTestDir(flags, testEnv.ctx, testEnv.storageClient)
			defer tearDownOptimizationTest(t)

			value, optimized := optimizedMaxBlocksPerFile(t)

			if setup.IsDynamicMount(testEnv.mountDir, testEnv.rootDir) {
				// Dynamic mounts don't know the bucket type at mount time.
				assert.False(t, optimized, "write.max-blocks-per-file must not be optimized on dynamic mounts")
			} else {
				require.True(t, optimized, "write.max-blocks-per-file was not optimized")
				assert.EqualValues(t, 4, value)
			}
		})
	}
}

func TestRcuParallelUploadOptimizations_ExplicitOverride(t *testing.T) {
	flagsSet := setup.BuildFlagSets(testEnv.cfg, testEnv.bucketType, t.Name())
	for _, flags := range flagsSet {
		t.Run(strings.Join(flags, "_"), func(t *testing.T) {
			truncateLogFile(t)
			mustMountGCSFuseAndSetupTestDir(flags, testEnv.ctx, testEnv.storageClient)
			defer tearDownOptimizationTest(t)

			_, optimized := optimizedMaxBlocksPerFile(t)

			assert.False(t, optimized, "an explicit --write-max-blocks-per-file must not be optimized")
		})
	}
}
