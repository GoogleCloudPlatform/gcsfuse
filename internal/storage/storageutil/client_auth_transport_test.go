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
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cloud.google.com/go/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ctxRecordingTokenProvider struct {
	gotCtx context.Context
	err    error
}

func (p *ctxRecordingTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	p.gotCtx = ctx
	if p.err != nil {
		return nil, p.err
	}
	return &auth.Token{Value: "tok", Type: "Bearer"}, nil
}

type closeTrackingBody struct {
	io.Reader
	closed bool
}

func (b *closeTrackingBody) Close() error {
	b.closed = true
	return nil
}

func TestTokenProviderTransport_SetsAuthHeaderWithRequestContext(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
	}))
	t.Cleanup(server.Close)
	tp := &ctxRecordingTokenProvider{}
	rt := &tokenProviderTransport{base: http.DefaultTransport, tp: tp}
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "request-ctx")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	resp, err := rt.RoundTrip(req)

	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, "Bearer tok", gotAuth)
	assert.Equal(t, "request-ctx", tp.gotCtx.Value(ctxKey{}), "token must be fetched with the request's context")
	assert.Empty(t, req.Header.Get("Authorization"), "caller's request must not be modified")
}

func TestCreateHttpClientWithTokenProvider_NilProvider(t *testing.T) {
	sc := GetDefaultStorageClientConfig("")

	_, err := CreateHttpClientWithTokenProvider(&sc, nil, cfg.HTTP1)

	assert.Error(t, err)
}

func TestCreateHttpClientWithTokenProvider_NilProviderAnonymous(t *testing.T) {
	sc := GetDefaultStorageClientConfig("")
	sc.AnonymousAccess = true

	httpClient, err := CreateHttpClientWithTokenProvider(&sc, nil, cfg.HTTP1)

	require.NoError(t, err)
	assert.NotNil(t, httpClient)
}

func TestTokenProviderTransport_TokenErrorClosesBody(t *testing.T) {
	tokenErr := errors.New("token failed")
	rt := &tokenProviderTransport{base: http.DefaultTransport, tp: &ctxRecordingTokenProvider{err: tokenErr}}
	body := &closeTrackingBody{Reader: strings.NewReader("data")}
	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:1", body)
	require.NoError(t, err)

	_, err = rt.RoundTrip(req)

	assert.ErrorIs(t, err, tokenErr)
	assert.True(t, body.closed)
}
