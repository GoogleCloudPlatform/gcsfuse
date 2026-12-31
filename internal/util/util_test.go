// Copyright 2023 Google LLC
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

package util

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

const gcsFuseParentProcessDir = "/var/generic/google"

////////////////////////////////////////////////////////////////////////
// Boilerplate
////////////////////////////////////////////////////////////////////////

type UtilTest struct {
	suite.Suite
}

func TestUtilSuite(t *testing.T) {
	suite.Run(t, new(UtilTest))
}

////////////////////////////////////////////////////////////////////////
// Tests
////////////////////////////////////////////////////////////////////////

func (ts *UtilTest) TestResolveWhenParentProcDirEnvNotSetAndFilePathStartsWithTilda() {
	resolvedPath, err := GetResolvedPath("~/test.txt")

	assert.Equal(ts.T(), nil, err)
	homeDir, err := os.UserHomeDir()
	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(homeDir, "test.txt"), resolvedPath)
}

func (ts *UtilTest) TestResolveWhenParentProcDirEnvNotSetAndFilePathStartsWithDot() {
	resolvedPath, err := GetResolvedPath("./test.txt")

	assert.Equal(ts.T(), nil, err)
	currentWorkingDir, err := os.Getwd()
	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(currentWorkingDir, "./test.txt"), resolvedPath)
}

func (ts *UtilTest) TestResolveWhenParentProcDirEnvNotSetAndFilePathStartsWithDoubleDot() {
	resolvedPath, err := GetResolvedPath("../test.txt")

	assert.Equal(ts.T(), nil, err)
	currentWorkingDir, err := os.Getwd()
	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(currentWorkingDir, "../test.txt"), resolvedPath)
}

func (ts *UtilTest) TestResolveWhenParentProcDirEnvNotSetAndRelativePath() {
	resolvedPath, err := GetResolvedPath("test.txt")

	assert.Equal(ts.T(), nil, err)
	currentWorkingDir, err := os.Getwd()
	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(currentWorkingDir, "test.txt"), resolvedPath)
}

func (ts *UtilTest) TestResolveWhenParentProcDirEnvNotSetAndAbsoluteFilePath() {
	resolvedPath, err := GetResolvedPath("/var/dir/test.txt")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), "/var/dir/test.txt", resolvedPath)
}

func (ts *UtilTest) ResolveEmptyFilePath() {
	resolvedPath, err := GetResolvedPath("")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), "", resolvedPath)
}

// Below all tests when GCSFUSE_PARENT_PROCESS_DIR env variable is set.
// By setting this environment variable, resolve will work for child process.
func (ts *UtilTest) ResolveWhenParentProcDirEnvSetAndFilePathStartsWithTilda() {
	os.Setenv(GCSFUSE_PARENT_PROCESS_DIR, gcsFuseParentProcessDir)
	defer os.Unsetenv(GCSFUSE_PARENT_PROCESS_DIR)

	resolvedPath, err := GetResolvedPath("~/test.txt")

	assert.Equal(ts.T(), nil, err)
	homeDir, err := os.UserHomeDir()
	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(homeDir, "test.txt"), resolvedPath)
}

func (ts *UtilTest) ResolveWhenParentProcDirEnvSetAndFilePathStartsWithDot() {
	os.Setenv(GCSFUSE_PARENT_PROCESS_DIR, gcsFuseParentProcessDir)
	defer os.Unsetenv(GCSFUSE_PARENT_PROCESS_DIR)

	resolvedPath, err := GetResolvedPath("./test.txt")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(gcsFuseParentProcessDir, "./test.txt"), resolvedPath)
}

func (ts *UtilTest) ResolveWhenParentProcDirEnvSetAndFilePathStartsWithDoubleDot() {
	os.Setenv(GCSFUSE_PARENT_PROCESS_DIR, gcsFuseParentProcessDir)
	defer os.Unsetenv(GCSFUSE_PARENT_PROCESS_DIR)

	resolvedPath, err := GetResolvedPath("../test.txt")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(gcsFuseParentProcessDir, "../test.txt"), resolvedPath)
}

func (ts *UtilTest) ResolveWhenParentProcDirEnvSetAndRelativePath() {
	os.Setenv(GCSFUSE_PARENT_PROCESS_DIR, gcsFuseParentProcessDir)
	defer os.Unsetenv(GCSFUSE_PARENT_PROCESS_DIR)

	resolvedPath, err := GetResolvedPath("test.txt")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), filepath.Join(gcsFuseParentProcessDir, "test.txt"), resolvedPath)
}

func (ts *UtilTest) ResolveWhenParentProcDirEnvSetAndAbsoluteFilePath() {
	os.Setenv(GCSFUSE_PARENT_PROCESS_DIR, gcsFuseParentProcessDir)
	defer os.Unsetenv(GCSFUSE_PARENT_PROCESS_DIR)

	resolvedPath, err := GetResolvedPath("/var/dir/test.txt")

	assert.Equal(ts.T(), nil, err)
	assert.Equal(ts.T(), "/var/dir/test.txt", resolvedPath)
}

