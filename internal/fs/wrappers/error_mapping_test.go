// Copyright 2024 Google LLC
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

package wrappers

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"syscall"
	"testing"

	"cloud.google.com/go/auth"
	"github.com/googleapis/gax-go/v2/apierror"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/fs/gcsfuse_errors"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ErrorMapping struct {
	suite.Suite
}

func TestWithErrorMapping(testSuite *testing.T) {
	suite.Run(testSuite, new(ErrorMapping))
}

func (testSuite *ErrorMapping) TestPermissionDeniedGrpcApiError() {
	statusErr := status.New(codes.PermissionDenied, "Permission denied")
	apiError, _ := apierror.FromError(statusErr.Err())

	fsErr := errno(apiError)

	assert.Equal(testSuite.T(), syscall.EACCES, fsErr)
}

func (testSuite *ErrorMapping) TestAlreadyExistGrpcApiError() {
	statusErr := status.New(codes.AlreadyExists, "already exist")
	apiError, _ := apierror.FromError(statusErr.Err())

	fsErr := errno(apiError)

	assert.Equal(testSuite.T(), syscall.EEXIST, fsErr)
}

func (testSuite *ErrorMapping) TestNotFoundGrpcApiError() {
	statusErr := status.New(codes.NotFound, "Not found")
	apiError, _ := apierror.FromError(statusErr.Err())

	fsErr := errno(apiError)

	assert.Equal(testSuite.T(), syscall.ENOENT, fsErr)
}

func (testSuite *ErrorMapping) TestCanceledGrpcApiError() {
	statusErr := status.New(codes.Canceled, "Canceled error")
	apiError, _ := apierror.FromError(statusErr.Err())

	fsErr := errno(apiError)

	assert.Equal(testSuite.T(), syscall.EINTR, fsErr)
}

func (testSuite *ErrorMapping) TestUnAuthenticatedGrpcApiError() {
	statusErr := status.New(codes.Unauthenticated, "UnAuthenticated error")
	apiError, _ := apierror.FromError(statusErr.Err())

	fsErr := errno(apiError)

	assert.Equal(testSuite.T(), syscall.EACCES, fsErr)
}

func (testSuite *ErrorMapping) TestUnAuthenticatedHttpGoogleApiError() {
	googleApiError := &googleapi.Error{Code: http.StatusUnauthorized}
	googleApiError.Wrap(fmt.Errorf("UnAuthenticated error"))

	fsErr := errno(googleApiError)

	assert.Equal(testSuite.T(), syscall.EACCES, fsErr)
}

func (testSuite *ErrorMapping) TestFileClobberedError() {
	clobberedErr := &gcsfuse_errors.FileClobberedError{
		Err:        fmt.Errorf("some error"),
		ObjectName: "foo.txt",
	}

	gotErrno := errno(clobberedErr)

	assert.Equal(testSuite.T(), syscall.ESTALE, gotErrno)
}

