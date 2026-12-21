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
	"strings"
	"time"

	"cloud.google.com/go/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"golang.org/x/oauth2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Credential-fetch retry policy.
//
// Credential-fetch failures (credential helper / STS / IAMCredentials / token URL
// errors) are retried a small, bounded number of times at the token layer,
// independent of --max-retry-attempts. Once exhausted, the failure is tagged as
// a CredentialFetchError and the API-level retry loops do NOT retry it again, so
// a permanently broken credential setup fails fast instead of hanging, while GCS
// errors keep their existing (unlimited by default) retry policy.
//
// The total backoff budget (~1+2+4+8 = 15s before jitter, ~8s on average with
// jitter) is intentionally kept well below DefaultRetryDeadline (30s), which is
// the per-attempt deadline used by the GCSFuse control-client retry loop.
const (
	DefaultCredentialFetchMaxAttempts     = 5
	DefaultCredentialFetchInitialBackoff  = 1 * time.Second
	DefaultCredentialFetchMaxBackoff      = 8 * time.Second
	DefaultCredentialFetchBackoffMultiple = 2.0

	// CredentialFetchErrPrefix is the GCSFuse-owned prefix of every
	// CredentialFetchError message. It survives gRPC's conversion of
	// per-RPC credential errors into status messages (which only keeps the
	// error text), and is used to recognize credential-fetch failures there.
	CredentialFetchErrPrefix = "gcsfuse: credential fetch failed"
)

// CredentialFetchError tags an error returned while fetching an access token
// (as opposed to an error returned by GCS). The original error is preserved and
// reachable via errors.As / errors.Is.
type CredentialFetchError struct {
	Attempts int
	Err      error
}

func (e *CredentialFetchError) Error() string {
	return fmt.Sprintf("%s after %d attempt(s): %v", CredentialFetchErrPrefix, e.Attempts, e.Err)
}

func (e *CredentialFetchError) Unwrap() error {
	return e.Err
}

// IsCredentialFetchError reports whether err is (or wraps) a credential-fetch
// failure produced by the credential retry wrappers in this package.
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
	if st, ok := status.FromError(err); ok && st.Code() == codes.Unauthenticated {
		if strings.Contains(st.Message(), CredentialFetchErrPrefix) {
			return true
		}
	}
	return strings.Contains(err.Error(), CredentialFetchErrPrefix)
}

// isPermanentCredentialError reports whether a credential-fetch error is known
// to be permanent, so that retrying it is pointless. Today only *auth.Error
// carries an HTTP status (e.g. service-account key / metadata flows); STS and
// IAMCredentials errors from cloud.google.com/go/auth are plain strings and
// helper (executable) failures carry no status, so those are always retried
// within the bounded policy.
func isPermanentCredentialError(err error) bool {
	var ae *auth.Error
	if errors.As(err, &ae) && ae.Response != nil {
		code := ae.Response.StatusCode
		return code >= http.StatusBadRequest && code < http.StatusInternalServerError && !ae.Temporary()
	}
	return false
}

// credentialRetryPolicy configures the bounded credential-fetch retries.
type credentialRetryPolicy struct {
	maxAttempts int
	backoff     exponentialBackoffConfig
}

func defaultCredentialRetryPolicy() credentialRetryPolicy {
	return credentialRetryPolicy{
		maxAttempts: DefaultCredentialFetchMaxAttempts,
		backoff: exponentialBackoffConfig{
			initial:    DefaultCredentialFetchInitialBackoff,
			max:        DefaultCredentialFetchMaxBackoff,
			multiplier: DefaultCredentialFetchBackoffMultiple,
		},
	}
}

// fetchWithCredentialRetry runs fetch up to policy.maxAttempts times with
// jittered exponential backoff. Exhausted (or permanent) failures are returned
// as *CredentialFetchError. If ctx is cancelled while waiting, the context
// error is returned (wrapped) so that callers map it to EINTR, not EACCES.
func fetchWithCredentialRetry[T any](ctx context.Context, policy credentialRetryPolicy, fetch func(context.Context) (T, error)) (T, error) {
	var zero T
	maxAttempts := max(1, policy.maxAttempts)
	backoff := newExponentialBackoff(&policy.backoff)

	var lastErr error
	attempt := 1
	for ; ; attempt++ {
		result, err := fetch(ctx)
		if err == nil {
			if attempt > 1 {
				logger.Infof("Credential fetch succeeded on attempt %d", attempt)
			}
			return result, nil
		}
		lastErr = err

		if attempt >= maxAttempts || isPermanentCredentialError(err) {
			break
		}

		logger.Warnf("Credential fetch attempt %d/%d failed, retrying: %v", attempt, maxAttempts, err)
		if waitErr := backoff.waitWithJitter(ctx); waitErr != nil {
			return zero, fmt.Errorf("credential fetch interrupted: %w (last credential error: %v)", waitErr, lastErr)
		}
	}

	logger.Errorf("Credential fetch failed after %d attempt(s): %v", attempt, lastErr)
	return zero, &CredentialFetchError{Attempts: attempt, Err: lastErr}
}

// credRetryingTokenProvider wraps an auth.TokenProvider with bounded
// credential-fetch retries and tags exhausted failures as CredentialFetchError.
type credRetryingTokenProvider struct {
	base   auth.TokenProvider
	policy credentialRetryPolicy
}

func newCredRetryingTokenProvider(base auth.TokenProvider) *credRetryingTokenProvider {
	return &credRetryingTokenProvider{base: base, policy: defaultCredentialRetryPolicy()}
}

func (p *credRetryingTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	return fetchWithCredentialRetry(ctx, p.policy, p.base.Token)
}

// credRetryingTokenSource is the oauth2.TokenSource equivalent of
// credRetryingTokenProvider (used for the --token-url flow).
type credRetryingTokenSource struct {
	base   oauth2.TokenSource
	policy credentialRetryPolicy
}

func newCredRetryingTokenSource(base oauth2.TokenSource) *credRetryingTokenSource {
	return &credRetryingTokenSource{base: base, policy: defaultCredentialRetryPolicy()}
}

func (s *credRetryingTokenSource) Token() (*oauth2.Token, error) {
	// oauth2.TokenSource has no context; the policy itself is bounded.
	return fetchWithCredentialRetry(context.Background(), s.policy, func(context.Context) (*oauth2.Token, error) {
		return s.base.Token()
	})
}
