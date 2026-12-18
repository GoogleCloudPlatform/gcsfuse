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
	"cloud.google.com/go/auth/oauth2adapt"
	"github.com/google/uuid"
	auth2 "github.com/googlecloudplatform/gcsfuse/v4/internal/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
)

// GetClientAuthOptionsAndTokenSource returns client options and a token source using either a token URL or fallback to key file/ADC.
func GetClientAuthOptionsAndTokenSource(ctx context.Context, config *StorageClientConfig) ([]option.ClientOption, oauth2.TokenSource, error) {
	retryConfig := NewRetryConfig(config)
	// If Token URL is provided, attempt to fetch token source directly.
	if config.TokenUrl != "" {
		tokenSrc, err := auth2.NewTokenSourceFromURL(ctx, config.TokenUrl, config.ReuseTokenFromUrl)
		if err != nil {
			return nil, nil, fmt.Errorf("while fetching token source: %w", err)
		}

		if config.EnableMountRetries {
			tokenSrc = &retryingTokenSource{
				base:        tokenSrc,
				retryConfig: retryConfig,
			}
		}

		clientOpts := []option.ClientOption{option.WithTokenSource(tokenSrc)}
		return clientOpts, tokenSrc, nil
	}

	// Fallback: Use key file credentials.
	cred, err := auth2.GetCredentials(config.KeyFile)
	if err != nil {
		return nil, nil, fmt.Errorf("while fetching credentials: %w", err)
	}

	tokenProvider := cred.TokenProvider
	if config.EnableMountRetries {
		tokenProvider = &retryingTokenProvider{
			base:        cred.TokenProvider,
			retryConfig: retryConfig,
		}
	}

	tokenSrc := oauth2adapt.TokenSourceFromTokenProvider(tokenProvider)

	var domain string

	// Under Application Default Credentials (ADC) without custom universe configurations,
	// the target is commercial GCP (googleapis.com). We bypass the metadata server check
	// to prevent startup stalls (e.g., on GKE Autopilot startup).
	if config.KeyFile == "" && config.CustomEndpoint == "" && os.Getenv("GOOGLE_CLOUD_UNIVERSE_DOMAIN") == "" {
		logger.Infof("Bypassing UniverseDomain metadata server lookup on standard commercial GCP setup")
		domain = auth2.UniverseDomainDefault
	} else {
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

	clientOpts := []option.ClientOption{
		option.WithUniverseDomain(domain),
		option.WithAuthCredentials(newClientCredentials(tokenProvider, domain)),
	}

	return clientOpts, tokenSrc, nil
}

// newClientCredentials returns the credentials that are handed to the GCS
// clients. They use the given token provider and universe domain, which can
// differ from the ones in the detected credentials (the token provider may
// retry, and the universe domain is resolved once up front).
//
// They carry no quota project on purpose. The auth library adds the quota
// project of a client's credentials to every request of that client as the
// user project, and a request cannot remove it. That breaks RenameFolder, a
// long-running operation that GCS rejects when it names a user project other
// than the bucket's own (b/442805436). GCSFuse sends the quota project itself
// instead, on the requests that accept a user project. See QuotaProject.
func newClientCredentials(tokenProvider auth.TokenProvider, universeDomain string) *auth.Credentials {
	return auth.NewCredentials(&auth.CredentialsOptions{
		TokenProvider:          tokenProvider,
		UniverseDomainProvider: auth.CredentialsPropertyFunc(func(_ context.Context) (string, error) { return universeDomain, nil }),
	})
}

// QuotaProjectEnvVar is the environment variable that sets the quota project of
// the credentials. It takes precedence over the credentials file.
const QuotaProjectEnvVar = "GOOGLE_CLOUD_QUOTA_PROJECT"

// QuotaProject returns the quota project of the credentials that config
// selects, or "" if they have none. It is the value of
// GOOGLE_CLOUD_QUOTA_PROJECT, or else quota_project_id in the credentials file.
//
// There is none with anonymous access, as requests then carry no credentials.
// Only the variable counts when the token comes from a URL or when the google
// auth library is disabled, as no credentials file is read with that library
// then.
func QuotaProject(ctx context.Context, config *StorageClientConfig) string {
	if config.AnonymousAccess {
		return ""
	}
	if quotaProject := os.Getenv(QuotaProjectEnvVar); quotaProject != "" {
		return quotaProject
	}
	if config.TokenUrl != "" || !config.EnableGoogleLibAuth {
		return ""
	}

	// Creating a client detects the credentials again and reports any error, so
	// only note it here. Without credentials there is no quota project to send.
	cred, err := auth2.GetCredentials(config.KeyFile)
	if err != nil {
		logger.Warnf("Could not read the quota project of the credentials: %v", err)
		return ""
	}
	quotaProject, err := cred.QuotaProjectID(ctx)
	if err != nil {
		logger.Warnf("Could not read the quota project of the credentials: %v", err)
		return ""
	}
	return quotaProject
}
