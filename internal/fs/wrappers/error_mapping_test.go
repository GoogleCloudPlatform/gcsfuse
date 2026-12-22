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
	"net/http"
	"net/url"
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
		Attempts: 5,
		Err:      fmt.Errorf("credentials: executable command failed with exit code 1: exit status 1"),
	}
	httpErr := &url.Error{Op: "Get", URL: "https://storage.googleapis.com/storage/v1/b/bucket/o/obj", Err: credErr}

	gotErrno := errno(fmt.Errorf("StatObject: %w", httpErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorGrpcPathIsEIO() {
	// Per-RPC creds failures surface as gRPC Unauthenticated, which would
	// otherwise map to EACCES.
	credErr := &storageutil.CredentialFetchError{Attempts: 8, Err: fmt.Errorf("credentials: status code 503: unavailable")}
	grpcErr := status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", credErr)

	gotErrno := errno(fmt.Errorf("StatObject: %w", grpcErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialFetchErrorPlainString403IsEIO() {
	// Plain-string go/auth errors are not treated as definitive denials.
	credErr := &storageutil.CredentialFetchError{Attempts: 1, Permanent: true, Err: fmt.Errorf("credentials: status code 403: denied")}

	gotErrno := errno(fmt.Errorf("StatObject: %v", credErr))

	assert.Equal(testSuite.T(), DefaultFSError, gotErrno)
}

func (testSuite *ErrorMapping) TestCredentialAccessDeniedIsEACCES() {
	credErr := &storageutil.CredentialFetchError{
		Attempts:     1,
		Permanent:    true,
		AccessDenied: true,
		Err:          &auth.Error{Response: &http.Response{StatusCode: http.StatusForbidden}},
	}
	httpErr := &url.Error{Op: "Get", URL: "https://storage.googleapis.com/storage/v1/b/bucket/o/obj", Err: credErr}
	grpcErr := status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", credErr)

	assert.Equal(testSuite.T(), syscall.EACCES, errno(fmt.Errorf("StatObject: %w", httpErr)))
	assert.Equal(testSuite.T(), syscall.EACCES, errno(fmt.Errorf("StatObject: %v", credErr)))
	assert.Equal(testSuite.T(), syscall.EACCES, errno(grpcErr))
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

func (testSuite *ErrorMapping) TestInterruptedCredentialFetchIsEINTR() {
	err := fmt.Errorf("credential fetch interrupted: %w (last credential error: %v)", context.Canceled, "exit status 1")

	gotErrno := errno(err)

	assert.Equal(testSuite.T(), syscall.EINTR, gotErrno)
}
