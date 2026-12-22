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
	"io/fs"
	"math/rand/v2"
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/compute/metadata"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Credential-fetch retry policy.
//
// Credential-fetch failures (credential helper / STS / IAMCredentials / MDS /
// token URL) are retried at the token layer by retryingTokenProvider, with a
// bounded wall-clock budget that is independent of --max-retry-attempts. Once
// the budget is exhausted (or the error is known to be permanent), the failure
// is returned as a *CredentialFetchError and the API-level retry loops do NOT
// retry it again. This keeps --max-retry-attempts meaning "GCS retries" only,
// lets transient credential failures recover, and makes permanently broken
// credentials fail in bounded time instead of hanging.

// CredentialRetryPolicy controls how retryingTokenProvider retries a failing
// credential fetch.
type CredentialRetryPolicy struct {
	// Budget is the total wall-clock time of one (shared) retry loop. 0 means
	// no time limit. If both Budget and MaxAttempts are 0, transient errors are
	// retried until they succeed (used at mount with --max-retry-attempts=0).
	Budget time.Duration
	// MaxAttempts caps the number of attempts in one retry loop. 0 means no cap.
	MaxAttempts int
	// PerAttemptTimeout bounds each individual token fetch. The executable
	// credential helper additionally enforces its own timeout.
	PerAttemptTimeout time.Duration
	// InitialBackoff, MaxBackoff and Multiplier define the exponential backoff
	// between attempts. Full jitter is applied: the actual sleep is uniformly
	// distributed in [0, backoff].
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Multiplier     float64
}

var (
	// ServingCredentialRetryPolicy is used while serving file system operations.
	// A blocked FUSE op waits at most ~Budget for a token. With coalescing, one
	// loop serves every concurrent op of the mount.
	ServingCredentialRetryPolicy = CredentialRetryPolicy{
		Budget:            30 * time.Second,
		MaxAttempts:       8,
		PerAttemptTimeout: 30 * time.Second,
		InitialBackoff:    500 * time.Millisecond,
		MaxBackoff:        8 * time.Second,
		Multiplier:        2,
	}
)

// MountCredentialRetryPolicy returns the credential retry policy used during
// mount when mount retries are enabled (--enable-mount-retries).
//
// It follows the user's GCS retry settings, exactly like the mount-time token
// retries did before: --max-retry-attempts (0 = unlimited, the default),
// --max-retry-sleep and --retry-multiplier, with no wall-clock limit. Mount
// start-up delays (metadata server readiness, IAM propagation, fleet-wide
// mount storms) can last minutes, and failing pod start-up is more expensive
// than waiting. Permanent errors still fail fast. Once the mount completes,
// the serving policy is used instead.
func MountCredentialRetryPolicy(config *StorageClientConfig) CredentialRetryPolicy {
	maxBackoff := config.MaxRetrySleep
	if maxBackoff <= 0 {
		maxBackoff = ServingCredentialRetryPolicy.MaxBackoff
	}
	multiplier := config.RetryMultiplier
	if multiplier <= 1 {
		multiplier = ServingCredentialRetryPolicy.Multiplier
	}
	return CredentialRetryPolicy{
		Budget:            0,
		MaxAttempts:       max(config.MaxRetryAttempts, 0),
		PerAttemptTimeout: DefaultRetryDeadline,
		InitialBackoff:    min(DefaultInitialBackoff, maxBackoff),
		MaxBackoff:        maxBackoff,
		Multiplier:        multiplier,
	}
}

const (
	// CredentialFetchErrPrefix is the GCSFuse-owned prefix of every
	// CredentialFetchError message. It survives gRPC's conversion of per-RPC
	// credential errors into status messages (which only keeps the error text),
	// and is used to recognize credential-fetch failures there.
	CredentialFetchErrPrefix = "gcsfuse: credential fetch failed"

	// credentialAccessDeniedMarker is part of the CredentialFetchError message
	// when the credential backend definitively denied access (typed HTTP
	// 401/403). Like the prefix, it survives gRPC's string-only conversion.
	credentialAccessDeniedMarker = "(access denied)"

	singleflightTokenKey = "token"
)

