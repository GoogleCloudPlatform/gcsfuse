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
	"net"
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
	"cloud.google.com/go/storage"
	control "cloud.google.com/go/storage/control/apiv2"
	"cloud.google.com/go/storage/control/apiv2/controlpb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// testPolicy returns a credential retry policy with tiny backoffs.

// NewRetryConfigForTesting creates a RetryConfig with custom parameters for
// tests. The total retry budget is effectively unlimited (an hour); tests
// that need a budget set TotalRetryBudget.
func NewRetryConfigForTesting(retryDeadline, initialBackoff, maxRetrySleep time.Duration, retryMultiplier float64, maxAttempts int) *RetryConfig {
	return &RetryConfig{
		RetryDeadline:    retryDeadline,
		TotalRetryBudget: time.Hour,
		MaxAttempts:      maxAttempts,
		BackoffConfig: exponentialBackoffConfig{
			initial:    initialBackoff,
			max:        maxRetrySleep,
			multiplier: retryMultiplier,
		},
	}
}

// testPolicy returns a fast test policy; budget 0 means no budget.
func testPolicy(maxAttempts int, budget time.Duration) credentialRetryPolicy {
	retryConfig := NewRetryConfigForTesting(time.Second, time.Millisecond, 2*time.Millisecond, 2, maxAttempts)
	if budget > 0 {
		retryConfig.TotalRetryBudget = budget
	}
	return credentialRetryPolicy{retryConfig: retryConfig}
}

// scriptedTokenProvider returns the scripted errors in order, then tokens.
type scriptedTokenProvider struct {
	errs  []error
	calls atomic.Int32
	delay time.Duration
	// loopCalls counts calls made by the retry loop (which sets a per-attempt
	// deadline); fast-path calls pass the caller's context unchanged.
	loopCalls atomic.Int32
}

func (s *scriptedTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	idx := int(s.calls.Add(1)) - 1
	if _, ok := ctx.Deadline(); ok {
		s.loopCalls.Add(1)
	}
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
		{name: "MDS 400 (serving)", err: &metadata.Error{Code: 400}, want: false},
		{name: "MDS 404", err: &metadata.Error{Code: 404}, want: false},
		{name: "oauth2 RetrieveError 401", err: &oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}, want: false},
		// --token-url: the token URL provider returns *auth.Error with the response.
		{name: "token-url 400", err: authErrorWithStatus(400), want: false},
		{name: "token-url 503", err: authErrorWithStatus(503), want: true},
		{name: "token-url 429", err: authErrorWithStatus(429), want: true},
		{name: "wrapped MDS 400 (serving)", err: fmt.Errorf("credentials: cannot fetch token: %w", &metadata.Error{Code: 400}), want: false},
		{name: "helper not found", err: fmt.Errorf("credentials: executable command failed: %w", exec.ErrNotFound), want: false},
		{name: "executables not allowed", err: errors.New("credentials: executables need to be explicitly allowed"), want: false},
		// Credential helper output errors (go/auth executable_provider.go).
		{name: "helper invalid JSON", err: fmt.Errorf("credentials: unable to parse %q: %v", "executable", "not json"), want: false},
		{name: "helper missing field", err: fmt.Errorf("credentials: %q missing %q field", "executable", "id_token"), want: false},
		{name: "helper failure mentioning missing stays retryable", err: fmt.Errorf("credentials: response contains unsuccessful response: (%v) %v", "401", `token "abc" missing "scope"`), want: true},
		{name: "helper malformed failure", err: errors.New("credentials: response must include `error` and `message` fields when unsuccessful"), want: false},
		{name: "helper reported failure", err: errors.New("credentials: response contains unsuccessful response: (401) Caller not authorized."), want: true},
		{name: "helper returned expired token", err: errors.New("credentials: the token returned by the executable is expired"), want: true},
		// IAMCredentials response parse errors aren't helper output errors.
		{name: "IAM unable to parse response", err: fmt.Errorf("credentials: unable to parse response: %w", errors.New("unexpected EOF")), want: true},
		{name: "per-attempt timeout", err: context.DeadlineExceeded, want: true},
		{name: "unknown", err: errors.New("connection reset by peer"), want: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Serving phase (no 400 retries).
			assert.Equal(t, tc.want, isRetryableCredentialError(tc.err, false))
		})
	}
}