func (ts *UtilTest) TestResolveWhenParentProcDirHasWhitespace() {
	testCases := []struct {
		name      string
		parentDir string
		filePath  string
		expected  string
	}{
		{
			name:      "trailing_space_relative_path",
			parentDir: "/tmp/demo ",
			filePath:  "mnt",
			expected:  "/tmp/demo /mnt",
		},
		{
			name:      "trailing_space_dot_relative_path",
			parentDir: "/tmp/demo ",
			filePath:  "./mnt",
			expected:  "/tmp/demo /mnt",
		},
		{
			name:      "trailing_space_current_dir",
			parentDir: "/tmp/demo ",
			filePath:  ".",
			expected:  "/tmp/demo ",
		},
		{
			name:      "trailing_tab_relative_path",
			parentDir: "/tmp/demo\t",
			filePath:  "mnt",
			expected:  "/tmp/demo\t/mnt",
		},
		{
			name:      "trailing_space_in_both_parent_and_target",
			parentDir: "/tmp/demo ",
			filePath:  "mnt ",
			expected:  "/tmp/demo /mnt ",
		},
	}

	for _, tc := range testCases {
		ts.T().Run(tc.name, func(t *testing.T) {
			t.Setenv(GCSFUSE_PARENT_PROCESS_DIR, tc.parentDir)

			resolvedPath, err := GetResolvedPath(tc.filePath)

			assert.NoError(t, err)
			assert.Equal(t, tc.expected, resolvedPath)
		})
	}
}

func (ts *UtilTest) TestMiBsToBytes() {
	cases := []struct {
		mib   uint64
		bytes uint64
	}{
		{
			mib:   0,
			bytes: 0,
		},
		{
			mib:   1,
			bytes: 1048576,
		},
		{
			mib:   5,
			bytes: 5242880,
		},
		{
			mib:   1024,
			bytes: 1073741824,
		},
		{
			mib:   0xFFFFFFFFFFF,      // 2^44 - 1
			bytes: 0xFFFFFFFFFFF00000, // 2^20 * (2^44 - 1)
		},
	}

	for _, tc := range cases {
		assert.Equal(ts.T(), tc.bytes, MiBsToBytes(tc.mib))
	}
}

func (ts *UtilTest) TestBytesToHigherMiBs() {
	cases := []struct {
		bytes uint64
		mib   uint64
	}{
		{
			bytes: 0,
			mib:   0,
		},
		{
			bytes: 1048576,
			mib:   1,
		},
		{
			bytes: 1,
			mib:   1,
		},
		{
			bytes: 0xFFFFFFFFFFF00000, // 2^20 * (2^44 - 1)
			mib:   0xFFFFFFFFFFF,      // 2^44 - 1
		},
		{
			bytes: 0xFFFFFFFFFFF00001, // 2^20 * (2^44 - 1) + 1
			mib:   0x100000000000,     // 2^44
		},
		{
			bytes: math.MaxUint64, // (2^64 - 1)
			mib:   0x100000000000, // 2^44
		},
	}

	for _, tc := range cases {
		assert.Equal(ts.T(), tc.mib, BytesToHigherMiBs(tc.bytes))
	}
}

func TestRedactURL(t *testing.T) {
	testCases := []struct {
		name string
		in   string
		want string
	}{
		{name: "Empty", in: "", want: ""},
		{name: "NoUserinfoOrQuery", in: "https://storage.example.invalid:443/storage/v1/", want: "https://storage.example.invalid:443/storage/v1/"},
		{name: "HostPortOnly", in: "localhost:9000", want: "localhost:9000"},
		{name: "UserinfoWithPassword", in: "https://u:p@example.invalid/a", want: "https://example.invalid/a"},
		{name: "UserinfoUsernameOnly", in: "http://u@example.invalid:8080/a", want: "http://example.invalid:8080/a"},
		{name: "QueryValues", in: "http://example.invalid/token?key=v&b=c&b=d", want: "http://example.invalid/token?b=REDACTED&b=REDACTED&key=REDACTED"},
		{name: "UnixSocketFragmentQuery", in: "unix:///run/broker.sock#/token?key=v", want: "unix:///run/broker.sock#/token?key=REDACTED"},
		{name: "SchemelessUserinfo", in: "alice:secret@proxy.example:3128", want: "proxy.example:3128"},
		{name: "SchemelessUserinfoWithPathAndQuery", in: "svc:pw@storage.example:443/storage/v1?x=1", want: "storage.example:443/storage/v1?x=REDACTED"},
		{name: "Unparseable", in: "http://u:p@[bad/x?k=v", want: RedactedValue},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, RedactURL(tc.in))
		})
	}
}

func TestRedactURLsInString(t *testing.T) {
	assert.Equal(t, "dir?x=1", RedactURLsInString("dir?x=1"))
	assert.Equal(t, "https://example.invalid/?k=REDACTED", RedactURLsInString("https://example.invalid/?k=v"))
}

func TestRedactURLError(t *testing.T) {
	assert.NoError(t, RedactURLError(nil))

	plain := errors.New("plain error")
	assert.Equal(t, plain, RedactURLError(plain))

	rawErr := &url.Error{
		Op:  "Get",
		URL: "https://u:SECRET@example.invalid/token?k=SECRET",
		Err: errors.New("boom"),
	}
	got := fmt.Errorf("outer: %w", RedactURLError(rawErr))
	assert.NotContains(t, got.Error(), "SECRET")
	assert.Contains(t, got.Error(), "https://example.invalid/token?k=REDACTED")
	var urlErr *url.Error
	assert.True(t, errors.As(got, &urlErr))
}
