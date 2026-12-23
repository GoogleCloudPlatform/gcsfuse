// Copyright 2025 Google LLC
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
	"fmt"
	"os"

	"cloud.google.com/go/auth"
	"github.com/google/uuid"
	auth2 "github.com/googlecloudplatform/gcsfuse/v4/internal/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"google.golang.org/api/option"
)

// ClientAuth holds the authentication shared by all GCS clients (storage
// control, gRPC and HTTP) of a mount.
//
// All clients built from the same ClientAuth share one retryingTokenProvider
// and therefore one token cache. This means:
//   - the token fetched at mount (e.g. by the control client's
//     GetStorageLayout call) is reused by the data clients, so the first
//     workload fan-out doesn't have to mint a token synchronously on every pod
//     at once;
//   - mount does only one credential mint instead of one per client;
//   - credential-fetch retries are coalesced across all clients.
type ClientAuth struct {
	tokenProvider *retryingTokenProvider
	// universeDomain is the universe domain the credentials are valid for.
	universeDomain string
}

// TokenProvider returns the shared token provider. It is used to build the
// authenticated HTTP transport, which fetches the token with each request's
// context.
func (a *ClientAuth) TokenProvider() auth.TokenProvider {
	if a == nil || a.tokenProvider == nil {
		return nil // untyped nil, so callers' nil checks work
	}
	return a.tokenProvider
}

// ClientOptions returns the auth-related client options to pass to one Go
// storage or storage control client.
//
// Call it once per client: every call returns a new *auth.Credentials (all
// backed by the same shared token provider). The credentials must not be
// shared between clients because cloud.google.com/go/auth/httptransport (used
// e.g. by the HTTP mTLS client) mutates creds.TokenProvider in place, which
// would race with other clients reading it.
//
// option.WithAuthCredentials (rather than option.WithTokenSource) is used for
// all auth flows, including --token-url: it selects go/auth's transports, which
// fetch the token with the RPC's / request's context, so an interrupted FUSE op
// stops waiting for a token. oauth2.TokenSource has no context parameter.
//
// Note: go/auth's httptransport (used by the HTTP mTLS client) always wraps
// creds.TokenProvider in a cached token provider. So with http-mtls,
// --token-url tokens with an expiry are reused until shortly before they
// expire even with --reuse-token-from-url=false. A token is only reused while
// valid, so this is accepted. gRPC and HTTP1/HTTP2 clients don't add a cache.
func (a *ClientAuth) ClientOptions() []option.ClientOption {
	return []option.ClientOption{option.WithUniverseDomain(a.universeDomain), option.WithAuthCredentials(a.newCredentials())}
}

// newCredentials returns a new *auth.Credentials backed by the shared token
// provider.
func (a *ClientAuth) newCredentials() *auth.Credentials {
	domain := a.universeDomain
	// Temporary Workaround: We've created a small auth object here that omits the 'quota project ID'
	// to bypass a known issue (b/442805436) in the current authentication library.
	// TODO: Remove this workaround once issue b/442805436 is resolved in the library.
	return auth.NewCredentials(&auth.CredentialsOptions{
		TokenProvider:          a.tokenProvider,
		UniverseDomainProvider: auth.CredentialsPropertyFunc(func(_ context.Context) (string, error) { return domain, nil }),
	})
}

// MarkMountComplete switches the credential retry policy from the mount policy
// to the serving policy.
func (a *ClientAuth) MarkMountComplete() {
	if a == nil || a.tokenProvider == nil {
		return
	}
	a.tokenProvider.setPolicy(servingCredentialRetryPolicy)
}

// NewClientAuth returns the shared client auth, using either a token URL or
// falling back to key file / ADC. In both cases the token provider is wrapped in
// a retryingTokenProvider (bounded, coalesced credential-fetch retries,
// independent of --max-retry-attempts).
func NewClientAuth(ctx context.Context, config *StorageClientConfig) (*ClientAuth, error) {
	// Mount policy until StorageHandle.MarkMountComplete, then the serving policy.
	policy := mountCredentialRetryPolicy(config)

	// If Token URL is provided, attempt to fetch token source directly.
	if config.TokenUrl != "" {
		// Context-aware provider: per-attempt deadlines and caller cancellation
		// apply to the token URL request (an oauth2.TokenSource has no context).
		baseTokenProvider, err := auth2.NewTokenProviderFromURL(config.TokenUrl, config.ReuseTokenFromUrl)
		if err != nil {
			return nil, fmt.Errorf("while fetching token source: %w", err)
		}

		tokenProvider := newRetryingTokenProvider(baseTokenProvider, policy)
		// The fast path assumes a caching base (go/auth's cached token provider
		// returns its cached token without a network call). Without
		// --reuse-token-from-url every call fetches from the token URL, so all
		// calls go through the shared retry loop instead: concurrent fetches are
		// coalesced and callers can stop waiting on cancellation.
		tokenProvider.noFastPath = !config.ReuseTokenFromUrl
		// Honor GOOGLE_CLOUD_UNIVERSE_DOMAIN like google-api-go did when
		// --token-url used option.WithTokenSource without a universe domain.
		domain := os.Getenv("GOOGLE_CLOUD_UNIVERSE_DOMAIN")
		if domain == "" {
			domain = auth2.UniverseDomainDefault
		}
		return &ClientAuth{
			tokenProvider:  tokenProvider,
			universeDomain: domain,
		}, nil
	}

	// Fallback: Use key file credentials.
	cred, err := auth2.GetCredentials(config.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("while fetching credentials: %w", err)
	}

	tokenProvider := newRetryingTokenProvider(cred.TokenProvider, policy)

	var domain string

	// Under Application Default Credentials (ADC) without custom universe configurations,
	// the target is commercial GCP (googleapis.com). We bypass the metadata server check
	// to prevent startup stalls (e.g., on GKE Autopilot startup).
	if config.KeyFile == "" && config.CustomEndpoint == "" && os.Getenv("GOOGLE_CLOUD_UNIVERSE_DOMAIN") == "" {
		logger.Infof("Bypassing UniverseDomain metadata server lookup on standard commercial GCP setup")
		domain = auth2.UniverseDomainDefault
	} else {
		retryConfig := NewRetryConfig(config)
		apiCall := func(attemptCtx context.Context) (string, error) {
			d, err := cred.UniverseDomain(attemptCtx)
			return d, err
		}

		if config.EnableMountRetries {
			domain, err = ExecuteWithCustomShouldRetryAtLogLevel(ctx, retryConfig, "cred.UniverseDomain", "credentials", uuid.NewString(), apiCall, ShouldRetryOnMount, logger.LevelInfo)
		} else {
			domain, err = ExecuteWithRetryAtLogLevel(ctx, retryConfig, "cred.UniverseDomain", "credentials", uuid.NewString(), apiCall, logger.LevelInfo)
		}
		if err != nil {
			logger.Errorf("failed to get UniverseDomain: %v, setting default universe domain", err)
			// Setting default universe domain to googleapis.com in case we are unable to fetch the domain.
			domain = auth2.UniverseDomainDefault
		} else {
			logger.Infof("Success in fetching cred.UniverseDomain: %s", domain)
		}
	}

	return &ClientAuth{
		tokenProvider:  tokenProvider,
		universeDomain: domain,
	}, nil
}