// During mount on GKE (retryBadRequest), HTTP 400 from any credential backend
// is retried (GKE workload identity / metadata server can return 400
// transiently while a pod starts); otherwise it fails fast. Other
// errors are classified the same either way.
func TestIsRetryableCredentialError_BadRequestDuringMount(t *testing.T) {
	tokenURL := func(code int) error {
		return authErrorWithStatus(code)
	}
	testCases := []struct {
		name        string
		err         error
		wantMount   bool
		wantServing bool
	}{
		{name: "STS 400", err: stsStatusError(400), wantMount: true, wantServing: false},
		{name: "auth.Error 400", err: authErrorWithStatus(400), wantMount: true, wantServing: false},
		{name: "token-url 400", err: tokenURL(400), wantMount: true, wantServing: false},
		{name: "MDS 400", err: &metadata.Error{Code: 400}, wantMount: true, wantServing: false},
		{name: "IAM 403", err: stsStatusError(403), wantMount: false, wantServing: false},
		{name: "STS 401", err: stsStatusError(401), wantMount: false, wantServing: false},
		{name: "STS 503", err: stsStatusError(503), wantMount: true, wantServing: true},
		{name: "executables not allowed", err: errors.New("credentials: executables need to be explicitly allowed"), wantMount: false, wantServing: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantMount, isRetryableCredentialError(tc.err, true), "mount")
			assert.Equal(t, tc.wantServing, isRetryableCredentialError(tc.err, false), "serving")
		})
	}
}

func TestRetryingTokenProvider_BadRequestRetriedOnlyDuringMount(t *testing.T) {
	mountPolicy := testPolicy(5, time.Second)
	mountPolicy.retryBadRequest = true

	t.Run("mount", func(t *testing.T) {
		base := &scriptedTokenProvider{errs: []error{stsStatusError(400)}}
		p := newRetryingTokenProvider(base, mountPolicy)

		tok, err := p.Token(context.Background())

		require.NoError(t, err)
		assert.Equal(t, "token-1", tok.Value)
		assert.EqualValues(t, 2, base.calls.Load())
	})
	t.Run("serving", func(t *testing.T) {
		base := &scriptedTokenProvider{errs: []error{stsStatusError(400)}}
		p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

		_, err := p.Token(context.Background())

		assert.True(t, IsCredentialFetchError(err))
		assert.EqualValues(t, 1, base.calls.Load())
	})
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
			assert.Equal(t, tc.want, isRetryableCredentialError(tc.err, false), "serving, err: %v", tc.err)
			assert.Equal(t, tc.want, isRetryableCredentialError(tc.err, true), "mount, err: %v", tc.err)
		})
	}
}

// expiringTokenProvider returns tokens expiring after ttl, counting calls.
type expiringTokenProvider struct {
	ttl   time.Duration
	err   error
	calls atomic.Int32
}

func (e *expiringTokenProvider) Token(context.Context) (*auth.Token, error) {
	n := e.calls.Add(1)
	if e.err != nil {
		return nil, e.err
	}
	tok := &auth.Token{Value: fmt.Sprintf("token-%d", n)}
	if e.ttl != 0 {
		tok.Expiry = time.Now().Add(e.ttl)
	}
	return tok, nil
}

// ctxRecordingExpiringProvider returns tokens expiring after ttl and records
// whether each call's context had a deadline (the retry loop sets a per-attempt
// deadline; the fast path passes the caller's context unchanged). sameToken
// makes it return the same pointer every time, like go/auth while it caches a
// token.
type ctxRecordingExpiringProvider struct {
	ttl          time.Duration
	sameToken    bool
	failFirstN   int32
	calls        atomic.Int32
	withDeadline atomic.Int32
	cached       atomic.Pointer[auth.Token]
}

func (e *ctxRecordingExpiringProvider) Token(ctx context.Context) (*auth.Token, error) {
	n := e.calls.Add(1)
	if _, ok := ctx.Deadline(); ok {
		e.withDeadline.Add(1)
	}
	if n <= e.failFirstN {
		return nil, stsStatusError(503)
	}
	if e.sameToken {
		if tok := e.cached.Load(); tok != nil {
			return tok, nil
		}
	}
	tok := &auth.Token{Value: fmt.Sprintf("token-%d", n)}
	if e.ttl != 0 {
		tok.Expiry = time.Now().Add(e.ttl)
	}
	e.cached.Store(tok)
	return tok, nil
}

