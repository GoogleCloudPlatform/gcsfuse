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

package setup

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func setCustomEndpointForTest(t *testing.T, endpoint string) {
	t.Helper()
	old := *customEndpoint
	*customEndpoint = endpoint
	t.Cleanup(func() { *customEndpoint = old })
}

func TestWithCustomEndpoint(t *testing.T) {
	testCases := []struct {
		name     string
		endpoint string
		flags    []string
		want     []string
	}{
		{
			name:     "Unset",
			endpoint: "",
			flags:    []string{"--implicit-dirs"},
			want:     []string{"--implicit-dirs"},
		},
		{
			name:     "Appended",
			endpoint: "https://storage.example.com:443",
			flags:    []string{"--implicit-dirs"},
			want:     []string{"--implicit-dirs", "--custom-endpoint=https://storage.example.com:443"},
		},
		{
			name:     "ReplacesExistingFlag",
			endpoint: "https://storage.example.com:443",
			flags:    []string{"--custom-endpoint=http://localhost:9000/storage/v1/", "--implicit-dirs"},
			want:     []string{"--implicit-dirs", "--custom-endpoint=https://storage.example.com:443"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setCustomEndpointForTest(t, tc.endpoint)
			flags := append([]string(nil), tc.flags...)

			got := WithCustomEndpoint(flags)

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.flags, flags, "input flags must not be modified")
		})
	}
}

func TestCustomGRPCEndpoint(t *testing.T) {
	testCases := []struct {
		name     string
		endpoint string
		want     string
	}{
		{
			name:     "Unset",
			endpoint: "",
			want:     "",
		},
		{
			name:     "StripsScheme",
			endpoint: "https://storage.example.com:443",
			want:     "storage.example.com:443",
		},
		{
			name:     "NoScheme",
			endpoint: "storage.example.com:443",
			want:     "storage.example.com:443",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setCustomEndpointForTest(t, tc.endpoint)

			got := CustomGRPCEndpoint()

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestIsParallelUploadRun(t *testing.T) {
	testCases := []struct {
		name  string
		isRcu bool
		flags []string
		want  bool
	}{
		{
			name:  "ParallelUploadFlags",
			isRcu: true,
			flags: []string{"--rapid-write=enabled", "--experimental-enable-parallel-upload"},
			want:  true,
		},
		{
			name:  "ParallelUploadSetToTrue",
			isRcu: true,
			flags: []string{"--rapid-write=enabled", "--experimental-enable-parallel-upload=true"},
			want:  true,
		},
		{
			name:  "PersistentMountOptions",
			isRcu: true,
			flags: []string{"-o", "rapid_write=enabled", "-o", "experimental_enable_parallel_upload"},
			want:  true,
		},
		{
			name:  "ParallelUploadSetToFalse",
			isRcu: true,
			flags: []string{"--rapid-write=enabled", "--experimental-enable-parallel-upload=false"},
			want:  false,
		},
		{
			name:  "RapidWriteDisabled",
			isRcu: true,
			flags: []string{"--rapid-write=disabled", "--experimental-enable-parallel-upload"},
			want:  false,
		},
		{
			name:  "NoParallelUploadFlag",
			isRcu: true,
			flags: []string{"--rapid-write=enabled"},
			want:  false,
		},
		{
			name:  "NotRcuBucket",
			isRcu: false,
			flags: []string{"--rapid-write=enabled", "--experimental-enable-parallel-upload"},
			want:  false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			oldIsRcu, oldFlags := IsRcuBucketRun(), mountFlags
			t.Cleanup(func() {
				SetIsRcuBucketRun(oldIsRcu)
				mountFlags = oldFlags
			})
			SetIsRcuBucketRun(tc.isRcu)
			SetMountFlags(tc.flags)

			got := IsParallelUploadRun()

			assert.Equal(t, tc.want, got)
		})
	}
}
