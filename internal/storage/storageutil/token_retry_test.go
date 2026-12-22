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
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/compute/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// testPolicy returns a credential retry policy with tiny backoffs.
func testPolicy(maxAttempts int, budget time.Duration) credentialRetryPolicy {
	return credentialRetryPolicy{
		retryConfig: NewRetryConfigForTesting(time.Second, time.Millisecond, 2*time.Millisecond, 2, maxAttempts),
		budget:      budget,
	}
}

// scriptedTokenProvider returns the scripted errors in order, then tokens.
type scriptedTokenProvider struct {
	errs  []error
	calls atomic.Int32
	delay time.Duration
}

func (s *scriptedTokenProvider) Token(context.Context) (*auth.Token, error) {
	idx := int(s.calls.Add(1)) - 1
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	if idx < len(s.errs) && s.errs[idx] != nil {
		return nil, s.errs[idx]
	}
	return &auth.Token{Value: fmt.Sprintf("token-%d", idx)}, nil
}

// Mirrors go/auth's error for a credential helper exiting with a non-zero code.
func helperExitError(t *testing.T) error {
	t.Helper()
	err := exec.Command("sh", "-c", "exit 1").Run()
	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr))
	return fmt.Errorf("credentials: executable command failed with exit code %v: %w", exitErr.ExitCode(), exitErr)
}

// Mirrors go/auth's error for STS / IAMCredentials non-2xx responses.
func stsStatusError(code int) error {
	return fmt.Errorf("credentials: status code %d: some body", code)
}

func authErrorWithStatus(code int) error {
	return &auth.Error{Response: &http.Response{StatusCode: code}, Body: []byte("body")}
}

func TestIsRetryableCredentialError(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "helper exit 1", err: helperExitError(t), want: true},
		{name: "STS 408", err: stsStatusError(408), want: true},
		{name: "STS 429", err: stsStatusError(429), want: true},
		{name: "IAM 500", err: stsStatusError(500), want: true},
		{name: "IAM 503", err: stsStatusError(503), want: true},
		{name: "wrapped IAM 503", err: fmt.Errorf("outer: %w", stsStatusError(503)), want: true},
		{name: "IAM 403", err: stsStatusError(403), want: false},
		{name: "STS 400", err: stsStatusError(400), want: false},
		{name: "auth.Error 502", err: authErrorWithStatus(502), want: true},
		{name: "auth.Error 401", err: authErrorWithStatus(401), want: false},
		{name: "MDS 503", err: &metadata.Error{Code: 503}, want: true},
		{name: "MDS 400 (transient during GKE start-up)", err: &metadata.Error{Code: 400}, want: true},
		{name: "MDS 404", err: &metadata.Error{Code: 404}, want: false},
		{name: "oauth2 RetrieveError 401", err: &oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}, want: false},
		{name: "helper not found", err: fmt.Errorf("credentials: executable command failed: %w", exec.ErrNotFound), want: false},
		{name: "executables not allowed", err: errors.New("credentials: executables need to be explicitly allowed"), want: false},
		{name: "per-attempt timeout", err: context.DeadlineExceeded, want: true},
		{name: "unknown", err: errors.New("connection reset by peer"), want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, isRetryableCredentialError(tc.err))
		})
	}
}

func TestIsRetryableCredentialError_HelperLaunchErrors(t *testing.T) {
	// Real os/exec errors, wrapped the way go/auth's executableError does.
	wrap := func(err error) error { return fmt.Errorf("credentials: executable command failed: %w", err) }
	dir := t.TempDir()
	notExecutable := filepath.Join(dir, "helper.sh")
	require.NoError(t, os.WriteFile(notExecutable, []byte("#!/bin/sh\n"), 0o644))
	missingAbs := exec.Command(filepath.Join(dir, "missing-helper")).Run()
	permDenied := exec.Command(notExecutable).Run()
	missingBare := exec.Command("gcsfuse-nonexistent-credential-helper").Run()
	_, missingTokenFile := os.Open(filepath.Join(dir, "missing-token"))

	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "missing helper (absolute path)", err: wrap(missingAbs), want: false},
		{name: "helper not executable", err: wrap(permDenied), want: false},
		{name: "missing helper (bare name)", err: wrap(missingBare), want: false},
		{
			name: "missing file-sourced subject token stays retryable",
			err:  fmt.Errorf("credentials: failed to open credential file %q: %w", "missing-token", missingTokenFile),
			want: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Error(t, tc.err)
			assert.Equal(t, tc.want, isRetryableCredentialError(tc.err), "err: %v", tc.err)
		})
	}
}

func TestRetryingTokenProvider_RecoversFromTransientErrors(t *testing.T) {
	base := &scriptedTokenProvider{errs: []error{helperExitError(t), stsStatusError(429), stsStatusError(503)}}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token-3", tok.Value)
	assert.EqualValues(t, 4, base.calls.Load())
}

