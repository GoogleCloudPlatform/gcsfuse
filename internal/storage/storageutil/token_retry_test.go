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

// fastPolicy returns a credential retry policy with tiny backoffs for tests.
func fastPolicy(maxAttempts int, budget time.Duration) CredentialRetryPolicy {
	return CredentialRetryPolicy{
		Budget:            budget,
		MaxAttempts:       maxAttempts,
		PerAttemptTimeout: time.Second,
		InitialBackoff:    time.Millisecond,
		MaxBackoff:        2 * time.Millisecond,
		Multiplier:        2,
	}
}

// scriptedTokenProvider returns the scripted errors in order, then tokens.
// It is safe for concurrent use and can optionally block each call.
type scriptedTokenProvider struct {
	mu    sync.Mutex
	errs  []error
	calls atomic.Int32
	delay time.Duration
	// lastCtx is the context of the last call.
	lastCtx context.Context
}

func (s *scriptedTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	idx := int(s.calls.Add(1)) - 1
	s.mu.Lock()
	s.lastCtx = ctx
	var err error
	if idx < len(s.errs) {
		err = s.errs[idx]
	}
	s.mu.Unlock()
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	if err != nil {
		return nil, err
	}
	return &auth.Token{Value: fmt.Sprintf("token-%d", idx)}, nil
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

func TestClassifyCredentialError(t *testing.T) {
	testCases := []struct {
		name string
		err  error
		want credentialErrorClass
	}{
		{name: "helper exit 1", err: helperExitError(t), want: credErrTransient},
		{name: "STS 429", err: stsStatusError(429), want: credErrTransient},
		{name: "STS 408", err: stsStatusError(408), want: credErrTransient},
		{name: "IAM 500", err: stsStatusError(500), want: credErrTransient},
		{name: "IAM 502", err: stsStatusError(502), want: credErrTransient},
		{name: "IAM 503", err: stsStatusError(503), want: credErrTransient},
		{name: "IAM 504", err: stsStatusError(504), want: credErrTransient},
		{name: "IAM 403", err: stsStatusError(403), want: credErrPermanent},
		{name: "STS 401", err: stsStatusError(401), want: credErrPermanent},
		{name: "STS 400", err: stsStatusError(400), want: credErrPermanent},
		{name: "wrapped STS 503", err: fmt.Errorf("outer: %w", stsStatusError(503)), want: credErrTransient},
		{name: "auth.Error 503", err: authErrorWithStatus(503), want: credErrTransient},
		{name: "auth.Error 502", err: authErrorWithStatus(502), want: credErrTransient},
		{name: "auth.Error 403", err: authErrorWithStatus(403), want: credErrPermanent},
		{name: "MDS 500", err: &metadata.Error{Code: 500}, want: credErrTransient},
		{name: "MDS 400 (transient during GKE start-up)", err: &metadata.Error{Code: 400}, want: credErrTransient},
		{name: "MDS 404", err: &metadata.Error{Code: 404}, want: credErrPermanent},
		{name: "oauth2 RetrieveError 503", err: &oauth2.RetrieveError{Response: &http.Response{StatusCode: 503}}, want: credErrTransient},
		{name: "oauth2 RetrieveError 401", err: &oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}, want: credErrPermanent},
		{name: "helper not found", err: fmt.Errorf("credentials: executable command failed: %w", exec.ErrNotFound), want: credErrPermanent},
		{name: "executables not allowed", err: errors.New("credentials: executables need to be explicitly allowed (set GOOGLE_EXTERNAL_ACCOUNT_ALLOW_EXECUTABLES to '1') to run"), want: credErrPermanent},
		{name: "unsupported version", err: errors.New("credentials: executable contains unsupported version: 2"), want: credErrPermanent},
		{name: "per-attempt timeout", err: context.DeadlineExceeded, want: credErrTransient},
		{name: "unknown", err: errors.New("connection reset by peer"), want: credErrTransient},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, classifyCredentialError(tc.err))
		})
	}
}

func TestRetryingTokenProvider_SuccessFirstAttempt(t *testing.T) {
	base := &scriptedTokenProvider{}
	p := newRetryingTokenProvider(base, fastPolicy(5, time.Second))

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token-0", tok.Value)
	assert.EqualValues(t, 1, base.calls.Load())
}

func TestRetryingTokenProvider_RecoversFromTransientErrors(t *testing.T) {
	testCases := []struct {
		name string
		errs []error
	}{
		{name: "helper exit 1", errs: []error{helperExitError(t)}},
		{name: "STS 429 then IAM 503", errs: []error{stsStatusError(429), stsStatusError(503)}},
		{name: "MDS 503", errs: []error{&metadata.Error{Code: 503}}},
		{name: "temporary auth.Error", errs: []error{authErrorWithStatus(503)}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			base := &scriptedTokenProvider{errs: tc.errs}
			p := newRetryingTokenProvider(base, fastPolicy(5, time.Second))

			tok, err := p.Token(context.Background())

			require.NoError(t, err)
			assert.Equal(t, fmt.Sprintf("token-%d", len(tc.errs)), tok.Value)
			assert.EqualValues(t, len(tc.errs)+1, base.calls.Load())
		})
	}
}

