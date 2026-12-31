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

package persistent_mounting

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMakePersistentMountingArgs(t *testing.T) {
	flags := []string{"--implicit-dirs", "--log-severity=trace", "--kernel-list-cache-ttl-secs=-1", "--rapid-write=experimental-parallel-uploads", "--o=ro"}

	args := makePersistentMountingArgs(flags)

	assert.Equal(t, []string{"implicit_dirs", "log_severity=trace", "kernel_list_cache_ttl_secs=-1", "rapid_write=experimental-parallel-uploads", "ro"}, args)
}
