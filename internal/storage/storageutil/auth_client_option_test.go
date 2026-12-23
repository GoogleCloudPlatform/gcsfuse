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
	t.Setenv("GOOGLE_CLOUD_UNIVERSE_DOMAIN", "")
	server := newTokenServer(t, nil)
	config := &StorageClientConfig{
		TokenUrl:          server.URL,
		ReuseTokenFromUrl: false,
		KeyFile:           "testdata/key.json",
	}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	require.NoError(t, err)
	assert.Same(t, clientAuth.tokenProvider, clientAuth.TokenProvider())
	assert.Equal(t, "googleapis.com", clientAuth.universeDomain)
	assert.Len(t, clientAuth.ClientOptions(), 2) // UniverseDomain + AuthCredentials
}

func Test_NewClientAuth_TokenUrlHonorsUniverseDomainEnv(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_UNIVERSE_DOMAIN", "example-universe.com")
	server := newTokenServer(t, nil)

	clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{TokenUrl: server.URL})

	require.NoError(t, err)
	assert.Equal(t, "example-universe.com", clientAuth.universeDomain)
	ud, err := clientAuth.newCredentials().UniverseDomain(context.TODO())
	require.NoError(t, err)
	assert.Equal(t, "example-universe.com", ud)
}

func Test_ClientAuth_TokenProviderNilIsUntyped(t *testing.T) {
	var clientAuth *ClientAuth

	assert.Nil(t, clientAuth.TokenProvider())
	assert.True(t, clientAuth.TokenProvider() == nil)
}

func Test_NewClientAuth_TokenUrlError(t *testing.T) {
	config := &StorageClientConfig{TokenUrl: ":"}

	clientAuth, err := NewClientAuth(context.TODO(), config)

	assert.Error(t, err)
	assert.Nil(t, clientAuth)
}

func Test_NewClientAuth_TokenUrlGoesThroughRetryingTokenProvider(t *testing.T) {
	var hits atomic.Int32
	server := newTokenServer(t, &hits)
	config := &StorageClientConfig{TokenUrl: server.URL, ReuseTokenFromUrl: true}
	clientAuth, err := NewClientAuth(context.TODO(), config)
	require.NoError(t, err)

	first, err := clientAuth.TokenProvider().Token(context.TODO())
	require.NoError(t, err)
	// What the gRPC / HTTP mTLS clients use (via option.WithAuthCredentials).
	second, err := clientAuth.newCredentials().Token(context.TODO())

	require.NoError(t, err)
	assert.Equal(t, "dummy-token", first.Value)
	assert.Equal(t, "dummy-token", second.Value)
	// Both go through the shared token provider: no second mint.
	assert.EqualValues(t, 1, hits.Load())
}

func Test_NewClientAuth_TokenUrlFastPathOnlyWithReuse(t *testing.T) {
	server := newTokenServer(t, nil)
	for _, reuse := range []bool{true, false} {
		t.Run(fmt.Sprintf("reuse=%t", reuse), func(t *testing.T) {
			clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{TokenUrl: server.URL, ReuseTokenFromUrl: reuse})
			require.NoError(t, err)

			assert.Equal(t, !reuse, clientAuth.tokenProvider.noFastPath)
		})
	}
	// Key file / ADC: go/auth's credentials cache tokens.
	clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{KeyFile: "testdata/key.json"})
	require.NoError(t, err)
	assert.False(t, clientAuth.tokenProvider.noFastPath)
}

// For --token-url, a hanging token endpoint must not leave the shared retry
// loop stuck: each attempt is bound by the per-attempt deadline and the loop
// by its budget, so the loop gives up and later requests start a new one.
func Test_NewClientAuth_TokenUrlHangingEndpointHitsRetryDeadlines(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release // token endpoint hangs
	}))
	// server.Close waits for in-flight handlers, so release them first.
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{TokenUrl: server.URL})
	require.NoError(t, err)
	// Short per-attempt deadline (1s) and budget, so the test is quick.
	clientAuth.tokenProvider.setPolicy(credentialRetryPolicy{
		retryConfig: NewRetryConfigForTesting(200*time.Millisecond, time.Millisecond, 2*time.Millisecond, 2, 3),
		budget:      2 * time.Second,
	})
	start := time.Now()

	_, err = clientAuth.TokenProvider().Token(context.Background())

	assert.True(t, IsCredentialFetchError(err), "err: %v", err)
	assert.Less(t, time.Since(start), 5*time.Second, "the retry loop must not hang on the token URL")
}

// For --token-url, the caller's context must reach the shared token provider
// (it previously went through an oauth2.TokenSource, which has no context), so
// an interrupted op stops waiting for a slow token fetch.
func Test_NewClientAuth_TokenUrlHonorsCallerContext(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release // token endpoint hangs
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	clientAuth, err := NewClientAuth(context.TODO(), &StorageClientConfig{TokenUrl: server.URL})
	require.NoError(t, err)
	clientAuth.MarkMountComplete() // bounded serving policy for the background loop
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()

	_, err = clientAuth.newCredentials().Token(ctx)

	assert.ErrorIs(t, err, context.Canceled)
	var interrupted *CredentialFetchInterruptedError
	assert.ErrorAs(t, err, &interrupted)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func Test_NewClientAuth_InitialPolicy(t *testing.T) {
	server := newTokenServer(t, nil)
	for _, enableMountRetries := range []bool{true, false} {
		t.Run(fmt.Sprintf("EnableMountRetries=%t", enableMountRetries), func(t *testing.T) {
			config := &StorageClientConfig{
				TokenUrl:           server.URL,
				EnableMountRetries: enableMountRetries,
				MaxRetryAttempts:   0,
				MaxRetrySleep:      30 * time.Second,
				RetryMultiplier:    2,
			}

			clientAuth, err := NewClientAuth(context.TODO(), config)

			require.NoError(t, err)
			// Mount policy regardless of --enable-mount-retries: follows the user's
			// retry config (unlimited attempts), no budget; retries HTTP 400 only
			// with --enable-mount-retries.
			mountPolicy := *clientAuth.tokenProvider.policy.Load()
			assert.Equal(t, mountCredentialRetryPolicy(config), mountPolicy)
			assert.Equal(t, NewRetryConfig(config), mountPolicy.retryConfig)
			assert.Zero(t, mountPolicy.budget)
			assert.Equal(t, enableMountRetries, mountPolicy.retryBadRequest)
			clientAuth.MarkMountComplete()
			assert.Equal(t, servingCredentialRetryPolicy, *clientAuth.tokenProvider.policy.Load())
			assert.False(t, servingCredentialRetryPolicy.retryBadRequest)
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
	assert.NotNil(t, clientAuth.TokenProvider())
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
	assert.NotNil(t, clientAuth.TokenProvider())
	assert.Len(t, clientAuth.ClientOptions(), 2) // UniverseDomain + AuthCredentials
	assert.Equal(t, mountCredentialRetryPolicy(config), *clientAuth.tokenProvider.policy.Load())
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
