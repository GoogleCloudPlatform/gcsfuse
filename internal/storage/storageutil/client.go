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
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"strings"
	"time"

	gauth "cloud.google.com/go/auth"
	"cloud.google.com/go/auth/httptransport"
	"github.com/google/s2a-go"
	"github.com/googlecloudplatform/gcsfuse/v4/cfg"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/auth"
	"github.com/googlecloudplatform/gcsfuse/v4/metrics"
	dns "github.com/ncruces/go-dns"
	"go.opentelemetry.io/contrib/instrumentation/net/http/httptrace/otelhttptrace"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"golang.org/x/oauth2"
)

// ConfigureDialerWithLocalAddr sets dialer.LocalAddr to the given IPv4 or IPv6
// address, so that all connections made with the dialer originate from it.
// IPv6 addresses may be bracketed ("[2001:db8::1]") or not ("2001:db8::1"),
// and may carry a zone ("fe80::1%eth0"). The port is set to 0, so the OS
// picks an ephemeral local port.
func ConfigureDialerWithLocalAddr(dialer *net.Dialer, socketAddress string) error {
	host := strings.TrimSpace(socketAddress)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("failed to parse socket address %q: %w", socketAddress, err)
	}
	dialer.LocalAddr = net.TCPAddrFromAddrPort(netip.AddrPortFrom(addr, 0))
	return nil
}

const urlSchemeSeparator = "://"

type StorageClientConfig struct {
	/** Common client parameters. */

	// ClientProtocol decides the go-sdk client to create.
	ClientProtocol     cfg.Protocol
	UserAgent          string
	CustomEndpoint     string
	KeyFile            string
	TokenUrl           string
	ReuseTokenFromUrl  bool
	MaxRetrySleep      time.Duration
	RetryMultiplier    float64
	EnableMountRetries bool
	LocalSocketAddress string
	S2AAddress         string
	S2ASpiffeID        string

	/** HTTP client parameters. */
	MaxConnsPerHost            int
	MaxIdleConnsPerHost        int
	MaxRetryAttempts           int
	HttpClientTimeout          time.Duration
	ExperimentalEnableJsonRead bool
	AnonymousAccess            bool

	/** Grpc client parameters. */
	GrpcConnPoolSize        int
	GrpcPathStrategy        cfg.DirectPathStrategy
	EnableGrpcReadChecksums bool

	// Enabling new API flow for HNS bucket.
	EnableHNS bool
	// Prefix to restrict access to (from only-dir config).
	OnlyDir string
	// EnableGoogleLibAuth indicates whether to use the google library authentication flow
	EnableGoogleLibAuth bool

	ReadStallRetryConfig cfg.ReadStallGcsRetriesConfig

	// MountConfigsHeader is the base64url-encoded ConfigPayload proto sent as
	// x-goog-storage-gcsfuse-features metadata on GetStorageLayout calls.
	MountConfigsHeader string

	MetricHandle metrics.MetricHandle

	TracingEnabled bool

	EnableHTTPDNSCache bool

	EnableGrpcMetrics bool

	// IsGKE inspects the mountPoint and indicates if running in a GKE environment.
	IsGKE bool

	// EnableGrpcByDefault enforces DirectPath connectivity for gRPC and falls back to HTTP if unavailable.
	EnableGrpcByDefault bool

	WriteConfig *cfg.WriteConfig
}

// http1ALPNProto is the ALPN protocol that must be negotiated when GCSFuse is
// configured with client-protocol=http1.
const http1ALPNProto = "http/1.1"

// s2aDialTimeout bounds one S2A-backed dial, including the S2A stream and the
// TLS handshake with GCS. It matches the default of s2a.NewS2ADialTLSContextFunc.
const s2aDialTimeout = 6 * time.Second

// newS2ADialTLSContextForHTTP1 returns an S2A-backed TLS dialer which pins the
// negotiated ALPN protocol to HTTP/1.1.
//
// s2a.NewS2ADialTLSContextFunc cannot be used for the http1 transport because
// s2a-go hardcodes the TLS config's NextProtos to {"h2"}. The connection it
// returns is a *tls.Conn, so http.Transport records a negotiated protocol of
// "h2". Since the http1 transport intentionally leaves TLSNextProto empty in
// order to disable HTTP/2, the transport would then speak HTTP/1.1 over an
// HTTP/2-negotiated connection and every request would fail while parsing the
// server's first HTTP/2 frame.
func newS2ADialTLSContextForHTTP1(opts *s2a.ClientOptions, baseDialer *net.Dialer) (func(ctx context.Context, network, addr string) (net.Conn, error), error) {
	factory, err := s2a.NewTLSClientConfigFactory(opts)
	if err != nil {
		return nil, fmt.Errorf("while creating S2A TLS client config factory: %w", err)
	}

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		serverName, _, err := net.SplitHostPort(addr)
		if err != nil {
			serverName = addr
		}

		// s2a-go opens a stream to S2A for each TLS config and only closes it when
		// ctx is done. All streams share one connection to S2A, which limits how
		// many can be open, so ctx must end with the dial.
		ctx, cancel := context.WithTimeout(ctx, s2aDialTimeout)
		defer cancel()

		tlsConfig, err := factory.Build(ctx, &s2a.TLSClientConfigOptions{ServerName: serverName})
		if err != nil {
			return nil, fmt.Errorf("while building S2A TLS config for %q: %w", addr, err)
		}
		tlsConfig.NextProtos = []string{http1ALPNProto}

		return (&tls.Dialer{NetDialer: baseDialer, Config: tlsConfig}).DialContext(ctx, network, addr)
	}, nil
}