func (testSuite *ErrorMapping) TestFileNotFoundError() {
	notFoundErr := &gcsfuse_errors.FileNotFoundError{
		Err:        fmt.Errorf("some error"),
		ObjectName: "foo.txt",
	}

	gotErrno := errno(notFoundErr)

	assert.Equal(testSuite.T(), syscall.ENOENT, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorHttpPathIsEIO() {
	// Exhausted transient credential failures stay EIO, so that callers' EIO
	// retry layers still apply.
	credErr := &storageutil.CredentialFetchError{
		Err: fmt.Errorf("credentials: executable command failed with exit code 1: exit status 1"),
	}
	httpErr := &url.Error{Op: "Get", URL: "https://storage.googleapis.com/storage/v1/b/bucket/o/obj", Err: credErr}

	gotErrno := errno(fmt.Errorf("StatObject: %w", httpErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorGrpcPathIsEIO() {
	// On gRPC, grpc-go passes the typed error through (it implements
	// GRPCStatus with codes.Unauthenticated, which would otherwise map to
	// EACCES).
	credErr := &storageutil.CredentialFetchError{Err: fmt.Errorf("credentials: status code 503: unavailable")}

	gotErrno := errno(fmt.Errorf("StatObject: %w", credErr))

	assert.Equal(testSuite.T(), codes.Unauthenticated, status.Code(credErr))
	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchError403IsEIO() {
	credErr := &storageutil.CredentialFetchError{Err: &auth.Error{Response: &http.Response{StatusCode: http.StatusForbidden}}}

	gotErrno := errno(fmt.Errorf("StatObject: %w", credErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorWithHTTPRequestCanceledTextIsEIO() {
	// A credential backend request (MDS, STS, IAMCredentials) that hit its
	// timeout includes "net/http: request canceled" in the message; it must not
	// be mistaken for a canceled GCS request (ECANCELED).
	credErr := &storageutil.CredentialFetchError{
		Err: fmt.Errorf(`Post "https://sts.googleapis.com/v1/token": net/http: request canceled (Client.Timeout exceeded while awaiting headers)`),
	}

	gotErrno := errno(fmt.Errorf("StatObject: %w", credErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestHTTPRequestCanceledStillECANCELED() {
	gotErrno := errno(fmt.Errorf("ReadObject: net/http: request canceled"))

	assert.Equal(testSuite.T(), syscall.ECANCELED, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorWithInnerErrnoIsEIO() {
	// A missing credential helper binary surfaces as ENOENT inside go/auth's
	// error chain; it must not leak out as "no such file" for the GCS object.
	missingHelper := fmt.Errorf("credentials: executable command failed: %w",
		&fs.PathError{Op: "fork/exec", Path: "/missing/helper", Err: syscall.ENOENT})
	credErr := &storageutil.CredentialFetchError{Err: missingHelper}

	gotErrno := errno(fmt.Errorf("StatObject: %w", credErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchInterruptedIsEINTR() {
	interrupted := &storageutil.CredentialFetchInterruptedError{Err: context.Canceled}
	httpErr := &url.Error{Op: "Get", URL: "https://storage.googleapis.com/storage/v1/b/bucket/o/obj", Err: interrupted}

	// HTTP path (url.Error) and gRPC path (grpc-go passes the error through
	// because it implements GRPCStatus).
	assert.Equal(testSuite.T(), syscall.EINTR, errno(fmt.Errorf("StatObject: %w", httpErr)))
	assert.Equal(testSuite.T(), syscall.EINTR, errno(fmt.Errorf("StatObject: %w", interrupted)))
}

func (testSuite *ErrorMapping) TestServerSideUnauthenticatedStillEACCES() {
	gotErrno := errno(status.Error(codes.Unauthenticated, "Request had invalid authentication credentials."))

	assert.Equal(testSuite.T(), syscall.EACCES, gotErrno)
}

func (testSuite *ErrorMapping) TestUntaggedGoAuthErrorStillEIO() {
	// Untagged errors (not produced by the credential retry wrappers) keep the default mapping.
	gotErrno := errno(fmt.Errorf("credentials: status code 503: unavailable"))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestTransientSocketErrnosMapToEIO() {
	testCases := []struct {
		name     string
		err      error
		expected error
	}{
		{
			name:     "wrapped ECONNRESET",
			err:      &net.OpError{Op: "read", Net: "tcp", Err: &os.SyscallError{Syscall: "read", Err: syscall.ECONNRESET}},
			expected: DefaultFSError,
		},
		{
			name:     "wrapped EPIPE",
			err:      &net.OpError{Op: "write", Net: "tcp", Err: &os.SyscallError{Syscall: "write", Err: syscall.EPIPE}},
			expected: DefaultFSError,
		},
		{
			name:     "wrapped ETIMEDOUT",
			err:      &net.OpError{Op: "read", Net: "tcp", Err: &os.SyscallError{Syscall: "read", Err: syscall.ETIMEDOUT}},
			expected: DefaultFSError,
		},
		{
			name:     "wrapped ECONNABORTED",
			err:      &net.OpError{Op: "read", Net: "tcp", Err: &os.SyscallError{Syscall: "read", Err: syscall.ECONNABORTED}},
			expected: DefaultFSError,
		},
		{
			name:     "direct ECONNRESET",
			err:      syscall.ECONNRESET,
			expected: DefaultFSError,
		},
		{
			name:     "preserves ENOENT",
			err:      syscall.ENOENT,
			expected: syscall.ENOENT,
		},
		{
			name:     "preserves EACCES",
			err:      syscall.EACCES,
			expected: syscall.EACCES,
		},
		{
			name:     "preserves EINVAL",
			err:      syscall.EINVAL,
			expected: syscall.EINVAL,
		},
	}

	for _, tc := range testCases {
		testSuite.Run(tc.name, func() {
			assert.Equal(testSuite.T(), tc.expected, errno(tc.err))
		})
	}
}
