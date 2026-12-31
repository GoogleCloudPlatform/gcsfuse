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

package storageutil

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCombineCRC32C(t *testing.T) {
	testCases := []struct {
		name string
		a, b []byte
	}{
		{name: "both_empty"},
		{name: "first_empty", b: []byte("taco")},
		{name: "second_empty", a: []byte("taco")},
		{name: "short", a: []byte("taco"), b: []byte("burrito")},
		{name: "leading_zeros", a: []byte("taco"), b: []byte{0, 0, 0}},
		{name: "one_byte", a: bytes.Repeat([]byte("ab"), 1000), b: []byte("\n")},
		{name: "long", a: bytes.Repeat([]byte("ab"), 1<<20), b: bytes.Repeat([]byte("xyz"), 1<<20)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			want := CRC32C(append(bytes.Clone(tc.a), tc.b...))

			got := CombineCRC32C(*CRC32C(tc.a), *CRC32C(tc.b), uint64(len(tc.b)))

			assert.Equal(t, *want, got)
		})
	}
}