// CredentialFetchError tags an error returned while fetching an access token
// (as opposed to an error returned by GCS). The original error is preserved and
// reachable via errors.As / errors.Is.
type CredentialFetchError struct {
	// Attempts is the number of token fetches made by the retry loop.
	Attempts int
	// Elapsed is the wall-clock time spent in the retry loop.
	Elapsed time.Duration
	// Permanent is true when retries were stopped because the error is known
	// to be permanent (as opposed to the retry budget being exhausted).
	Permanent bool
	// AccessDenied is true when the credential backend returned a typed HTTP
	// 401/403. Only this case is mapped to EACCES; everything else maps to EIO.
	AccessDenied bool
	// Err is the last error returned by the underlying token provider.
	Err error
}

func (e *CredentialFetchError) Error() string {
	prefix := CredentialFetchErrPrefix
	if e.AccessDenied {
		prefix += " " + credentialAccessDeniedMarker
	}
	return fmt.Sprintf("%s after %d attempt(s) in %v: %v", prefix, e.Attempts, e.Elapsed.Round(time.Millisecond), e.Err)
}

func (e *CredentialFetchError) Unwrap() error {
	return e.Err
}

// IsCredentialFetchError reports whether err is (or wraps) a credential-fetch
// failure produced by retryingTokenProvider.
//
// It recognizes:
//   - HTTP / direct paths: a *CredentialFetchError anywhere in the chain.
//   - gRPC paths: grpc-go turns per-RPC credential errors into
//     codes.Unauthenticated with the error text in the message, so the typed
//     error is lost; the GCSFuse-owned prefix in the message is used instead.
//     Server-side Unauthenticated errors (e.g. clock skew) don't contain the
//     prefix and are therefore not matched.
//   - Any layer that wrapped the error with %v instead of %w (text fallback).
func IsCredentialFetchError(err error) bool {
	if err == nil {
		return false
	}
	var cfe *CredentialFetchError
	if errors.As(err, &cfe) {
		return true
	}
	return strings.Contains(credentialErrText(err), CredentialFetchErrPrefix)
}

// IsCredentialAccessDenied reports whether err is a credential-fetch failure
// where the credential backend definitively denied access (typed HTTP 401/403).
func IsCredentialAccessDenied(err error) bool {
	if err == nil {
		return false
	}
	var cfe *CredentialFetchError
	if errors.As(err, &cfe) {
		return cfe.AccessDenied
	}
	text := credentialErrText(err)
	return strings.Contains(text, CredentialFetchErrPrefix+" "+credentialAccessDeniedMarker)
}

func credentialErrText(err error) string {
	if st, ok := status.FromError(err); ok && st.Code() == codes.Unauthenticated {
		return st.Message()
	}
	return err.Error()
}

// credentialErrorClass is the retry classification of a credential-fetch error.
type credentialErrorClass int

const (
	// credErrTransient errors are retried within the retry budget. Unknown
	// errors are treated as transient (the retry loop is bounded).
	credErrTransient credentialErrorClass = iota
	// credErrPermanent errors are not retried.
	credErrPermanent
)

// goAuthStatusCodeRe matches the plain-string HTTP errors returned by
// cloud.google.com/go/auth's STS exchange and IAMCredentials impersonation:
// fmt.Errorf("credentials: status code %d: %s", ...). These are not typed
// errors today, so the status code is parsed from the message.
// TODO: Remove once cloud.google.com/go/auth returns *auth.Error for these.
var goAuthStatusCodeRe = regexp.MustCompile(`credentials: status code (\d{3})`)

// permanentCredentialConfigErrors are cloud.google.com/go/auth error messages
// that indicate a broken credential configuration, which retrying can't fix.
var permanentCredentialConfigErrors = []string{
	"executables need to be explicitly allowed",
	"contains unsupported version",
	"contains unsupported token type",
}

