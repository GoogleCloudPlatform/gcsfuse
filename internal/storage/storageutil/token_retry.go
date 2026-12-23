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
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/compute/metadata"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Credential-fetch failures (credential helper, STS, IAMCredentials, MDS, token
// URL) are retried by retryingTokenProvider, independently of the GCS retry
// loops. Once retries are exhausted, the failure is returned as a
// *CredentialFetchError, which the GCS retry loops don't retry again.

// credentialRetryPolicy is a RetryConfig plus an optional wall-clock budget
// for the whole retry loop (0 = no budget).
type credentialRetryPolicy struct {
	retryConfig *RetryConfig
	budget      time.Duration
	// retryBadRequest also retries HTTP 400 from credential backends (metadata
	// server, STS, IAMCredentials, token endpoints, --token-url). A 400 is
	// normally a permanent error, but on GKE the metadata server and workload
	// identity can transiently reject a valid request with 400 while a pod
	// starts (e.g. until its IAM bindings have propagated); failing the mount on
	// it would require a manual pod restart. It is therefore retried only during
	// mount and only on GKE. Everywhere else a 400 fails fast (EIO).
	retryBadRequest bool
}

// servingCredentialRetryPolicy is used while serving file system operations.
// The budget bounds one shared retry loop, not a FUSE op: a GCS request waits
// for the token at most until its own request deadline or the end of the
// loop, and go storage may retry the request (and wait again) after that.
//
// The budget (20s) is kept below DefaultRetryDeadline (30s), the per-attempt
// deadline of GCSFuse's GCS retry loops (e.g. the storage control client's
// GetStorageLayout and folder APIs). That way a request waiting for the token
// sees the loop's CredentialFetchError (not retried at the GCS level) before
// its own attempt deadline fires; otherwise it would get a retryable
// CredentialFetchInterruptedError and its next attempt would start a new
// loop, indefinitely with --max-retry-attempts=0.
//
// Each attempt is limited to 10s, half the budget, so a single stalled
// attempt (hung connection or credential helper) still leaves time to retry.
var servingCredentialRetryPolicy = credentialRetryPolicy{
	retryConfig: &RetryConfig{
		RetryDeadline:    10 * time.Second,
		TotalRetryBudget: 20 * time.Second,
		MaxAttempts:      8,
		BackoffConfig:    exponentialBackoffConfig{initial: 500 * time.Millisecond, max: 8 * time.Second, multiplier: 2},
	},
	budget: 20 * time.Second,
}

// mountCredentialRetryPolicy is used until the mount sequence completes
// (StorageHandle.MarkMountComplete), regardless of --enable-mount-retries.
// Like GetStorageLayout's retries of gRPC Unauthenticated (which is how token
// failures surfaced at mount before), it follows the user's GCS retry
// settings (--max-retry-attempts, 0 = unlimited) and its total retry budget
// (DefaultTotalRetryBudget). On GKE it also retries HTTP 400 (see
// retryBadRequest).
// Permanent errors (other 4xx, missing credential helper, configuration
// errors) still fail fast.
func mountCredentialRetryPolicy(config *StorageClientConfig) credentialRetryPolicy {
	return credentialRetryPolicy{
		retryConfig:     NewRetryConfig(config, DefaultRetryDeadline, DefaultTotalRetryBudget, DefaultInitialBackoff),
		retryBadRequest: config.IsGKE,
	}
}

// CredentialFetchInterruptedError is returned by retryingTokenProvider.Token
// when the caller's context is done (cancelled or deadline exceeded) before
// the shared retry loop finished. It is not a CredentialFetchError: the
// operation was interrupted, it did not fail to authenticate.
//
// It unwraps to the context error, so errors.Is(err, context.Canceled) works
// on the HTTP path (EINTR in errno). It also implements GRPCStatus, which makes
// grpc-go pass it through per-RPC credentials unchanged (codes.Canceled /
// codes.DeadlineExceeded) instead of flattening it into an Unauthenticated
// status that only keeps the text (which errno would map to EACCES). So the
// same typed error, and errors.Is(err, context.Canceled), reach errno on the
// gRPC path too.
type CredentialFetchInterruptedError struct {
	Err error
}

