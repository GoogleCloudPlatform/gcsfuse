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
	// retryBadRequest also retries HTTP 400 from credential backends (STS,
	// IAMCredentials, token endpoints). It is set only for the mount phase:
	//   - While a GKE pod is starting, workload identity (identity pool /
	//     provider, token exchange) can transiently reject a valid request with
	//     HTTP 400 until it is ready. Failing the mount on it would require a
	//     manual pod restart. Before credential errors were classified, such 400s
	//     were retried at mount anyway: on the gRPC control client they surfaced
	//     as codes.Unauthenticated, which GetStorageLayout retries.
	//   - After mount, a 400 from a credential backend indicates a real
	//     misconfiguration, so it fails fast (EIO) instead of blocking FUSE ops.
	retryBadRequest bool
}

// servingCredentialRetryPolicy is used while serving file system operations.
// The 30s budget bounds one shared retry loop, not a FUSE op: a GCS request
// waits for the token at most until its own request deadline or the end of
// the loop, and go storage may retry the request (and wait again) after that.
// Each attempt is limited to 10s,
// well below the 30s budget, so a single stalled attempt (hung connection or
// credential helper) still leaves time to retry.
var servingCredentialRetryPolicy = credentialRetryPolicy{
	retryConfig: &RetryConfig{
		RetryDeadline: 10 * time.Second,
		MaxAttempts:   8,
		BackoffConfig: exponentialBackoffConfig{initial: 500 * time.Millisecond, max: 8 * time.Second, multiplier: 2},
	},
	budget: 30 * time.Second,
}

// mountCredentialRetryPolicy is used until the mount sequence completes
// (StorageHandle.MarkMountComplete), regardless of --enable-mount-retries.
// Like GetStorageLayout's retries of gRPC Unauthenticated (which is how token
// failures surfaced at mount before), it follows the user's GCS retry
// settings (--max-retry-attempts, 0 = unlimited) with no time budget, and it
// also retries HTTP 400. Permanent errors (other 4xx, missing credential
// helper, configuration errors) still fail fast.
func mountCredentialRetryPolicy(config *StorageClientConfig) credentialRetryPolicy {
	return credentialRetryPolicy{
		retryConfig:     NewRetryConfig(config),
		retryBadRequest: true,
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
// (v0.24.4) for STS (credentials/internal/stsexchange/sts_exchange.go),
// IAMCredentials (credentials/internal/impersonate/impersonate.go) and URL-
// sourced subject tokens (credentials/internal/externalaccount/url_provider.go):
// fmt.Errorf("credentials: status code %d: %s", ...).
var goAuthStatusCodeRe = regexp.MustCompile(`credentials: status code (\d{3})`)

// permanentCredentialErrors are go/auth errors for broken credential
// configurations, which retrying can't fix. Source (go/auth v0.24.4,
// credentials/internal/externalaccount/executable_provider.go):
//   - executableSubjectProvider.subjectToken: "credentials: executables need
//     to be explicitly allowed (set GOOGLE_EXTERNAL_ACCOUNT_ALLOW_EXECUTABLES
//     to '1') to run"
//   - unsupportedVersionError: "credentials: %v contains unsupported version: %v"
//   - tokenTypeError: "credentials: %v contains unsupported token type"
var permanentCredentialErrors = []string{
	"executables need to be explicitly allowed",
	"contains unsupported version",
	"contains unsupported token type",
}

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
// be retried: HTTP 408/429/5xx, metadata server 400 and, if retryBadRequest is
// set, any HTTP 400 are retried; other HTTP errors and configuration errors
// are not; everything else (credential helper failures, network errors,
// timeouts) is retried.
func isRetryableCredentialError(err error, retryBadRequest bool) bool {
	// The GKE metadata server can return 400 transiently during start-up. This
	// exception is limited to *metadata.Error: e.g. --token-url errors are
	// *auth.Error wrapping *oauth2.RetrieveError, and a 400 there is permanent
	// (outside the mount phase).
	var metaErr *metadata.Error
	if errors.As(err, &metaErr) && metaErr.Code == http.StatusBadRequest {
		return true
	}
	if code, ok := credentialHTTPStatus(err); ok {
		if code == http.StatusBadRequest && retryBadRequest {
			return true
		}
		return code == http.StatusRequestTimeout || code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
	}
	if isCredentialHelperLaunchError(err) {
		return false
	}
	for _, s := range permanentCredentialErrors {
		if strings.Contains(err.Error(), s) {
			return false
		}
	}
	return true
}

// retryingTokenProvider wraps an auth.TokenProvider (go/auth's cached token
// provider) with retries of credential-fetch failures. Concurrent callers share
// one retry loop (singleflight), so a failing fetch isn't repeated by every
// waiting caller. One retryingTokenProvider is shared by all GCS clients of a
// mount; see ClientAuth.
//
// Direct path: go/auth's cached token provider only blocks to fetch a token
// when its token has expired. While the last token we saw from it has more
// than directPathMinRemaining left, go/auth's token (the same or newer) hasn't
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
	// used to decide between the direct path and the retry loop.
	lastToken atomic.Pointer[auth.Token]
}

// directPathMinRemaining is how much lifetime the last seen token must have
// left for Token to call go/auth directly. The margin keeps the token from
// expiring between this check and go/auth's own.
const directPathMinRemaining = 30 * time.Second

// notExpiringSoon reports whether tok has more than directPathMinRemaining
// left. Tokens without an expiry never expire (as in go/auth).
func notExpiringSoon(tok *auth.Token) bool {
	if tok == nil || tok.Value == "" {
		return false
	}
	return tok.Expiry.IsZero() || time.Until(tok.Expiry) > directPathMinRemaining
}

func newRetryingTokenProvider(base auth.TokenProvider, policy credentialRetryPolicy) *retryingTokenProvider {
	p := &retryingTokenProvider{base: base}
	p.setPolicy(policy)
	return p
}

// setPolicy replaces the retry policy used by subsequent retry loops.
func (p *retryingTokenProvider) setPolicy(policy credentialRetryPolicy) {
	p.policy.Store(&policy)
}

func (p *retryingTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	if last := p.lastToken.Load(); notExpiringSoon(last) {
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
	policy := p.policy.Load()
	if policy.budget > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, policy.budget)
		defer cancel()
	}
	shouldRetry := func(err error) bool { return isRetryableCredentialError(err, policy.retryBadRequest) }
	tok, err := ExecuteWithCustomShouldRetry(ctx, policy.retryConfig, "TokenProvider.Token", "credentials", uuid.NewString(), p.base.Token, shouldRetry)
	if err != nil {
		return nil, &CredentialFetchError{Err: err}
	}
	p.lastToken.Store(tok)
	return tok, nil
}
