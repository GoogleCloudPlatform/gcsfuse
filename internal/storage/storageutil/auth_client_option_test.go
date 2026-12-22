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
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

////////////////////////////////////////////////////////////////////////
// Tests
////////////////////////////////////////////////////////////////////////

func newTokenServer(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			hits.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer","expires_in":3600}`)
	}))
	t.Cleanup(server.Close)
	return server
}

func Test_NewClientAuth_TokenUrlSuccess(t *testing.T) {
	server := newTokenServer(t, nil)
	config := &StorageClientConfig{
		TokenUrl:          server.URL,
		ReuseTokenFromUrl: false,
		KeyFile:           "testdata/key.json",
	}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	require.NoError(t, err)
	assert.NotNil(t, clientAuth.TokenSource)
	assert.NotNil(t, clientAuth.tokenProvider)
	assert.Len(t, clientAuth.ClientOptions(), 1) // Only tokenSource option attached
}

func Test_NewClientAuth_TokenUrlError(t *testing.T) {
	config := &StorageClientConfig{TokenUrl: ":"}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	assert.Error(t, err)
	assert.Nil(t, clientAuth)
}

func Test_NewClientAuth_TokenUrlTokenSourceGoesThroughRetryingTokenProvider(t *testing.T) {
	var hits atomic.Int32
	server := newTokenServer(t, &hits)
	config := &StorageClientConfig{TokenUrl: server.URL, ReuseTokenFromUrl: true}
	clientAuth, err := NewClientAuth(context.TODO(), config)
	require.NoError(t, err)

	first, err := clientAuth.tokenProvider.Token(context.TODO())
	require.NoError(t, err)
	tok, err := clientAuth.TokenSource.Token()

	require.NoError(t, err)
	assert.Equal(t, "dummy-token", first.Value)
	assert.Equal(t, "dummy-token", tok.AccessToken)
	// The token source is backed by the shared token provider: no second mint.
	assert.EqualValues(t, 1, hits.Load())
}

func Test_NewClientAuth_InitialPolicy(t *testing.T) {
	server := newTokenServer(t, nil)
	testCases := []struct {
		name               string
		enableMountRetries bool
		want               CredentialRetryPolicy
	}{
		{
			name:               "mount retries enabled: follows user retry config",
			enableMountRetries: true,
			want: CredentialRetryPolicy{
				Budget:            0,
				MaxAttempts:       0, // unlimited, as with --max-retry-attempts=0
				PerAttemptTimeout: DefaultRetryDeadline,
				InitialBackoff:    DefaultInitialBackoff,
				MaxBackoff:        30 * time.Second,
				Multiplier:        2,
			},
		},
		{name: "mount retries disabled", enableMountRetries: false, want: ServingCredentialRetryPolicy},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			config := &StorageClientConfig{
				TokenUrl:           server.URL,
				EnableMountRetries: tc.enableMountRetries,
				MaxRetryAttempts:   0,
				MaxRetrySleep:      30 * time.Second,
				RetryMultiplier:    2,
			}

			clientAuth, err := NewClientAuth(context.TODO(), config)

			require.NoError(t, err)
			assert.Equal(t, tc.want, *clientAuth.tokenProvider.policy.Load())
			clientAuth.MarkMountComplete()
			assert.Equal(t, ServingCredentialRetryPolicy, *clientAuth.tokenProvider.policy.Load())
		})
	}
}

func Test_NewClientAuth_FallbackToKeyFileSuccess(t *testing.T) {
	config := &StorageClientConfig{
		TokenUrl: "", // triggers fallback
		KeyFile:  "testdata/key.json",
	}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	require.NoError(t, err)
	assert.NotNil(t, clientAuth.TokenSource)
	assert.NotNil(t, clientAuth.tokenProvider)
	assert.Len(t, clientAuth.ClientOptions(), 2) // UniverseDomain + AuthCredentials
}