func (e *CredentialFetchInterruptedError) Error() string {
	return fmt.Sprintf("gcsfuse: credential fetch interrupted: %v", e.Err)
}

func (e *CredentialFetchInterruptedError) Unwrap() error {
	return e.Err
}

// GRPCStatus returns codes.Canceled or codes.DeadlineExceeded (from the
// context error).
func (e *CredentialFetchInterruptedError) GRPCStatus() *status.Status {
	return status.New(status.FromContextError(e.Err).Code(), e.Error())
}

// CredentialFetchError is returned when fetching an access token failed after
// retries (as opposed to an error returned by GCS). It intentionally has no
// Unwrap: generic checks in errno() (e.g. syscall.Errno, context.Canceled)
// must not match errors from inside the credential flow, such as ENOENT for a
// missing credential helper binary.
//
// It implements GRPCStatus (codes.Unauthenticated), so grpc-go passes it
// through per-RPC credentials unchanged instead of flattening it into a new
// status that only keeps the text. The typed error therefore reaches callers
// on both the HTTP and the gRPC path, and errors.As is enough to detect it.
type CredentialFetchError struct {
	Err error
}

func (e *CredentialFetchError) Error() string {
	return fmt.Sprintf("gcsfuse: credential fetch failed: %v", e.Err)
}

func (e *CredentialFetchError) GRPCStatus() *status.Status {
	return status.New(codes.Unauthenticated, e.Error())
}

// IsCredentialFetchError reports whether err is or wraps a CredentialFetchError.
func IsCredentialFetchError(err error) bool {
	var cfe *CredentialFetchError
	return errors.As(err, &cfe)
}

// goAuthStatusCodeRe matches the plain-string HTTP errors returned by go/auth
// (v0.20.0) for STS (credentials/internal/stsexchange/sts_exchange.go),
// IAMCredentials (credentials/internal/impersonate/impersonate.go) and URL-
// sourced subject tokens (credentials/internal/externalaccount/url_provider.go):
// fmt.Errorf("credentials: status code %d: %s", ...).
var goAuthStatusCodeRe = regexp.MustCompile(`credentials: status code (\d{3})`)

// permanentCredentialErrors are go/auth errors for broken credential
// configurations or credential helper output, which retrying can't fix.
// Source (go/auth v0.20.0,
// credentials/internal/externalaccount/executable_provider.go):
//   - executableSubjectProvider.subjectToken: "credentials: executables need
//     to be explicitly allowed (set GOOGLE_EXTERNAL_ACCOUNT_ALLOW_EXECUTABLES
//     to '1') to run"
//   - unsupportedVersionError: "credentials: %v contains unsupported version: %v"
//   - tokenTypeError: "credentials: %v contains unsupported token type"
//   - jsonParsingError (helper printed invalid JSON):
//     "credentials: unable to parse %q: %v". The quote distinguishes it from
//     IAMCredentials' "unable to parse response" / "unable to parse expiry".
//   - missingFieldError (helper output lacks a required field):
//     "credentials: %q missing %q field"; matched by missingFieldErrorRe
//   - malformedFailureError (helper's failure response is malformed):
//     "credentials: response must include `error` and `message` fields when
//     unsuccessful"
//
// userDefinedError (the helper reported a failure) and tokenExpiredError (the
// helper returned an expired token) stay retryable: running the helper again
// can succeed.
var permanentCredentialErrors = []string{
	"executables need to be explicitly allowed",
	"contains unsupported version",
	"contains unsupported token type",
	`credentials: unable to parse "`,
	"response must include `error` and `message` fields",
}

