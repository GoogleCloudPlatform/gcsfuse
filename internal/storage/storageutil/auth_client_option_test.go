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
	"os"
	"path/filepath"
	"testing"

	"cloud.google.com/go/auth"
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
	assert.IsType(t, &retryingTokenSource{}, tokenSrc)
	assert.Len(t, clientOpts, 1)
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

func Test_newClientCredentials_CarriesNoQuotaProject(t *testing.T) {
	// The auth library reads this variable for credentials that have no quota project of their own.
	t.Setenv(QuotaProjectEnvVar, "")

	creds := newClientCredentials(&mockTokenProvider{}, "googleapis.com")

	quotaProject, err := creds.QuotaProjectID(context.Background())
	require.NoError(t, err)
	assert.Empty(t, quotaProject)
}

func Test_newClientCredentials_UsesGivenTokenProviderAndUniverseDomain(t *testing.T) {
	tokenProvider := &mockTokenProvider{tokens: []*auth.Token{{Value: "client-token"}}}

	creds := newClientCredentials(tokenProvider, "client.example.com")

	token, err := creds.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "client-token", token.Value)
	universeDomain, err := creds.UniverseDomain(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "client.example.com", universeDomain)
}

// writeCredentialsFile writes a user credentials file that names quotaProject
// as its quota project, and returns the path of the file.
func writeCredentialsFile(t *testing.T, quotaProject string) string {
	t.Helper()
	content := fmt.Sprintf(`{"type":"authorized_user","client_id":"id","client_secret":"secret","refresh_token":"token","quota_project_id":%q}`, quotaProject)
	credentialsFile := filepath.Join(t.TempDir(), "credentials.json")
	require.NoError(t, os.WriteFile(credentialsFile, []byte(content), 0600))
	return credentialsFile
}

func TestQuotaProject(t *testing.T) {
	const (
		fileQuotaProject = "file-quota-project"
		envQuotaProject  = "env-quota-project"
		keyFile          = "testdata/key.json" // Names no quota project.
		tokenURL         = "http://localhost/token"
	)
	keyFileWithQuotaProject := writeCredentialsFile(t, fileQuotaProject)
	tests := []struct {
		name     string
		envValue string
		config   StorageClientConfig
		expected string
	}{
		{
			name:     "CredentialsFile",
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject, EnableGoogleLibAuth: true},
			expected: fileQuotaProject,
		},
		{
			name:     "EnvironmentTakesPrecedenceOverCredentialsFile",
			envValue: envQuotaProject,
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject, EnableGoogleLibAuth: true},
			expected: envQuotaProject,
		},
		{
			name:     "EnvironmentOnly",
			envValue: envQuotaProject,
			config:   StorageClientConfig{KeyFile: keyFile, EnableGoogleLibAuth: true},
			expected: envQuotaProject,
		},
		{
			name:     "None",
			config:   StorageClientConfig{KeyFile: keyFile, EnableGoogleLibAuth: true},
			expected: "",
		},
		{
			name:     "AnonymousAccess",
			envValue: envQuotaProject,
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject, EnableGoogleLibAuth: true, AnonymousAccess: true},
			expected: "",
		},
		{
			name:     "TokenUrlUsesEnvironment",
			envValue: envQuotaProject,
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject, EnableGoogleLibAuth: true, TokenUrl: tokenURL},
			expected: envQuotaProject,
		},
		{
			name:     "TokenUrlIgnoresCredentialsFile",
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject, EnableGoogleLibAuth: true, TokenUrl: tokenURL},
			expected: "",
		},
		{
			name:     "GoogleLibAuthDisabledUsesEnvironment",
			envValue: envQuotaProject,
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject},
			expected: envQuotaProject,
		},
		{
			name:     "GoogleLibAuthDisabledIgnoresCredentialsFile",
			config:   StorageClientConfig{KeyFile: keyFileWithQuotaProject},
			expected: "",
		},
		{
			name:     "UnreadableCredentials",
			config:   StorageClientConfig{KeyFile: "no-such-file", EnableGoogleLibAuth: true},
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(QuotaProjectEnvVar, tc.envValue)

			quotaProject := QuotaProject(context.Background(), &tc.config)

			assert.Equal(t, tc.expected, quotaProject)
		})
	}
}