func TestRetryingTokenProvider_FastPath(t *testing.T) {
	testCases := []struct {
		name string
		ttl  time.Duration
		// Calls (out of 5) that went through the retry loop.
		wantLoopCalls int32
	}{
		{name: "valid token: go/auth called directly after the first fetch", ttl: time.Hour, wantLoopCalls: 1},
		{name: "token without expiry: go/auth called directly", ttl: 0, wantLoopCalls: 1},
		{name: "token about to expire: every call uses the retry loop", ttl: fastPathMinRemaining - 10*time.Second, wantLoopCalls: 5},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			base := &ctxRecordingExpiringProvider{ttl: tc.ttl, sameToken: true}
			p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

			for range 5 {
				tok, err := p.Token(context.Background())
				require.NoError(t, err)
				require.NotEmpty(t, tok.Value)
			}

			assert.EqualValues(t, 5, base.calls.Load(), "every call reaches go/auth")
			assert.Equal(t, tc.wantLoopCalls, base.withDeadline.Load(), "calls through the retry loop")
			assert.Same(t, base.cached.Load(), p.lastToken.Load())
		})
	}
}

func TestRetryingTokenProvider_NoFastPathUsesRetryLoop(t *testing.T) {
	// For a base that doesn't cache tokens, every call goes through the
	// retry loop, even with a valid token.
	base := &ctxRecordingExpiringProvider{ttl: time.Hour}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))
	p.noFastPath = true

	for range 3 {
		_, err := p.Token(context.Background())
		require.NoError(t, err)
	}

	assert.EqualValues(t, 3, base.withDeadline.Load(), "all calls through the retry loop")
}

func TestRetryingTokenProvider_FastPathStoresNewToken(t *testing.T) {
	// A new token from go/auth (e.g. after its background refresh) is stored.
	base := &ctxRecordingExpiringProvider{ttl: time.Hour}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

	first, err := p.Token(context.Background())
	require.NoError(t, err)
	second, err := p.Token(context.Background())
	require.NoError(t, err)

	assert.NotSame(t, first, second)
	assert.Same(t, second, p.lastToken.Load())
}

func TestRetryingTokenProvider_FastPathErrorFallsBackToRetryLoop(t *testing.T) {
	base := &ctxRecordingExpiringProvider{ttl: time.Hour, sameToken: true}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))
	_, err := p.Token(context.Background()) // first fetch via the loop
	require.NoError(t, err)
	// The next direct call fails once; the loop retries it.
	base.cached.Store(nil)
	base.failFirstN = base.calls.Load() + 1

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, tok.Value)
	assert.EqualValues(t, 2, base.withDeadline.Load(), "the fallback went through the retry loop")
}

func TestRetryingTokenProvider_FailureIsNotStored(t *testing.T) {
	base := &expiringTokenProvider{err: stsStatusError(403)}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))

	_, err1 := p.Token(context.Background())
	_, err2 := p.Token(context.Background())

	assert.True(t, IsCredentialFetchError(err1))
	assert.True(t, IsCredentialFetchError(err2))
	assert.Nil(t, p.lastToken.Load())
	assert.EqualValues(t, 2, base.calls.Load(), "each call must go to base through the retry loop")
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
		assert.NotEmpty(t, tokens[i])
	}
	// Callers share retry loops: one loop is 2 failures + 1 success. A caller
	// scheduled after a loop finished starts a new one (1 more call), so the
	// exact count depends on scheduling; without coalescing every caller would
	// run its own loop (>= callers calls).
	calls := base.loopCalls.Load()
	assert.GreaterOrEqual(t, calls, int32(3))
	assert.Less(t, calls, int32(callers/2), "token fetches were not coalesced")
}

// gatedTokenProvider blocks its first call until release is closed, signalling
// started when that call begins. It records whether the first call's context
// was still alive when released. Later calls return a token immediately.
type gatedTokenProvider struct {
	started       chan struct{}
	release       chan struct{}
	calls         atomic.Int32
	firstCtxAlive atomic.Bool
}

func newGatedTokenProvider() *gatedTokenProvider {
	return &gatedTokenProvider{started: make(chan struct{}), release: make(chan struct{})}
}

func (g *gatedTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	if g.calls.Add(1) == 1 {
		close(g.started)
		<-g.release
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		g.firstCtxAlive.Store(true)
		return &auth.Token{Value: "shared"}, nil
	}
	return &auth.Token{Value: "later"}, nil
}

