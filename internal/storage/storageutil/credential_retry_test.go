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
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"testing"
	"time"

	"cloud.google.com/go/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func fastCredentialRetryConfig(maxAttempts int) *RetryConfig {
	return NewRetryConfigForTesting(time.Second, time.Microsecond, 10*time.Microsecond, 2, maxAttempts)
}

// Mirrors the error built by cloud.google.com/go/auth for a credential helper
// that exits with a non-zero code (executable_provider.go exitCodeError).
func helperExitError(t *testing.T) error {
	t.Helper()
	err := exec.Command("sh", "-c", "exit 1").Run()
	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr))
	return fmt.Errorf("credentials: executable command failed with exit code %v: %w", exitErr.ExitCode(), exitErr)
}

// Mirrors the error built by cloud.google.com/go/auth for STS / IAMCredentials
// non-2xx responses (sts_exchange.go / impersonate.go).
func stsStatusError(code int) error {
	return fmt.Errorf("credentials: status code %d: some body", code)
}

func authErrorWithStatus(code int) error {
	return &auth.Error{Response: &http.Response{StatusCode: code}, Body: []byte("body")}
}

func TestCredRetryingTokenProvider(t *testing.T) {
	testCases := []struct {
		name          string
		maxAttempts   int
		errs          []error
		wantErr       bool
		wantCalls     int
		wantTagged    bool
		wantAttempts  int
		wantInnerExec bool
	}{
		{
			name:        "success on first attempt",
			maxAttempts: 5,
			errs:        nil,
			wantCalls:   1,
		},
		{
			name:        "helper exit 1 once, then success",
			maxAttempts: 5,
			errs:        []error{helperExitError(t)},
			wantCalls:   2,
		},
		{
			name:        "STS 503 twice, then success",
			maxAttempts: 5,
			errs:        []error{stsStatusError(503), stsStatusError(503)},
			wantCalls:   3,
		},
		{
			name:          "helper keeps failing: bounded and tagged",
			maxAttempts:   3,
			errs:          []error{helperExitError(t), helperExitError(t), helperExitError(t), helperExitError(t)},
			wantErr:       true,
			wantCalls:     3,
			wantTagged:    true,
			wantAttempts:  3,
			wantInnerExec: true,
		},
		{
			name:         "STS 403 (plain string) is retried within the bound",
			maxAttempts:  2,
			errs:         []error{stsStatusError(403), stsStatusError(403)},
			wantErr:      true,
			wantCalls:    2,
			wantTagged:   true,
			wantAttempts: 2,
		},
		{
			name:         "typed permanent auth.Error 403 fails fast",
			maxAttempts:  5,
			errs:         []error{authErrorWithStatus(http.StatusForbidden)},
			wantErr:      true,
			wantCalls:    1,
			wantTagged:   true,
			wantAttempts: 1,
		},
		{
			name:        "typed temporary auth.Error 503 is retried",
			maxAttempts: 5,
			errs:        []error{authErrorWithStatus(http.StatusServiceUnavailable)},
			wantCalls:   2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockTokenProvider{errs: tc.errs}
			p := &credRetryingTokenProvider{base: mock, retryConfig: fastCredentialRetryConfig(tc.maxAttempts)}

			tok, err := p.Token(context.Background())

			assert.Equal(t, tc.wantCalls, mock.calls)
			if !tc.wantErr {
				require.NoError(t, err)
				assert.NotNil(t, tok)
				return
			}
			require.Error(t, err)
			assert.Nil(t, tok)
			var cfe *CredentialFetchError
			assert.Equal(t, tc.wantTagged, errors.As(err, &cfe))
			assert.True(t, IsCredentialFetchError(err))
			if tc.wantTagged {
				assert.Equal(t, tc.wantAttempts, cfe.Attempts)
				assert.Contains(t, err.Error(), CredentialFetchErrPrefix)
			}
			if tc.wantInnerExec {
				var exitErr *exec.ExitError
				assert.True(t, errors.As(err, &exitErr), "original *exec.ExitError must stay reachable")
			}
		})
	}
}

// cancellingTokenProvider fails and cancels the caller's context on the first call.
type cancellingTokenProvider struct {
	cancel context.CancelFunc
	err    error
	calls  int
}

func (c *cancellingTokenProvider) Token(context.Context) (*auth.Token, error) {
	c.calls++
	c.cancel()
	return nil, c.err
}

