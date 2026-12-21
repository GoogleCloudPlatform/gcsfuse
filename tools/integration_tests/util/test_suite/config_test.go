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

package test_suite

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestConfigItemUnmarshalYAML(t *testing.T) {
	testCases := []struct {
		name     string
		yaml     string
		expected ConfigItem
	}{
		{
			name: "ValidFlagsAndMetadata",
			yaml: `
flags:
  - "--implicit-dirs=false,--client-protocol=http1"
  - "--client-protocol=grpc"
secondary_flags:
  - "--enable-streaming-writes=true,--write-block-size-mb=32"
compatible:
  flat: true
  hns: false
  zonal: true
run: TestExample
run_on_gke: true
`,
			expected: ConfigItem{
				Flags: []string{
					"--implicit-dirs=false,--client-protocol=http1",
					"--client-protocol=grpc",
				},
				SecondaryFlags: []string{
					"--enable-streaming-writes=true,--write-block-size-mb=32",
				},
				Compatible: map[string]bool{
					"flat":  true,
					"hns":   false,
					"zonal": true,
				},
				Run:      "TestExample",
				RunOnGKE: true,
			},
		},
		{
			name: "EmptyFlags",
			yaml: `
compatible:
  flat: true
`,
			expected: ConfigItem{
				Compatible: map[string]bool{
					"flat": true,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var item ConfigItem
			err := yaml.Unmarshal([]byte(tc.yaml), &item)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, item)
		})
	}
}

func TestConfigItemUnmarshalYAMLErrors(t *testing.T) {
	testCases := []struct {
		name                   string
		yaml                   string
		expectedErrorSubstring string
	}{
		{
			name: "SpaceInFlags",
			yaml: `
flags:
  - "--implicit-dirs=false --client-protocol=http1"
`,
			expectedErrorSubstring: "invalid flag string",
		},
		{
			name: "TabInFlags",
			yaml: `
flags:
  - "--implicit-dirs=false\t--client-protocol=http1"
`,
			expectedErrorSubstring: "invalid flag string",
		},
		{
			name: "NewlineInFlags",
			yaml: `
flags:
  - "--implicit-dirs=false\n--client-protocol=http1"
`,
			expectedErrorSubstring: "invalid flag string",
		},
		{
			name: "SpaceInSecondaryFlags",
			yaml: `
secondary_flags:
  - "--enable-streaming-writes=true --write-block-size-mb=32"
`,
			expectedErrorSubstring: "invalid secondary flag string",
		},
		{
			name: "TabInSecondaryFlags",
			yaml: `
secondary_flags:
  - "--enable-streaming-writes=true\t--write-block-size-mb=32"
`,
			expectedErrorSubstring: "invalid secondary flag string",
		},
		{
			name: "NewlineInSecondaryFlags",
			yaml: `
secondary_flags:
  - "--enable-streaming-writes=true\n--write-block-size-mb=32"
`,
			expectedErrorSubstring: "invalid secondary flag string",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var item ConfigItem
			err := yaml.Unmarshal([]byte(tc.yaml), &item)
			require.ErrorContains(t, err, tc.expectedErrorSubstring)
		})
	}
}
