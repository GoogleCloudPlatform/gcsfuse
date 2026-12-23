// Copyright 2020 Google LLC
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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"cloud.google.com/go/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/util"
	"golang.org/x/oauth2"
)

// newProxyTokenSource returns a TokenSource that calls an external
// endpoint for authentication and access tokens.
func newProxyTokenSource(
	ctx context.Context,
	endpoint string,
	reuseTokenFromUrl bool,
) (ts oauth2.TokenSource, err error) {
	client, endpoint, err := newProxyClient(endpoint)
	if err != nil {
		return nil, err
	}

	ts = proxyTokenSource{
		ctx:      ctx,
		endpoint: endpoint,
		client:   client,
	}
	if reuseTokenFromUrl {
		return oauth2.ReuseTokenSource(nil, ts), nil
	}
	return ts, nil
}

// newProxyClient returns the HTTP client and request URL for a token endpoint.
// "unix://" endpoints are reached over the Unix socket at the URL path, with
// the request path and query taken from the URL fragment (or query).
func newProxyClient(endpoint string) (*http.Client, string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, "", fmt.Errorf("newProxyTokenSource cannot parse endpoint %s: %w", util.RedactURL(endpoint), redactURLError(err))
	}

	client := &http.Client{}
	if u.Scheme == "unix" {
		client.Transport = &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				dialer := net.Dialer{}
				return dialer.DialContext(ctx, u.Scheme, u.Path)
			},
		}
		if escapedFragment := u.EscapedFragment(); escapedFragment != "" {
			relURL, err := url.Parse(escapedFragment)
			if err != nil {
				return nil, "", fmt.Errorf("parsing fragment %q: %w", util.RedactURL(escapedFragment), redactURLError(err))
			}
			targetURL := url.URL{
				Scheme:   "http",
				Host:     "unix",
				Path:     relURL.Path,
				RawPath:  relURL.RawPath,
				RawQuery: relURL.RawQuery,
			}
			endpoint = targetURL.String()
		} else {
			targetURL := url.URL{
				Scheme:   "http",
				Host:     "unix",
				RawQuery: u.RawQuery,
			}
			endpoint = targetURL.String()
		}
	}
	return client, endpoint, nil
}

type proxyTokenSource struct {
	ctx      context.Context
	endpoint string
	client   *http.Client
}

const (
	metadataFlavorHeader = "Metadata-Flavor"
	metadataFlavorValue  = "Google"
)

func (ts proxyTokenSource) Token() (token *oauth2.Token, err error) {
	token, resp, body, err := fetchProxyToken(context.Background(), ts.client, ts.endpoint)
	if resp != nil {
		return nil, &oauth2.RetrieveError{Response: resp, Body: body}
	}
	return token, err
}

// fetchProxyToken fetches a token from a token endpoint, bound to ctx. For a
// non-2xx response it returns the response and body (and no token or error).
func fetchProxyToken(ctx context.Context, client *http.Client, endpoint string) (token *oauth2.Token, errResp *http.Response, errBody []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("proxyTokenSource cannot create request: %w", redactURLError(err))
	}
	// The token endpoint speaks the GCE metadata server protocol, either the
	// metadata server itself or a proxy in front of it. Those servers require
	// this header on every request and reject requests without it, which is
	// what stops a browser or other naive HTTP client from being coerced into
	// fetching a token on an attacker's behalf. Sending it unconditionally is
	// harmless for endpoints that do not check it.
	req.Header.Set(metadataFlavorHeader, metadataFlavorValue)

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("proxyTokenSource cannot fetch token: %w", redactURLError(err))
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("proxyTokenSource cannot load body: %w", err)
	}

	if c := resp.StatusCode; c < 200 || c >= 300 {
		return nil, resp, body, nil
	}

	token = &oauth2.Token{}
	if err := json.Unmarshal(body, token); err != nil {
		return nil, nil, nil, fmt.Errorf("proxyTokenSource cannot decode body: %w", err)
	}

	if token.ExpiresIn != 0 && token.Expiry.IsZero() {
		token.Expiry = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	}

	return token, nil, nil, nil
}

// proxyTokenProvider is the context-aware auth.TokenProvider equivalent of
// proxyTokenSource: the HTTP request is bound to the caller's context, so
// deadlines and cancellation (e.g. per-attempt retry deadlines) apply to it.
type proxyTokenProvider struct {
	endpoint string
	client   *http.Client
}

func (p proxyTokenProvider) Token(ctx context.Context) (*auth.Token, error) {
	tok, resp, body, err := fetchProxyToken(ctx, p.client, p.endpoint)
	if resp != nil {
		return nil, &auth.Error{Response: resp, Body: body}
	}
	if err != nil {
		return nil, err
	}
	return &auth.Token{Value: tok.AccessToken, Type: tok.Type(), Expiry: tok.Expiry}, nil
}

// NewTokenProviderFromURL returns a context-aware auth.TokenProvider that
// fetches access tokens from tokenUrl. If reuseTokenFromUrl is set, tokens are
// cached (and refreshed near expiry) by go/auth's cached token provider.
func NewTokenProviderFromURL(tokenUrl string, reuseTokenFromUrl bool) (auth.TokenProvider, error) {
	client, endpoint, err := newProxyClient(tokenUrl)
	if err != nil {
		return nil, err
	}
	var tp auth.TokenProvider = proxyTokenProvider{endpoint: endpoint, client: client}
	if reuseTokenFromUrl {
		tp = auth.NewCachedTokenProvider(tp, nil)
	}
	return tp, nil
}

// redactURLError removes userinfo and query values from the URL carried by a
// *url.Error in err, so that the returned error can be logged. The error chain
// is otherwise preserved.
func redactURLError(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		urlErr.URL = util.RedactURL(urlErr.URL)
	}
	return err
}

func NewTokenSourceFromURL(ctx context.Context, tokenUrl string, reuseTokenFromUrl bool) (tokenSrc oauth2.TokenSource, err error) {
	return newProxyTokenSource(ctx, tokenUrl, reuseTokenFromUrl)
}