// classifyHTTPStatus classifies the HTTP status code of a credential backend
// response (STS, IAMCredentials, OAuth2 token endpoint, token URL).
func classifyHTTPStatus(code int) credentialErrorClass {
	switch {
	case code == http.StatusRequestTimeout, code == http.StatusTooManyRequests, code >= http.StatusInternalServerError:
		return credErrTransient
	case code >= http.StatusBadRequest:
		return credErrPermanent
	default:
		return credErrTransient
	}
}

// classifyCredentialError decides whether a credential-fetch error should be
// retried.
func classifyCredentialError(err error) credentialErrorClass {
	// MDS / oauth2 errors keep the existing transient classification (which
	// also treats MDS 400 as transient, e.g. during GKE metadata start-up).
	if isTransientMDSError(err) {
		return credErrTransient
	}
	var metaErr *metadata.Error
	if errors.As(err, &metaErr) {
		return credErrPermanent
	}
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) && retrieveErr.Response != nil {
		return credErrPermanent
	}

	var authErr *auth.Error
	if errors.As(err, &authErr) && authErr.Response != nil {
		return classifyHTTPStatus(authErr.Response.StatusCode)
	}

	if m := goAuthStatusCodeRe.FindStringSubmatch(err.Error()); m != nil {
		if code, convErr := strconv.Atoi(m[1]); convErr == nil {
			return classifyHTTPStatus(code)
		}
	}

	// Missing credential helper binary.
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return credErrPermanent
	}
	msg := err.Error()
	for _, s := range permanentCredentialConfigErrors {
		if strings.Contains(msg, s) {
			return credErrPermanent
		}
	}

	// Executable helper failures (non-zero exit, timeout), network errors,
	// per-attempt timeouts, malformed responses and anything unknown.
	return credErrTransient
}

// isCredentialAccessDenied reports whether a raw credential-fetch error is a
// typed HTTP 401/403. Plain-string go/auth errors are intentionally not
// considered, so that EACCES is only returned for definitive, typed denials.
func isCredentialAccessDenied(err error) bool {
	isDenied := func(code int) bool {
		return code == http.StatusUnauthorized || code == http.StatusForbidden
	}
	var authErr *auth.Error
	if errors.As(err, &authErr) && authErr.Response != nil {
		return isDenied(authErr.Response.StatusCode)
	}
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) && retrieveErr.Response != nil {
		return isDenied(retrieveErr.Response.StatusCode)
	}
	var metaErr *metadata.Error
	if errors.As(err, &metaErr) {
		return isDenied(metaErr.Code)
	}
	return false
}

// retryingTokenProvider wraps an auth.TokenProvider (normally go/auth's cached
// token provider) with bounded, coalesced retries of credential-fetch failures.
//
//   - Coalescing: all concurrent callers share a single retry loop
//     (singleflight), so there is at most one token fetch in flight per
//     provider. Without this, go/auth's cachedTokenProvider shares a
//     successful fetch with waiters but makes every waiter repeat a failed
//     fetch, multiplying load on STS / IAMCredentials / the credential helper.
//   - Detached loop: the shared loop doesn't use any single caller's context,
//     so one caller's cancellation (e.g. FUSE interrupt) doesn't fail the
//     others. A cancelled caller stops waiting and gets its context error.
//   - Budget: the loop is bounded by CredentialRetryPolicy (wall-clock budget
//     and/or attempt cap). The policy is switched from the mount policy to the
//     serving policy once the mount completes.
//   - Shared backoff: the backoff level is carried across loops and only reset
//     on success, so a persistent outage doesn't make every new loop restart
//     at the initial backoff.
//   - Classification: permanent errors (typed 4xx, config errors) fail fast.
//
// One retryingTokenProvider is shared by all GCS clients (control, gRPC and
// HTTP) of a mount; see ClientAuth.
type retryingTokenProvider struct {
	base   auth.TokenProvider
	policy atomic.Pointer[CredentialRetryPolicy]
	group  singleflight.Group
	// backoffLevel is the number of consecutive failed attempts (across
	// loops), used as the exponent of the backoff. Reset on success.
	backoffLevel atomic.Int32
}