func Test_NewClientAuth_FallbackToKeyFileWithMountRetries(t *testing.T) {
	config := &StorageClientConfig{
		KeyFile:            "testdata/key.json",
		EnableMountRetries: true,
	}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	require.NoError(t, err)
	assert.NotNil(t, clientAuth.TokenSource)
	assert.Len(t, clientAuth.ClientOptions(), 2) // UniverseDomain + AuthCredentials
	assert.Equal(t, MountCredentialRetryPolicy(config), *clientAuth.tokenProvider.policy.Load())
}

func TestMountCredentialRetryPolicy(t *testing.T) {
	testCases := []struct {
		name   string
		config StorageClientConfig
		want   CredentialRetryPolicy
	}{
		{
			name:   "user-limited attempts and custom backoff",
			config: StorageClientConfig{MaxRetryAttempts: 10, MaxRetrySleep: 5 * time.Second, RetryMultiplier: 1.5},
			want: CredentialRetryPolicy{
				MaxAttempts: 10, PerAttemptTimeout: DefaultRetryDeadline,
				InitialBackoff: DefaultInitialBackoff, MaxBackoff: 5 * time.Second, Multiplier: 1.5,
			},
		},
		{
			name:   "max-retry-sleep below initial backoff",
			config: StorageClientConfig{MaxRetrySleep: 100 * time.Millisecond, RetryMultiplier: 2},
			want: CredentialRetryPolicy{
				PerAttemptTimeout: DefaultRetryDeadline,
				InitialBackoff:    100 * time.Millisecond, MaxBackoff: 100 * time.Millisecond, Multiplier: 2,
			},
		},
		{
			name:   "invalid backoff settings fall back to serving defaults",
			config: StorageClientConfig{MaxRetryAttempts: -1, MaxRetrySleep: 0, RetryMultiplier: 0},
			want: CredentialRetryPolicy{
				PerAttemptTimeout: DefaultRetryDeadline,
				InitialBackoff:    DefaultInitialBackoff,
				MaxBackoff:        ServingCredentialRetryPolicy.MaxBackoff,
				Multiplier:        ServingCredentialRetryPolicy.Multiplier,
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, MountCredentialRetryPolicy(&tc.config))
		})
	}
}

func Test_NewClientAuth_FallbackToKeyFileError(t *testing.T) {
	config := &StorageClientConfig{TokenUrl: "", KeyFile: "fake-key"}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	assert.Error(t, err)
	assert.Nil(t, clientAuth)
}

// Each client must get its own *auth.Credentials (httptransport mutates
// creds.TokenProvider in place), all backed by the same shared token provider.
func Test_ClientAuth_NewCredentialsPerClient(t *testing.T) {
	clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{KeyFile: "testdata/key.json"})
	require.NoError(t, err)

	creds1 := clientAuth.newCredentials()
	creds2 := clientAuth.newCredentials()

	require.NotSame(t, creds1, creds2)
	assert.Same(t, clientAuth.tokenProvider, creds1.TokenProvider)
	assert.Same(t, clientAuth.tokenProvider, creds2.TokenProvider)
	// Simulate httptransport wrapping one client's credentials concurrently with
	// another client reading its own; must not race (run with -race) and must
	// not affect the other client.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		creds1.TokenProvider = auth.NewCachedTokenProvider(creds1.TokenProvider, nil)
	}()
	go func() {
		defer wg.Done()
		_ = creds2.TokenProvider
	}()
	wg.Wait()
	assert.Same(t, clientAuth.tokenProvider, creds2.TokenProvider)
	ud, err := creds2.UniverseDomain(context.TODO())
	require.NoError(t, err)
	assert.Equal(t, clientAuth.universeDomain, ud)
}

func Test_ClientAuth_NilSafe(t *testing.T) {
	var clientAuth *ClientAuth

	clientAuth.MarkMountComplete() // must not panic
}