// missingFieldErrorRe matches go/auth's missingFieldError,
// "credentials: %q missing %q field", and nothing looser, so that e.g. a
// retryable credential helper failure message containing "missing" isn't
// treated as permanent.
var missingFieldErrorRe = regexp.MustCompile(`credentials: "[^"]*" missing "[^"]*" field`)

// credentialHTTPStatus returns the HTTP status code of a credential backend
// error, if any.
func credentialHTTPStatus(err error) (int, bool) {
	var authErr *auth.Error
	if errors.As(err, &authErr) && authErr.Response != nil {
		return authErr.Response.StatusCode, true
	}
	var retrieveErr *oauth2.RetrieveError
	if errors.As(err, &retrieveErr) && retrieveErr.Response != nil {
		return retrieveErr.Response.StatusCode, true
	}
	var metaErr *metadata.Error
	if errors.As(err, &metaErr) {
		return metaErr.Code, true
	}
	if m := goAuthStatusCodeRe.FindStringSubmatch(err.Error()); m != nil {
		code, _ := strconv.Atoi(m[1])
		return code, true
	}
	return 0, false
}

// isCredentialHelperLaunchError reports whether the executable credential
// helper couldn't be started because the binary is missing or not executable.
// go/auth wraps the os/exec error with %w (executable_provider.go
// executableError). For a command without a path separator, os/exec returns
// exec.ErrNotFound; for a path (the usual case), os.StartProcess returns
// *fs.PathError{Op: "fork/exec"} wrapping ENOENT or EACCES. The Op check keeps
// other not-exist errors retryable, e.g. a file-sourced subject token that
// doesn't exist yet (go/auth file_provider.go also wraps os.Open errors).
func isCredentialHelperLaunchError(err error) bool {
	if errors.Is(err, exec.ErrNotFound) {
		return true
	}
	var pathErr *fs.PathError
	return errors.As(err, &pathErr) && pathErr.Op == "fork/exec" &&
		(errors.Is(pathErr, fs.ErrNotExist) || errors.Is(pathErr, fs.ErrPermission))
}

// isRetryableCredentialError reports whether a credential-fetch error should
// be retried: HTTP 408/429/5xx, and HTTP 400 if retryBadRequest is set, are
// retried; other HTTP errors and configuration errors are not; everything else
// (credential helper failures, network errors, timeouts) is retried.
func isRetryableCredentialError(err error, retryBadRequest bool) bool {
	if code, ok := credentialHTTPStatus(err); ok {
		if code == http.StatusBadRequest {
			return retryBadRequest
		}
		return code == http.StatusRequestTimeout || code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
	}
	if isCredentialHelperLaunchError(err) {
		return false
	}
	msg := err.Error()
	for _, s := range permanentCredentialErrors {
		if strings.Contains(msg, s) {
			return false
		}
	}
	return !missingFieldErrorRe.MatchString(msg)
}

// retryingTokenProvider wraps an auth.TokenProvider (go/auth's cached token
// provider) with retries of credential-fetch failures. Concurrent callers share
// one retry loop (singleflight), so a failing fetch isn't repeated by every
// waiting caller. One retryingTokenProvider is shared by all GCS clients of a
// mount; see ClientAuth.
//
// Fast path: go/auth's cached token provider only blocks to fetch a token
// when its token has expired. While the last token we saw from it has more
// than fastPathMinRemaining left, go/auth's token (the same or newer) hasn't
// expired either, so Token calls go/auth directly, like a plain go/auth
// provider: no singleflight, retry loop, contexts or logging. go/auth returns
// its cached token and, near expiry, refreshes it in the background. Only when
// there is no token yet or it is about to expire (go/auth may block to fetch)
// does Token use the shared retry loop.
type retryingTokenProvider struct {
	base   auth.TokenProvider
	policy atomic.Pointer[credentialRetryPolicy]
	group  singleflight.Group
	// lastToken is the last token successfully returned by base. It is only
	// used to decide between the fast path and the retry loop.
	lastToken atomic.Pointer[auth.Token]
	// noFastPath disables the fast path, for a base that doesn't cache tokens
	// (every call would be a network fetch, outside the retry loop).
	noFastPath bool
	// policyChanged is closed (and replaced) by setPolicy, so that a retry loop
	// running under the previous policy (e.g. the unbounded mount policy) stops
	// and continues under the new one.
	policyChanged atomic.Pointer[chan struct{}]
}