// proxyFromEnvironment selects the proxy for HTTP client requests. It is a
// variable so tests can supply a proxy function without depending on the
// process-wide environment cache in net/http.
var proxyFromEnvironment = http.ProxyFromEnvironment

// rejectHTTPSProxyWithS2A wraps a transport proxy function so that HTTPS
// requests fail instead of routing through a proxy when S2A is configured.
// Go's http.Transport does not invoke DialTLSContext for proxied HTTPS
// requests, so allowing a proxy would bypass the S2A transport.
func rejectHTTPSProxyWithS2A(proxy func(*http.Request) (*url.URL, error)) func(*http.Request) (*url.URL, error) {
	return func(req *http.Request) (*url.URL, error) {
		proxyURL, err := proxy(req)
		if err != nil || proxyURL == nil || req == nil || req.URL == nil || !strings.EqualFold(req.URL.Scheme, "https") {
			return proxyURL, err
		}
		return nil, fmt.Errorf("S2A is configured but proxy %q applies to %q: HTTPS requests through a proxy cannot use the S2A transport (add the host to NO_PROXY or unset the S2A address)", proxyURL.Host, req.URL.Host)
	}
}

// CreateHttpClient creates the HTTP client for GCS, authenticated with an
// oauth2.TokenSource. If tokenSrc is nil, one is created from the config
// (legacy auth, i.e. --enable-google-lib-auth=false).
func CreateHttpClient(storageClientConfig *StorageClientConfig, tokenSrc oauth2.TokenSource, clientProtocol cfg.Protocol) (httpClient *http.Client, err error) {
	return createHttpClient(storageClientConfig, clientProtocol, func(base http.RoundTripper) (http.RoundTripper, error) {
		if tokenSrc == nil {
			var err error
			tokenSrc, err = CreateTokenSource(storageClientConfig)
			if err != nil {
				return nil, fmt.Errorf("while fetching tokenSource: %w", err)
			}
		}
		return &oauth2.Transport{Base: base, Source: tokenSrc}, nil
	})
}

// CreateHttpClientWithTokenProvider creates the HTTP client for GCS,
// authenticated with tp. Unlike an oauth2.TokenSource, the token is fetched
// with each request's context, so a cancelled request (e.g. an interrupted
// FUSE op) stops waiting for a token.
func CreateHttpClientWithTokenProvider(storageClientConfig *StorageClientConfig, tp gauth.TokenProvider, clientProtocol cfg.Protocol) (*http.Client, error) {
	return createHttpClient(storageClientConfig, clientProtocol, func(base http.RoundTripper) (http.RoundTripper, error) {
		if tp == nil {
			return nil, fmt.Errorf("no token provider for authenticated HTTP client")
		}
		return &tokenProviderTransport{base: base, tp: tp}, nil
	})
}

// tokenProviderTransport sets the Authorization header using a token fetched
// from tp with the request's context.
type tokenProviderTransport struct {
	base http.RoundTripper
	tp   gauth.TokenProvider
}

func (t *tokenProviderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tok, err := t.tp.Token(req.Context())
	if err != nil {
		// A RoundTripper must always close the request body.
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, err
	}
	// A RoundTripper must not modify the caller's request.
	req = req.Clone(req.Context())
	httptransport.SetAuthHeader(tok, req)
	return t.base.RoundTrip(req)
}