func TestRetryingTokenProvider_PermanentErrorFailsFast(t *testing.T) {
	testCases := []struct {
		name             string
		err              error
		wantAccessDenied bool
	}{
		{name: "plain-string IAM 403", err: stsStatusError(403), wantAccessDenied: false},
		{name: "typed auth.Error 403", err: authErrorWithStatus(403), wantAccessDenied: true},
		{name: "typed auth.Error 401", err: authErrorWithStatus(401), wantAccessDenied: true},
		{name: "executables not allowed", err: errors.New("credentials: executables need to be explicitly allowed"), wantAccessDenied: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			base := &scriptedTokenProvider{errs: []error{tc.err, tc.err, tc.err}}
			p := newRetryingTokenProvider(base, fastPolicy(5, time.Second))

			_, err := p.Token(context.Background())

			var cfe *CredentialFetchError
			require.ErrorAs(t, err, &cfe)
			assert.True(t, cfe.Permanent)
			assert.Equal(t, 1, cfe.Attempts)
			assert.Equal(t, tc.wantAccessDenied, cfe.AccessDenied)
			assert.ErrorIs(t, err, tc.err)
			assert.EqualValues(t, 1, base.calls.Load())
		})
	}
}

func TestRetryingTokenProvider_MaxAttemptsExhausted(t *testing.T) {
	transient := stsStatusError(503)
	base := &scriptedTokenProvider{errs: []error{transient, transient, transient, transient, transient}}
	p := newRetryingTokenProvider(base, fastPolicy(3, time.Minute))

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.False(t, cfe.Permanent)
	assert.False(t, cfe.AccessDenied)
	assert.Equal(t, 3, cfe.Attempts)
	assert.EqualValues(t, 3, base.calls.Load())
	assert.True(t, IsCredentialFetchError(err))
}

func TestRetryingTokenProvider_BudgetExhausted(t *testing.T) {
	errs := make([]error, 1000)
	for i := range errs {
		errs[i] = helperExitError(t)
	}
	base := &scriptedTokenProvider{errs: errs}
	policy := fastPolicy(0, 50*time.Millisecond) // no attempt cap: bounded by budget only
	p := newRetryingTokenProvider(base, policy)
	start := time.Now()

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.False(t, cfe.Permanent)
	assert.Greater(t, cfe.Attempts, 1)
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestRetryingTokenProvider_CoalescesConcurrentCallers(t *testing.T) {
	transient := helperExitError(t)
	// Each base call takes a while, so that all callers join the same loop.
	base := &scriptedTokenProvider{errs: []error{transient, transient}, delay: 20 * time.Millisecond}
	p := newRetryingTokenProvider(base, fastPolicy(5, 5*time.Second))
	const callers = 50
	var wg sync.WaitGroup
	tokens := make([]string, callers)
	errs := make([]error, callers)

	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok, err := p.Token(context.Background())
			errs[i] = err
			if tok != nil {
				tokens[i] = tok.Value
			}
		}()
	}
	wg.Wait()

	for i := range callers {
		require.NoError(t, errs[i])
		assert.Equal(t, "token-2", tokens[i])
	}
	// One shared loop: 2 failures + 1 success, regardless of the number of callers.
	assert.EqualValues(t, 3, base.calls.Load())
}

func TestRetryingTokenProvider_CancelledCallerDoesNotFailOthers(t *testing.T) {
	transient := helperExitError(t)
	base := &scriptedTokenProvider{errs: []error{transient, transient}, delay: 20 * time.Millisecond}
	p := newRetryingTokenProvider(base, fastPolicy(5, 5*time.Second))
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
	// Cancellation is not a credential failure (maps to EINTR, not EIO/EACCES).
	assert.False(t, IsCredentialFetchError(gotLeaderErr))
}

func TestRetryingTokenProvider_AlreadyCancelledContext(t *testing.T) {
	base := &scriptedTokenProvider{}
	p := newRetryingTokenProvider(base, fastPolicy(5, time.Second))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := p.Token(ctx)

	assert.ErrorIs(t, err, context.Canceled)
	assert.EqualValues(t, 0, base.calls.Load())
}

func TestRetryingTokenProvider_LoopIsDetachedFromCallerDeadline(t *testing.T) {
	base := &scriptedTokenProvider{}
	p := newRetryingTokenProvider(base, fastPolicy(5, time.Hour))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	_, err := p.Token(ctx)

	require.NoError(t, err)
	deadline, ok := base.lastCtx.Deadline()
	require.True(t, ok) // per-attempt timeout
	// The attempt deadline comes from the policy (1s), not the caller (1m).
	assert.Less(t, time.Until(deadline), 2*time.Second)
}

func TestRetryingTokenProvider_SetPolicy(t *testing.T) {
	transient := stsStatusError(503)
	base := &scriptedTokenProvider{errs: []error{transient, transient, transient, transient, transient, transient}}
	p := newRetryingTokenProvider(base, fastPolicy(5, time.Minute))
	p.SetPolicy(fastPolicy(2, time.Minute))

	_, err := p.Token(context.Background())

	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.Equal(t, 2, cfe.Attempts)
}

