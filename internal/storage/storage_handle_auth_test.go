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

package storage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/googlecloudplatform/gcsfuse/v3/cfg"
	"github.com/googlecloudplatform/gcsfuse/v3/internal/storage/storageutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTokenURLServer returns a token-URL server that counts token mints.
func newTokenURLServer(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer","expires_in":3600}`)
	}))
	t.Cleanup(server.Close)
	return server
}

// newFakeGCSJSONServer returns a minimal GCS JSON API server that answers any
// request with object metadata and records the Authorization headers it saw.
func newFakeGCSJSONServer(t *testing.T) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var authHeaders []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"kind":"storage#object","bucket":%q,"name":"obj","size":"1","generation":"1","metageneration":"1"}`, TestBucketName)
	}))
	t.Cleanup(server.Close)
	return server, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), authHeaders...)
	}
}

func tokenURLClientConfig(tokenURL, endpoint string) storageutil.StorageClientConfig {
	sc := storageutil.GetDefaultStorageClientConfig(keyFile)
	sc.TokenUrl = tokenURL
	sc.ReuseTokenFromUrl = true
	sc.EnableGoogleLibAuth = true
	sc.EnableHNS = true
	sc.CustomEndpoint = endpoint
	sc.ClientProtocol = cfg.HTTP1
	return sc
}

func TestNewStorageHandle_NoClientAuthForAnonymousOrLegacyAuth(t *testing.T) {
	anonymous := storageutil.GetDefaultStorageClientConfig(keyFile)
	anonymous.AnonymousAccess = true
	legacy := storageutil.GetDefaultStorageClientConfig(keyFile)
	legacy.EnableGoogleLibAuth = false

	for name, config := range map[string]storageutil.StorageClientConfig{"anonymous": anonymous, "legacy": legacy} {
		t.Run(name, func(t *testing.T) {
			sh, err := NewStorageHandle(context.Background(), config, "")

			require.NoError(t, err)
			assert.Nil(t, sh.(*storageClient).clientAuth)
			sh.MarkMountComplete() // must not panic
		})
	}
}

// The control client and the data clients of a storage handle share one token
// provider: the token fetched by the control client at mount (GetStorageLayout)
// is reused by the HTTP client created afterwards, without a second mint.
func TestNewStorageHandle_ControlAndHTTPClientsShareToken(t *testing.T) {
	var mints atomic.Int32
	tokenServer := newTokenURLServer(t, &mints)
	gcsServer, authHeaders := newFakeGCSJSONServer(t)
	sh, err := NewStorageHandle(context.Background(), tokenURLClientConfig(tokenServer.URL, gcsServer.URL), "")
	require.NoError(t, err)
	sc := sh.(*storageClient)
	require.NotNil(t, sc.rawStorageControlClientWithoutGaxRetries, "control client should be created")
	require.NotNil(t, sc.clientAuth)
	assert.EqualValues(t, 0, mints.Load(), "creating the handle must not mint a token")

	// The control client authenticates through sc.clientAuth (its client
	// options come from sc.clientAuth.ClientOptions()). Simulate its GetStorageLayout
	// token fetch at mount.
	_, err = sc.clientAuth.TokenProvider().Token(context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 1, mints.Load())
	// Then the data client is created and used, as on the first workload op.
	httpClient, err := sc.getClient(context.Background(), false, TestBucketName, "")
	require.NoError(t, err)
	_, err = httpClient.Bucket(TestBucketName).Object("obj").Attrs(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{"Bearer dummy-token"}, authHeaders())
	assert.EqualValues(t, 1, mints.Load(), "the HTTP client must reuse the token fetched at mount")
	sh.MarkMountComplete()
}

// An HTTP request whose context is cancelled while the token fetch is slow must
// return promptly with the context error (EINTR), not wait for the token.
func TestHTTPClient_CancelledRequestStopsWaitingForToken(t *testing.T) {
	release := make(chan struct{})
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release // token endpoint hangs
	}))
	t.Cleanup(tokenServer.Close)
	t.Cleanup(func() { close(release) })
	gcsServer, authHeaders := newFakeGCSJSONServer(t)
	sh, err := NewStorageHandle(context.Background(), tokenURLClientConfig(tokenServer.URL, gcsServer.URL), "")
	require.NoError(t, err)
	sh.MarkMountComplete() // a FUSE op after mount: bounded serving policy
	httpClient, err := sh.(*storageClient).getClient(context.Background(), false, TestBucketName, "")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()

	_, err = httpClient.Bucket(TestBucketName).Object("obj").Attrs(ctx)

	require.Error(t, err)
	// google-api-go replaces the transport error with ctx.Err() once the
	// request context is done, so only the context error is asserted here.
	assert.ErrorIs(t, err, context.Canceled)
	// Without the request context reaching the token provider, this would
	// block until the token fetch gives up (~20s).
	assert.Less(t, time.Since(start), 5*time.Second)
	assert.Empty(t, authHeaders(), "no request should reach GCS without a token")
}
