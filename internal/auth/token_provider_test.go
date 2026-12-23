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

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_NewTokenProviderFromURL_Success(t *testing.T) {
	server := startFakeJSONTokenServer(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`)
	defer server.Close()

	tp, err := NewTokenProviderFromURL(server.URL, false)
	require.NoError(t, err)
	tok, err := tp.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "tok", tok.Value)
	assert.Equal(t, "Bearer", tok.Type)
	assert.WithinDuration(t, time.Now().Add(time.Hour), tok.Expiry, time.Minute)
}

func Test_NewTokenProviderFromURL_InvalidURL(t *testing.T) {
	tp, err := NewTokenProviderFromURL(":", false)

	assert.Error(t, err)
	assert.Nil(t, tp)
}

func Test_NewTokenProviderFromURL_ServerErrorIsAuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	tp, err := NewTokenProviderFromURL(server.URL, false)
	require.NoError(t, err)

	_, err = tp.Token(context.Background())

	var authErr *auth.Error
	require.True(t, errors.As(err, &authErr), "err: %v", err)
	assert.Equal(t, http.StatusServiceUnavailable, authErr.Response.StatusCode)
}

// The request is bound to the caller's context, so a hanging token URL doesn't
// block past the caller's deadline (e.g. a retry attempt's deadline).
func Test_NewTokenProviderFromURL_HonorsContext(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release // token endpoint hangs
	}))
	// server.Close waits for in-flight handlers, so release them first.
	defer server.Close()
	defer close(release)
	tp, err := NewTokenProviderFromURL(server.URL, false)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()

	_, err = tp.Token(ctx)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func Test_NewTokenProviderFromURL_ReuseCachesToken(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = fmt.Fprintln(w, `{"access_token":"tok","token_type":"Bearer","expires_in":3600}`)
	}))
	defer server.Close()

	for _, reuse := range []bool{true, false} {
		t.Run(fmt.Sprintf("reuse=%t", reuse), func(t *testing.T) {
			hits.Store(0)
			tp, err := NewTokenProviderFromURL(server.URL, reuse)
			require.NoError(t, err)

			for range 3 {
				_, err := tp.Token(context.Background())
				require.NoError(t, err)
			}

			if reuse {
				assert.EqualValues(t, 1, hits.Load())
			} else {
				assert.EqualValues(t, 3, hits.Load())
			}
		})
	}
}

func Test_NewTokenProviderFromURL_UnixSocket(t *testing.T) {
	socketPath, listener := createTempUnixSocket(t)
	expectedEscapedPath := "/computeMetadata/v1/instance/service-accounts/default/token"
	expectedQuery := "foo=bar"
	startFakeUDSTokenServer(t, listener, expectedEscapedPath, expectedQuery, "uds-token")
	tokenURL := fmt.Sprintf("unix://%s#%s?%s", socketPath, expectedEscapedPath, expectedQuery)
	tp, err := NewTokenProviderFromURL(tokenURL, false)
	require.NoError(t, err)

	tok, err := tp.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "uds-token", tok.Value)
}

func Test_NewTokenProviderFromURL_SendsMetadataFlavorHeader(t *testing.T) {
	var gotHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get(metadataFlavorHeader)
		_, _ = fmt.Fprintln(w, `{"access_token":"tok"}`)
	}))
	defer server.Close()
	tp, err := NewTokenProviderFromURL(server.URL, false)
	require.NoError(t, err)

	_, err = tp.Token(context.Background())

	require.NoError(t, err)
	assert.Equal(t, metadataFlavorValue, gotHeader)
}