func newRetryingTokenProvider(base auth.TokenProvider, policy CredentialRetryPolicy) *retryingTokenProvider {
	p := &retryingTokenProvider{base: base}
	p.SetPolicy(policy)
	return p
}

// SetPolicy replaces the retry policy used by subsequent retry loops.
func (p *retryingTokenProvider) SetPolicy(policy CredentialRetryPolicy) {
	p.policy.Store(&policy)
}

func (p *retryingTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("credential fetch interrupted: %w", err)
	}
	ch := p.group.DoChan(singleflightTokenKey, func() (any, error) {
		// Detached from the leader's cancellation and deadline: the result is
		// shared with every concurrent caller.
		return p.fetchWithRetry(context.WithoutCancel(ctx))
	})
	select {
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		return res.Val.(*auth.Token), nil
	case <-ctx.Done():
		// Untagged so that it maps to EINTR rather than to a credential error.
		return nil, fmt.Errorf("credential fetch interrupted: %w", ctx.Err())
	}
}

func (p *retryingTokenProvider) fetchWithRetry(ctx context.Context) (*auth.Token, error) {
	policy := p.policy.Load()
	start := time.Now()

	loopCtx, cancel := ctx, context.CancelFunc(func() {})
	if policy.Budget > 0 {
		loopCtx, cancel = context.WithTimeout(ctx, policy.Budget)
	}
	defer cancel()

	var (
		lastErr error
		class   credentialErrorClass
		attempt int
	)
	for {
		attempt++
		attemptCtx, attemptCancel := loopCtx, context.CancelFunc(func() {})
		if policy.PerAttemptTimeout > 0 {
			attemptCtx, attemptCancel = context.WithTimeout(loopCtx, policy.PerAttemptTimeout)
		}
		tok, err := p.base.Token(attemptCtx)
		attemptCancel()
		if err == nil {
			p.backoffLevel.Store(0)
			if attempt > 1 {
				logger.Infof("Credential fetch succeeded on attempt %d after %v", attempt, time.Since(start).Round(time.Millisecond))
			}
			return tok, nil
		}

		lastErr = err
		class = classifyCredentialError(err)
		if class == credErrPermanent {
			break
		}
		if policy.MaxAttempts > 0 && attempt >= policy.MaxAttempts {
			break
		}
		backoff := p.nextBackoff(policy)
		logger.Warnf("Credential fetch attempt %d failed, retrying with backoff up to %v: %v", attempt, backoff, err)
		if !sleepWithFullJitter(loopCtx, backoff) {
			// Retry budget exhausted.
			break
		}
	}

	cfe := &CredentialFetchError{
		Attempts:     attempt,
		Elapsed:      time.Since(start),
		Permanent:    class == credErrPermanent,
		AccessDenied: isCredentialAccessDenied(lastErr),
		Err:          lastErr,
	}
	logger.Errorf("%v (permanent: %t)", cfe, cfe.Permanent)
	return nil, cfe
}

// nextBackoff returns the backoff ceiling for the next sleep and advances the
// shared backoff level.
func (p *retryingTokenProvider) nextBackoff(policy *CredentialRetryPolicy) time.Duration {
	level := p.backoffLevel.Add(1) - 1
	backoff := float64(policy.InitialBackoff)
	for i := int32(0); i < level && backoff < float64(policy.MaxBackoff); i++ {
		backoff *= policy.Multiplier
	}
	return min(time.Duration(backoff), policy.MaxBackoff)
}

// sleepWithFullJitter sleeps for a uniformly random duration in [0, d]. It
// returns false if ctx is done before the sleep completes.
func sleepWithFullJitter(ctx context.Context, d time.Duration) bool {
	jittered := time.Duration(rand.Int64N(int64(max(d, 1)) + 1))
	timer := time.NewTimer(jittered)
	defer timer.Stop()
	select {
	case <-timer.C:
		return ctx.Err() == nil
	case <-ctx.Done():
		return false
	}
}
