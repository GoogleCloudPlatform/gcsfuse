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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/option"
)

////////////////////////////////////////////////////////////////////////
// Tests
////////////////////////////////////////////////////////////////////////

func Test_GetClientAuthOptionsAndTokenSource_TokenUrlSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer"}`)
	}))
	defer server.Close()
	config := &StorageClientConfig{
		TokenUrl:          server.URL,
		ReuseTokenFromUrl: false,
		KeyFile:           "testdata/key.json",
	}

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.NoError(t, err)
	assert.NotNil(t, tokenSrc)
	assert.Len(t, clientOpts, 1) // Only tokenSource option attached
}

func Test_GetClientAuthOptionsAndTokenSource_TokenUrlError(t *testing.T) {
	config := &StorageClientConfig{TokenUrl: ":"}

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.Error(t, err)
	assert.Nil(t, tokenSrc)
	assert.Empty(t, clientOpts)
}

func Test_GetClientAuthOptionsAndTokenSource_TokenUrlWithMountRetries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer"}`)
	}))
	defer server.Close()
	config := &StorageClientConfig{
		TokenUrl:           server.URL,
		EnableMountRetries: true,
	}

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.NoError(t, err)
	assert.NotNil(t, tokenSrc)
	// Bounded credential retries are the outermost layer; mount retries are inside.
	require.IsType(t, &credRetryingTokenSource{}, tokenSrc)
	assert.IsType(t, &retryingTokenSource{}, tokenSrc.(*credRetryingTokenSource).base)
	assert.Len(t, clientOpts, 1)
}

func Test_GetClientAuthOptionsAndTokenSource_TokenUrlWrappedWithCredentialRetries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"access_token":"dummy-token","token_type":"Bearer"}`)
	}))
	defer server.Close()
	config := &StorageClientConfig{TokenUrl: server.URL}

	_, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.NoError(t, err)
	assert.IsType(t, &credRetryingTokenSource{}, tokenSrc)
}

func Test_GetClientAuthOptionsAndTokenSource_FallbackToKeyFileSuccess(t *testing.T) {
	config := &StorageClientConfig{
		TokenUrl: "", // triggers fallback
		KeyFile:  "testdata/key.json",
	}

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.NoError(t, err)
	assert.NotNil(t, tokenSrc)
	assert.Len(t, clientOpts, 2) // UniverseDomain + AuthCredentials
}

func Test_GetClientAuthOptionsAndTokenSource_FallbackToKeyFileWithMountRetries(t *testing.T) {
	config := &StorageClientConfig{
		KeyFile:            "testdata/key.json",
		EnableMountRetries: true,
	}

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.NoError(t, err)
	assert.NotNil(t, tokenSrc)
	assert.Len(t, clientOpts, 2) // UniverseDomain + AuthCredentials
}

func Test_GetClientAuthOptionsAndTokenSource_FallbackToKeyFileError(t *testing.T) {
	config := &StorageClientConfig{TokenUrl: "", KeyFile: "fake-key"}
	var clientOpts []option.ClientOption

	clientOpts, tokenSrc, err := GetClientAuthOptionsAndTokenSource(context.TODO(), config)

	assert.Error(t, err)
	assert.Nil(t, tokenSrc)
	assert.Empty(t, clientOpts)
}