func TestRetryingTokenProvider_CancelledCallerDoesNotFailOthers(t *testing.T) {
	base := newGatedTokenProvider()
	p := newRetryingTokenProvider(base, testPolicy(5, 5*time.Second))
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	leaderErr := make(chan error, 1)
	go func() {
		_, err := p.Token(leaderCtx)
		leaderErr <- err
	}()
	<-base.started // the leader's shared loop is now in its first token fetch

	// Cancel the leader while the shared loop is blocked: the leader stops
	// waiting with an interrupt error.
	cancelLeader()
	gotLeaderErr := <-leaderErr
	// A follower waits on the same (still running) loop.
	followerErr := make(chan error, 1)
	go func() {
		_, err := p.Token(context.Background())
		followerErr <- err
	}()
	close(base.release)

	require.NoError(t, <-followerErr)
	// The shared loop wasn't cancelled by the leader's cancellation.
	assert.True(t, base.firstCtxAlive.Load())
	assert.ErrorIs(t, gotLeaderErr, context.Canceled)
	var interrupted *CredentialFetchInterruptedError
	assert.ErrorAs(t, gotLeaderErr, &interrupted)
	assert.Equal(t, codes.Canceled, status.Code(gotLeaderErr))
	assert.False(t, IsCredentialFetchError(gotLeaderErr))
}

// perRPCTokenCreds mirrors how go/auth's grpctransport exposes a token
// provider to grpc-go as per-RPC credentials (Token error returned as-is).
type perRPCTokenCreds struct {
	tp auth.TokenProvider
}

func (c perRPCTokenCreds) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
	tok, err := c.tp.Token(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]string{"authorization": "Bearer " + tok.Value}, nil
}

func (perRPCTokenCreds) RequireTransportSecurity() bool { return false }

// errTokenProvider always fails with err.
type errTokenProvider struct{ err error }

func (p errTokenProvider) Token(context.Context) (*auth.Token, error) { return nil, p.err }

// bufconnWithTokenProvider returns a gRPC connection to an in-process server
// that authenticates calls through grpc-go's per-RPC credentials path, backed
// by tp.
func bufconnWithTokenProvider(t *testing.T, tp auth.TokenProvider) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	healthpb.RegisterHealthServer(srv, health.NewServer())
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(perRPCTokenCreds{tp: tp}))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// grpcCallWithTokenProvider makes a real gRPC call through grpc-go's per-RPC
// credentials path, backed by tp, and returns the RPC error.
func grpcCallWithTokenProvider(t *testing.T, ctx context.Context, tp auth.TokenProvider) error {
	t.Helper()
	_, err := healthpb.NewHealthClient(bufconnWithTokenProvider(t, tp)).Check(ctx, &healthpb.HealthCheckRequest{})
	return err
}

func TestRetryingTokenProvider_InterruptedErrorSurvivesGRPC(t *testing.T) {
	// Token fetch is slow; the caller gives up while waiting for it.
	slow := &scriptedTokenProvider{delay: 2 * time.Second}
	p := newRetryingTokenProvider(slow, testPolicy(5, 5*time.Second))

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(100*time.Millisecond, cancel)

		err := grpcCallWithTokenProvider(t, ctx, p)

		require.Error(t, err)
		assert.Equal(t, codes.Canceled, status.Code(err), "err: %v", err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Contains(t, err.Error(), "gcsfuse: credential fetch interrupted")
	})
	t.Run("deadline exceeded", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		err := grpcCallWithTokenProvider(t, ctx, p)

		require.Error(t, err)
		assert.Equal(t, codes.DeadlineExceeded, status.Code(err), "err: %v", err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})
	t.Run("control: plain error is flattened to Unauthenticated", func(t *testing.T) {
		err := grpcCallWithTokenProvider(t, context.Background(), errTokenProvider{err: fmt.Errorf("interrupted: %w", context.Canceled)})

		require.Error(t, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
		assert.NotErrorIs(t, err, context.Canceled)
	})
}

// stallFirstTokenProvider blocks the first call until its context is done
// (a stalled attempt), then returns tokens.
type stallFirstTokenProvider struct {
	calls atomic.Int32
}

func (s *stallFirstTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	if s.calls.Add(1) == 1 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return &auth.Token{Value: "after-stall"}, nil
}

