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
	"sync/atomic"
	"testing"

	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTokenURLServer returns a token-URL server that counts requests and
// responds with the given status code.
func newTokenURLServer(t *testing.T, statusCode int, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			_, _ = fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer","expires_in":3600}`)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func tokenURLClientConfig(tokenURL string) storageutil.StorageClientConfig {
	sc := storageutil.GetDefaultStorageClientConfig(keyFile)
	sc.TokenUrl = tokenURL
	sc.ReuseTokenFromUrl = true
	sc.EnableGoogleLibAuth = true
	sc.EnableHNS = false
	sc.ClientProtocol = cfg.HTTP1
	return sc
}

func TestNewStorageHandle_CreatesSharedClientAuth(t *testing.T) {
	var hits atomic.Int32
	server := newTokenURLServer(t, http.StatusOK, &hits)

	sh, err := NewStorageHandle(context.Background(), tokenURLClientConfig(server.URL), "")

	require.NoError(t, err)
	sc := sh.(*storageClient)
	require.NotNil(t, sc.clientAuth)
	// Creating the handle doesn't fetch a token; priming does.
	assert.EqualValues(t, 0, hits.Load())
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
			assert.NoError(t, PrimeCredentials(context.Background(), sh))
			MarkMountComplete(sh) // must not panic
		})
	}
}

func TestPrimeCredentials_TokenIsSharedWithDataClient(t *testing.T) {
	var hits atomic.Int32
	server := newTokenURLServer(t, http.StatusOK, &hits)
	sh, err := NewStorageHandle(context.Background(), tokenURLClientConfig(server.URL), "")
	require.NoError(t, err)
	sc := sh.(*storageClient)

	require.NoError(t, PrimeCredentials(context.Background(), sh))
	require.EqualValues(t, 1, hits.Load())
	// The HTTP data client is built from the same (primed) client auth.
	httpClient, err := sc.getClient(context.Background(), false, TestBucketName, "")
	require.NoError(t, err)
	require.NotNil(t, httpClient)
	tok, err := sc.clientAuth.TokenSource.Token()

	require.NoError(t, err)
	assert.Equal(t, "dummy-token", tok.AccessToken)
	// No additional mint: the data client reuses the token fetched at mount.
	assert.EqualValues(t, 1, hits.Load())
	MarkMountComplete(sh)
}

func TestPrimeCredentials_PermanentErrorFailsMount(t *testing.T) {
	for _, enableMountRetries := range []bool{false, true} {
		t.Run(fmt.Sprintf("EnableMountRetries=%t", enableMountRetries), func(t *testing.T) {
			var hits atomic.Int32
			server := newTokenURLServer(t, http.StatusForbidden, &hits)
			config := tokenURLClientConfig(server.URL)
			config.EnableMountRetries = enableMountRetries
			sh, err := NewStorageHandle(context.Background(), config, "")
			require.NoError(t, err)

			err = PrimeCredentials(context.Background(), sh)

			require.Error(t, err)
			assert.True(t, storageutil.IsCredentialFetchError(err))
			assert.True(t, storageutil.IsCredentialAccessDenied(err))
			// Permanent errors are not retried.
			assert.EqualValues(t, 1, hits.Load())
		})
	}
}