func TestCredRetryingTokenProvider_ContextCancelledDuringRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	base := &cancellingTokenProvider{cancel: cancel, err: helperExitError(t)}
	p := &credRetryingTokenProvider{
		base:        base,
		retryConfig: NewRetryConfigForTesting(time.Second, time.Hour, time.Hour, 2, 5),
	}

	_, err := p.Token(ctx)

	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
	assert.False(t, IsCredentialFetchError(err), "interrupted fetch must map to EINTR, not EACCES")
	assert.Equal(t, 1, base.calls)
}

func TestCredRetryingTokenSource(t *testing.T) {
	mock := &mockTokenSource{errs: []error{errors.New("oauth2: cannot fetch token: 503"), nil}}
	s := &credRetryingTokenSource{base: mock, retryConfig: fastCredentialRetryConfig(3)}

	tok, err := s.Token()

	require.NoError(t, err)
	assert.NotNil(t, tok)
	assert.Equal(t, 2, mock.calls)

	failing := &mockTokenSource{errs: []error{errors.New("e1"), errors.New("e2"), errors.New("e3")}}
	s = &credRetryingTokenSource{base: failing, retryConfig: fastCredentialRetryConfig(2)}

	_, err = s.Token()

	require.Error(t, err)
	assert.True(t, IsCredentialFetchError(err))
	assert.Equal(t, 2, failing.calls)
}

func TestDefaultCredentialRetryPolicyFitsPerAttemptDeadline(t *testing.T) {
	c := defaultCredentialRetryConfig()
	b := newExponentialBackoff(&c.BackoffConfig)
	var total time.Duration
	for i := 1; i < c.MaxAttempts; i++ {
		total += b.nextDuration()
	}
	assert.Less(t, total, DefaultRetryDeadline, "credential backoff budget must stay below the per-attempt deadline")
}

func TestIsCredentialFetchError(t *testing.T) {
	tagged := &CredentialFetchError{Attempts: 5, Err: stsStatusError(503)}
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "tagged", err: tagged, want: true},
		{name: "tagged wrapped by url.Error (HTTP path)", err: &url.Error{Op: "Get", URL: "https://storage.googleapis.com", Err: tagged}, want: true},
		{name: "tagged wrapped with %w", err: fmt.Errorf("stat: %w", tagged), want: true},
		{name: "tagged wrapped with %v (text fallback)", err: fmt.Errorf("stat: %v", tagged), want: true},
		{
			name: "gRPC per-RPC creds error with prefix",
			err:  status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", tagged),
			want: true,
		},
		{
			name: "server-side gRPC Unauthenticated (clock skew) without prefix",
			err:  status.Error(codes.Unauthenticated, "Request had invalid authentication credentials."),
			want: false,
		},
		{name: "untagged helper error", err: helperExitError(t), want: false},
		{name: "GCS 503", err: &googleapi.Error{Code: 503}, want: false},
		{name: "GCS 401", err: &googleapi.Error{Code: 401}, want: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsCredentialFetchError(tc.err))
		})
	}
}

func TestDetermineRetryAction_CredentialFetchErrors(t *testing.T) {
	tagged := &CredentialFetchError{Attempts: 5, Err: authErrorWithStatus(http.StatusServiceUnavailable)}
	testCases := []struct {
		name string
		err  error
		want bool // ShouldRetryWithoutLogging
	}{
		// Credential-fetch failures are already retried at the token layer.
		{name: "tagged HTTP credential error", err: &url.Error{Op: "Get", URL: "u", Err: tagged}, want: false},
		// Must not be picked up by storage.ShouldRetry via auth.Error.Temporary().
		{name: "tagged temporary auth.Error", err: tagged, want: false},
		{name: "tagged gRPC credential error", err: status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", tagged), want: false},
		// Unchanged behavior for GCS errors and server-side Unauthenticated.
		{name: "GCS 503", err: &googleapi.Error{Code: 503}, want: true},
		{name: "GCS 401", err: &googleapi.Error{Code: 401}, want: true},
		{name: "server-side gRPC Unauthenticated", err: status.Error(codes.Unauthenticated, "invalid credentials"), want: true},
		{name: "gRPC Unavailable", err: status.Error(codes.Unavailable, "unavailable"), want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ShouldRetryWithoutLogging(tc.err))
			if IsCredentialFetchError(tc.err) {
				assert.False(t, ShouldRetryOnMount(tc.err))
			}
		})
	}
}

// Compile-time interface checks.
var _ oauth2.TokenSource = (*credRetryingTokenSource)(nil)
var _ auth.TokenProvider = (*credRetryingTokenProvider)(nil)