func TestRetryingTokenProvider_SharedBackoffLevel(t *testing.T) {
	transient := stsStatusError(503)
	base := &scriptedTokenProvider{errs: []error{transient, transient, transient}}
	policy := CredentialRetryPolicy{Budget: time.Minute, MaxAttempts: 2, InitialBackoff: time.Millisecond, MaxBackoff: 8 * time.Millisecond, Multiplier: 2}
	p := newRetryingTokenProvider(base, policy)

	// First loop: 2 attempts, 1 backoff.
	_, err := p.Token(context.Background())
	require.Error(t, err)
	assert.EqualValues(t, 1, p.backoffLevel.Load())
	// Second loop continues from the previous backoff level, then succeeds.
	_, err = p.Token(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 0, p.backoffLevel.Load())
}

func TestRetryingTokenProvider_UnlimitedMountPolicy(t *testing.T) {
	// Budget=0 and MaxAttempts=0 (mount with --max-retry-attempts=0): transient
	// errors are retried until success, permanent errors still fail fast.
	unlimited := fastPolicy(0, 0)
	transient := helperExitError(t)
	errs := make([]error, 20)
	for i := range errs {
		errs[i] = transient
	}
	base := &scriptedTokenProvider{errs: errs}
	p := newRetryingTokenProvider(base, unlimited)

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token-20", tok.Value)
	assert.EqualValues(t, 21, base.calls.Load())

	permanent := &scriptedTokenProvider{errs: []error{stsStatusError(403)}}
	_, err = newRetryingTokenProvider(permanent, unlimited).Token(context.Background())
	var cfe *CredentialFetchError
	require.ErrorAs(t, err, &cfe)
	assert.True(t, cfe.Permanent)
	assert.EqualValues(t, 1, permanent.calls.Load())
}

func TestRetryingTokenProvider_NextBackoff(t *testing.T) {
	p := newRetryingTokenProvider(&scriptedTokenProvider{}, ServingCredentialRetryPolicy)
	policy := ServingCredentialRetryPolicy
	var got []time.Duration
	for range 7 {
		got = append(got, p.nextBackoff(&policy))
	}

	assert.Equal(t, []time.Duration{
		500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 8 * time.Second, 8 * time.Second,
	}, got)
}

func TestServingPolicyFitsBudget(t *testing.T) {
	// Sum of the backoff ceilings across MaxAttempts-1 sleeps should be close to
	// the budget, so that the attempt cap and the budget are consistent.
	p := newRetryingTokenProvider(&scriptedTokenProvider{}, ServingCredentialRetryPolicy)
	policy := ServingCredentialRetryPolicy
	var total time.Duration
	for range policy.MaxAttempts - 1 {
		total += p.nextBackoff(&policy)
	}
	assert.LessOrEqual(t, total, 2*policy.Budget)
	assert.GreaterOrEqual(t, total, policy.Budget/2)
}

func TestIsCredentialFetchError(t *testing.T) {
	tagged := &CredentialFetchError{Attempts: 5, Err: stsStatusError(503)}
	denied := &CredentialFetchError{Attempts: 1, Permanent: true, AccessDenied: true, Err: authErrorWithStatus(403)}
	testCases := []struct {
		name       string
		err        error
		want       bool
		wantDenied bool
	}{
		{name: "nil", err: nil},
		{name: "tagged", err: tagged, want: true},
		{name: "tagged wrapped by url.Error (HTTP path)", err: &url.Error{Op: "Get", URL: "https://storage.googleapis.com", Err: tagged}, want: true},
		{name: "tagged wrapped with %w", err: fmt.Errorf("stat: %w", tagged), want: true},
		{name: "tagged wrapped with %v (text fallback)", err: fmt.Errorf("stat: %v", tagged), want: true},
		{name: "access denied", err: denied, want: true, wantDenied: true},
		{name: "access denied wrapped with %v", err: fmt.Errorf("stat: %v", denied), want: true, wantDenied: true},
		{
			name: "gRPC per-RPC creds error with prefix",
			err:  status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", tagged),
			want: true,
		},
		{
			name:       "gRPC per-RPC creds access denied",
			err:        status.Errorf(codes.Unauthenticated, "transport: per-RPC creds failed due to error: %v", denied),
			want:       true,
			wantDenied: true,
		},
		{
			name: "server-side gRPC Unauthenticated (clock skew) without prefix",
			err:  status.Error(codes.Unauthenticated, "Request had invalid authentication credentials."),
		},
		{name: "untagged helper error", err: helperExitError(t)},
		{name: "GCS 503", err: &googleapi.Error{Code: 503}},
		{name: "GCS 401", err: &googleapi.Error{Code: 401}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsCredentialFetchError(tc.err))
			assert.Equal(t, tc.wantDenied, IsCredentialAccessDenied(tc.err))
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

// Compile-time interface check.
var _ auth.TokenProvider = (*retryingTokenProvider)(nil)