// fastPathMinRemaining is how much lifetime the last seen token must have
// left for Token to call go/auth directly. The margin keeps the token from
// expiring between this check and go/auth's own.
const fastPathMinRemaining = 30 * time.Second

// notExpiringSoon reports whether tok has more than fastPathMinRemaining
// left. Tokens without an expiry never expire (as in go/auth).
func notExpiringSoon(tok *auth.Token) bool {
	if tok == nil || tok.Value == "" {
		return false
	}
	return tok.Expiry.IsZero() || time.Until(tok.Expiry) > fastPathMinRemaining
}

func newRetryingTokenProvider(base auth.TokenProvider, policy credentialRetryPolicy) *retryingTokenProvider {
	p := &retryingTokenProvider{base: base}
	p.setPolicy(policy)
	return p
}

// setPolicy replaces the retry policy. A retry loop already running under the
// previous policy is stopped and continues under the new one.
func (p *retryingTokenProvider) setPolicy(policy credentialRetryPolicy) {
	p.policy.Store(&policy)
	changed := make(chan struct{})
	if old := p.policyChanged.Swap(&changed); old != nil {
		close(*old)
	}
}

func (p *retryingTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	if last := p.lastToken.Load(); !p.noFastPath && notExpiringSoon(last) {
		if tok, err := p.base.Token(ctx); err == nil {
			// go/auth returns the same pointer while it caches a token, so this
			// stores only when it hands out a new one (about once per refresh).
			if tok != last {
				p.lastToken.Store(tok)
			}
			return tok, nil
		}
		// Not expected while the token is valid; fall back to the retry loop.
	}
	// Don't start (or join) a retry loop for a caller that has already given up.
	if err := ctx.Err(); err != nil {
		return nil, &CredentialFetchInterruptedError{Err: err}
	}
	ch := p.group.DoChan("token", func() (any, error) {
		// The loop is shared by all waiting callers, so it must not be
		// cancelled by any single caller.
		return p.fetchWithRetry(context.WithoutCancel(ctx))
	})
	select {
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		return res.Val.(*auth.Token), nil
	case <-ctx.Done():
		return nil, &CredentialFetchInterruptedError{Err: ctx.Err()}
	}
}

func (p *retryingTokenProvider) fetchWithRetry(ctx context.Context) (*auth.Token, error) {
	for {
		// Load the change signal before the policy: a concurrent setPolicy then
		// at worst causes one extra restart, never a missed one.
		changed := *p.policyChanged.Load()
		policy := p.policy.Load()
		tok, err := p.retryLoop(ctx, policy, changed)
		if err == nil {
			p.lastToken.Store(tok)
			return tok, nil
		}
		select {
		case <-changed:
			// The policy changed while the loop ran (e.g. mount completed while an
			// unbounded mount loop was retrying): continue under the new policy.
			continue
		default:
		}
		return nil, &CredentialFetchError{Err: err}
	}
}

// retryLoop runs one retry loop under policy. It is stopped early when changed
// is closed (the policy was replaced).
func (p *retryingTokenProvider) retryLoop(ctx context.Context, policy *credentialRetryPolicy, changed <-chan struct{}) (*auth.Token, error) {
	if policy.budget > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, policy.budget)
		defer cancel()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-changed:
			cancel()
		case <-ctx.Done():
		}
	}()
	shouldRetry := func(err error) bool { return isRetryableCredentialError(err, policy.retryBadRequest) }
	return ExecuteWithCustomShouldRetry(ctx, policy.retryConfig, "TokenProvider.Token", "credentials", uuid.NewString(), p.base.Token, shouldRetry)
}
