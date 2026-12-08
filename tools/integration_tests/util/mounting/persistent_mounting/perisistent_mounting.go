//Copyright 2023 Google LLC
//
//Licensed under the Apache License, Version 2.0 (the "License");
//you may not use this file except in compliance with the License.
//You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
//Unless required by applicable law or agreed to in writing, software
//distributed under the License is distributed on an "AS IS" BASIS,
//WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//See the License for the specific language governing permissions and
//limitations under the License.

package persistent_mounting

import (
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/mounting"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/setup"
	"github.com/googlecloudplatform/gcsfuse/v4/tools/integration_tests/util/test_suite"
	"github.com/stretchr/testify/require"
)

// makePersistentMountingArgs turns gcsfuse flags into mount.gcsfuse options,
// e.g. --log-severity=trace into log_severity=trace. Only the flag name
// changes, because mount.gcsfuse passes option values to gcsfuse as they are.
func makePersistentMountingArgs(flags []string) (args []string) {
	for _, flag := range flags {
		// We are already passing flags with -o flag.
		s := strings.ReplaceAll(flag, "--o=", "")
		name, value, hasValue := strings.Cut(strings.TrimPrefix(s, "--"), "=")
		s = strings.ReplaceAll(name, "-", "_")
		if hasValue {
			s += "=" + value
		}
		args = append(args, s)
	}
	return
}

func mountGcsfuseWithPersistentMountingWithConfigFile(config *test_suite.TestConfig, flags []string) (err error) {
	defaultArg := []string{config.TestBucket,
		config.GCSFuseMountedDirectory,
		"-o",
		"log_severity=trace",
		"-o",
		"log_file=" + config.LogFile,
	}

	persistentMountingArgs := makePersistentMountingArgs(setup.WithCustomEndpoint(flags))

	for i := range persistentMountingArgs {
		// e.g. -o flag1, -o flag2, ...
		defaultArg = append(defaultArg, "-o", persistentMountingArgs[i])
	}

	err = mounting.MountGcsfuse(setup.SbinFile(), defaultArg)

	return err
}

func executeTestsForPersistentMountingWithConfigFile(config *test_suite.TestConfig, flagsSet [][]string, m *testing.M) (successCode int) {
	var err error

	for i := range flagsSet {
		if err = mountGcsfuseWithPersistentMountingWithConfigFile(config, flagsSet[i]); err != nil {
			setup.LogAndExit(fmt.Sprintf("mountGcsfuse: %v\n", err))
		}
		log.Printf("Running persistent mounting tests with flags: %s", flagsSet[i])
		successCode = setup.ExecuteTestForFlagsSet(flagsSet[i], m)
		if successCode != 0 {
			return
		}
	}
	return
}

func RunTestsWithConfigFile(config *test_suite.TestConfig, flagsSet [][]string, m *testing.M) (successCode int) {
	log.Println("Running persistent mounting tests...")
	log.Printf("GCSFuse Log File for test: %s\n", config.LogFile)
	successCode = executeTestsForPersistentMountingWithConfigFile(config, flagsSet, m)
	return successCode
}

func RunSuiteForPersistentMounting(config *test_suite.TestConfig, flags []string, t *testing.T, runSuiteFunc func()) {
	log.Printf("Running persistent mounting %s with flags: %s", t.Name(), flags)
	err := mountGcsfuseWithPersistentMountingWithConfigFile(config, flags)
	require.NoError(t, err, "Persistent mount failed")
	defer func() {
		setup.SaveGCSFuseLogFileInCaseOfFailure(t)
		setup.UnmountGCSFuseWithConfig(config)
	}()

	runSuiteFunc()
}
