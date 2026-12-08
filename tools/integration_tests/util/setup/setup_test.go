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

func TestIsParallelUploadRun(t *testing.T) {
	testCases := []struct {
		name  string
		isRcu bool
		flags []string
		want  bool
	}{
		{
			name:  "ParallelUploads",
			isRcu: true,
			flags: []string{"--rapid-write=experimental-parallel-uploads"},
			want:  true,
		},
		{
			name:  "PersistentMountOption",
			isRcu: true,
			flags: []string{"-o", "rapid_write=experimental-parallel-uploads"},
			want:  true,
		},
		{
			name:  "RapidWriteEnabled",
			isRcu: true,
			flags: []string{"--rapid-write=enabled"},
			want:  false,
		},
		{
			name:  "RapidWriteDisabled",
			isRcu: true,
			flags: []string{"--rapid-write=disabled"},
			want:  false,
		},
		{
			name:  "NoRapidWriteFlag",
			isRcu: true,
			flags: []string{"--implicit-dirs"},
			want:  false,
		},
		{
			name:  "LastValueWins",
			isRcu: true,
			flags: []string{"--rapid-write=experimental-parallel-uploads", "--rapid-write=enabled"},
			want:  false,
		},
		{
			name:  "NotRcuBucket",
			isRcu: false,
			flags: []string{"--rapid-write=experimental-parallel-uploads"},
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