func TestRetryingTokenProvider_NonRetryableErrorFailsFast(t *testing.T) {
	denied := stsStatusError(403)
	base := &scriptedTokenProvider{errs: []error{denied, denied}}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.ErrorContains(t, err, "credentials: status code 403")
	assert.EqualValues(t, 1, base.calls.Load())
}

func TestRetryingTokenProvider_MaxAttemptsExhausted(t *testing.T) {
	e := stsStatusError(503)
	base := &scriptedTokenProvider{errs: []error{e, e, e, e, e}}
	p := newRetryingTokenProvider(base, testPolicy(3, time.Minute))

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.EqualValues(t, 3, base.calls.Load())
	assert.True(t, IsCredentialFetchError(err))
}

func TestRetryingTokenProvider_BudgetExhausted(t *testing.T) {
	errs := make([]error, 10000)
	helperErr := helperExitError(t)
	for i := range errs {
		errs[i] = helperErr
	}
	p := newRetryingTokenProvider(&scriptedTokenProvider{errs: errs}, testPolicy(0, 50*time.Millisecond))
	start := time.Now()

	_, err := p.Token(context.Background())

	assert.True(t, IsCredentialFetchError(err))
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestRetryingTokenProvider_UnlimitedRetriesUntilSuccess(t *testing.T) {
	// Mount policy with --max-retry-attempts=0: no attempt cap and no budget.
	errs := make([]error, 20)
	helperErr := helperExitError(t)
	for i := range errs {
		errs[i] = helperErr
	}
	base := &scriptedTokenProvider{errs: errs}
	p := newRetryingTokenProvider(base, testPolicy(0, 0))

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token-20", tok.Value)
}

func TestRetryingTokenProvider_CoalescesConcurrentCallers(t *testing.T) {
	e := helperExitError(t)
	base := &scriptedTokenProvider{errs: []error{e, e}, delay: 20 * time.Millisecond}
	p := newRetryingTokenProvider(base, testPolicy(5, 5*time.Second))
	const callers = 50
	var wg sync.WaitGroup
	tokens := make([]string, callers)

	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok, err := p.Token(context.Background())
			if assert.NoError(t, err) {
				tokens[i] = tok.Value
			}
		}()
	}
	wg.Wait()

	for i := range callers {
		assert.Equal(t, "token-2", tokens[i])
	}
	// One shared loop: 2 failures + 1 success, regardless of the number of callers.
	assert.EqualValues(t, 3, base.calls.Load())
}

func TestRetryingTokenProvider_CancelledCallerDoesNotFailOthers(t *testing.T) {
	e := helperExitError(t)
	base := &scriptedTokenProvider{errs: []error{e, e}, delay: 20 * time.Millisecond}
	p := newRetryingTokenProvider(base, testPolicy(5, 5*time.Second))
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	leaderErr := make(chan error, 1)

	go func() {
		_, err := p.Token(leaderCtx)
		leaderErr <- err
	}()
	time.Sleep(5 * time.Millisecond) // let the leader start the shared loop
	cancelLeader()
	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token-2", tok.Value)
	gotLeaderErr := <-leaderErr
	assert.ErrorIs(t, gotLeaderErr, context.Canceled)
	assert.False(t, IsCredentialFetchError(gotLeaderErr))
}

func TestRetryingTokenProvider_SetPolicy(t *testing.T) {
	e := stsStatusError(503)
	base := &scriptedTokenProvider{errs: []error{e, e, e, e, e}}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Minute))
	p.setPolicy(testPolicy(2, time.Minute))

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.EqualValues(t, 2, base.calls.Load())
}

func TestIsCredentialFetchError(t *testing.T) {
	tagged := &CredentialFetchError{Err: stsStatusError(503)}
	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil},
		{name: "tagged", err: tagged, want: true},
		{name: "tagged wrapped by url.Error (HTTP path)", err: &url.Error{Op: "Get", URL: "u", Err: tagged}, want: true},
		{name: "tagged wrapped with %v", err: fmt.Errorf("stat: %v", tagged), want: true},
		{
			name: "gRPC per-RPC creds error",
			err:  status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", tagged),
			want: true,
		},
		{name: "server-side gRPC Unauthenticated", err: status.Error(codes.Unauthenticated, "invalid credentials")},
		{name: "untagged helper error", err: helperExitError(t)},
		{name: "GCS 401", err: &googleapi.Error{Code: 401}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsCredentialFetchError(tc.err))
		})
	}
}

func TestDetermineRetryAction_CredentialFetchErrors(t *testing.T) {
	tagged := &CredentialFetchError{Err: authErrorWithStatus(http.StatusServiceUnavailable)}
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

var _ auth.TokenProvider = (*retryingTokenProvider)(nil)