// createHttpClient creates the HTTP client for GCS. wrapAuth adds
// authentication to the base transport (not called for anonymous access).
func createHttpClient(storageClientConfig *StorageClientConfig, clientProtocol cfg.Protocol, wrapAuth func(base http.RoundTripper) (http.RoundTripper, error)) (httpClient *http.Client, err error) {
	dialer := net.Dialer{}
	if storageClientConfig.LocalSocketAddress != "" {
		if err := ConfigureDialerWithLocalAddr(&dialer, storageClientConfig.LocalSocketAddress); err != nil {
			return nil, fmt.Errorf("failed to configure dialer with local-socket-address %q: %w", storageClientConfig.LocalSocketAddress, err)
		}
	}
	if storageClientConfig.EnableHTTPDNSCache {
		dialer.Resolver = dns.NewCachingResolver(nil, dns.MinCacheTTL(1*time.Minute))
	}

	var dialTLSContext func(ctx context.Context, network, addr string) (net.Conn, error)
	proxy := proxyFromEnvironment
	if storageClientConfig.S2AAddress != "" {
		proxy = rejectHTTPSProxyWithS2A(proxyFromEnvironment)
		var localIdentity s2a.Identity
		if storageClientConfig.S2ASpiffeID != "" {
			localIdentity = s2a.NewSpiffeID(storageClientConfig.S2ASpiffeID)
		}
		s2aClientOptions := &s2a.ClientOptions{
			S2AAddress:    storageClientConfig.S2AAddress,
			LocalIdentity: localIdentity,
			// GCS is a Google endpoint serving a WebPKI certificate, so S2A must
			// validate the peer chain against Google roots. Leaving this unset
			// sends VerificationMode UNSPECIFIED, which some S2A implementations
			// interpret as SPIFFE peer verification and then reject the GCS
			// certificate for not being a SPIFFE SVID.
			VerificationMode: s2a.ConnectToGoogle,
		}
		if clientProtocol == cfg.HTTP1 {
			dialTLSContext, err = newS2ADialTLSContextForHTTP1(s2aClientOptions, &dialer)
			if err != nil {
				return nil, fmt.Errorf("while creating S2A dialer for http1: %w", err)
			}
		} else {
			dialTLSContext = s2a.NewS2ADialTLSContextFunc(s2aClientOptions)
		}
	}

	var transport *http.Transport
	// Using http1 makes the client more performant.
	if clientProtocol == cfg.HTTP1 {
		transport = &http.Transport{
			DialContext:         dialer.DialContext,
			DialTLSContext:      dialTLSContext,
			Proxy:               proxy,
			MaxConnsPerHost:     storageClientConfig.MaxConnsPerHost,
			MaxIdleConnsPerHost: storageClientConfig.MaxIdleConnsPerHost,
			// This disables HTTP/2 in transport.
			TLSNextProto: make(
				map[string]func(string, *tls.Conn) http.RoundTripper,
			),
		}
	} else {
		// For http2, change in MaxConnsPerHost doesn't affect the performance.
		transport = &http.Transport{
			DialContext:       dialer.DialContext,
			DialTLSContext:    dialTLSContext,
			Proxy:             proxy,
			DisableKeepAlives: true,
			MaxConnsPerHost:   storageClientConfig.MaxConnsPerHost,
			ForceAttemptHTTP2: true,
		}
	}

	var clientTransport http.RoundTripper = transport
	// Wrap transport with OAuth2 token source unless anonymous access is requested.
	// S2A only secures the channel: it establishes an mTLS connection to GCS but
	// conveys no IAM principal, so GCS still rejects the request as an anonymous
	// caller unless an OAuth token is attached. The two mechanisms are
	// complementary, not alternatives.
	if !storageClientConfig.AnonymousAccess {
		clientTransport, err = wrapAuth(transport)
		if err != nil {
			return nil, err
		}
	}

	httpClient = &http.Client{
		Transport: clientTransport,
		Timeout:   storageClientConfig.HttpClientTimeout,
	}

	if !storageClientConfig.AnonymousAccess {
		// Setting UserAgent through RoundTripper middleware
		httpClient.Transport = &userAgentRoundTripper{
			wrapped:   httpClient.Transport,
			UserAgent: storageClientConfig.UserAgent,
		}

		if storageClientConfig.TracingEnabled {
			httpClient.Transport = otelhttp.NewTransport(httpClient.Transport, otelhttp.WithClientTrace(func(ctx context.Context) *httptrace.ClientTrace {
				return otelhttptrace.NewClientTrace(ctx)
			}), otelhttp.WithTracerProvider(otel.GetTracerProvider()))
		}
	}

	return httpClient, nil
}

// It creates the token-source from the provided
// key-file or using ADC search order (https://cloud.google.com/docs/authentication/application-default-credentials#order).
func CreateTokenSource(storageClientConfig *StorageClientConfig) (tokenSrc oauth2.TokenSource, err error) {
	return auth.GetTokenSource(context.Background(), storageClientConfig.KeyFile, storageClientConfig.TokenUrl, storageClientConfig.ReuseTokenFromUrl)
}

// StripScheme strips the scheme part of given url.
func StripScheme(url string) string {
	// Don't strip off the scheme part for google-internal schemes.
	if strings.HasPrefix(url, "dns:///") || strings.HasPrefix(url, "google-c2p:///") || strings.HasPrefix(url, "google:///") {
		return url
	}
	if strings.Contains(url, urlSchemeSeparator) {
		url = strings.SplitN(url, urlSchemeSeparator, 2)[1]
	}
	return url
}