func TestRetryingTokenProvider_StalledAttemptIsRetriedWithinBudget(t *testing.T) {
	base := &stallFirstTokenProvider{}
	retryConfig := NewRetryConfigForTesting(50*time.Millisecond, time.Millisecond, 2*time.Millisecond, 2, 8)
	retryConfig.TotalRetryBudget = time.Second
	policy := credentialRetryPolicy{retryConfig: retryConfig}
	p := newRetryingTokenProvider(base, policy)

	tok, err := p.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "after-stall", tok.Value)
	assert.EqualValues(t, 2, base.calls.Load())
}

func TestServingCredentialRetryPolicy_PerAttemptDeadlineLeavesRoomToRetry(t *testing.T) {
	p := servingCredentialRetryPolicy

	// At least two full attempts must fit in the budget.
	assert.LessOrEqual(t, 2*p.retryConfig.RetryDeadline, p.retryConfig.TotalRetryBudget)
}

func TestServingCredentialRetryPolicy_BudgetBelowGCSAttemptDeadline(t *testing.T) {
	// The shared loop must end (with a non-retryable CredentialFetchError)
	// before the per-attempt deadline of GCSFuse's GCS retry loops fires.
	assert.Less(t, servingCredentialRetryPolicy.retryConfig.TotalRetryBudget, DefaultRetryDeadline)
}

func TestRetryingTokenProvider_AlreadyCancelledContextStartsNoLoop(t *testing.T) {
	base := &expiringTokenProvider{ttl: time.Hour}
	p := newRetryingTokenProvider(base, testPolicy(5, time.Second))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := p.Token(ctx)

	var interrupted *CredentialFetchInterruptedError
	require.ErrorAs(t, err, &interrupted)
	assert.ErrorIs(t, err, context.Canceled)
	time.Sleep(20 * time.Millisecond) // a background loop would call base by now
	assert.EqualValues(t, 0, base.calls.Load(), "no retry loop must be started")
}

// A loop running under the unbounded mount policy switches to the new policy
// when it is replaced (MarkMountComplete) instead of retrying forever.
func TestRetryingTokenProvider_PolicyChangeStopsRunningLoop(t *testing.T) {
	base := &expiringTokenProvider{err: helperExitError(t)}
	p := newRetryingTokenProvider(base, testPolicy(0, 0)) // unlimited, no budget
	errCh := make(chan error, 1)
	go func() {
		_, err := p.Token(context.Background())
		errCh <- err
	}()
	require.Eventually(t, func() bool { return base.calls.Load() >= 3 }, 5*time.Second, time.Millisecond)

	p.setPolicy(testPolicy(2, time.Second))

	select {
	case err := <-errCh:
		assert.True(t, IsCredentialFetchError(err), "err: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("the running loop kept retrying after the policy changed")
	}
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
		{name: "tagged wrapped with %w", err: fmt.Errorf("stat: %w", tagged), want: true},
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

// The typed CredentialFetchError must survive grpc-go's per-RPC credentials
// path (it implements GRPCStatus), through the raw gRPC client, the Go storage
// gRPC client and the GAPIC storage control client.
func TestCredentialFetchErrorSurvivesGRPC(t *testing.T) {
	// Always fails with a non-retryable error, so every RPC gets a CredentialFetchError.
	failing := newRetryingTokenProvider(errTokenProvider{err: stsStatusError(403)}, testPolicy(5, time.Second))
	ctx := context.Background()

	assertTypedCredentialError := func(t *testing.T, err error) {
		t.Helper()
		require.Error(t, err)
		var cfe *CredentialFetchError
		assert.ErrorAs(t, err, &cfe, "err (%T): %v", err, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
		assert.False(t, ShouldRetryWithoutLogging(err))
	}

	t.Run("raw gRPC call", func(t *testing.T) {
		assertTypedCredentialError(t, grpcCallWithTokenProvider(t, ctx, failing))
	})
	t.Run("Go storage gRPC client", func(t *testing.T) {
		client, err := storage.NewGRPCClient(ctx, option.WithGRPCConn(bufconnWithTokenProvider(t, failing)))
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })

		_, err = client.Bucket("bucket").Object("object").Attrs(ctx)

		assertTypedCredentialError(t, err)
	})
	t.Run("GAPIC storage control client", func(t *testing.T) {
		client, err := control.NewStorageControlClient(ctx, option.WithGRPCConn(bufconnWithTokenProvider(t, failing)))
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })

		_, err = client.GetStorageLayout(ctx, &controlpb.GetStorageLayoutRequest{Name: "projects/_/buckets/bucket/storageLayout"})

		assertTypedCredentialError(t, err)
	})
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
