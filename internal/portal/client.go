package portal

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultTimeout = 20 * time.Second
	// defaultProbeTimeout bounds one connectivity probe. A logged-out GSBWIFI may
	// never answer it, so a long wait only delays the login; the portal itself
	// keeps defaultTimeout.
	defaultProbeTimeout = 10 * time.Second
	defaultUserAgent    = "gsbwifi-alive (+https://github.com/Mefamex/GSBwifi-alive)"
)

// newHTTPClient returns the hardened client used for all portal traffic:
//   - redirects are never followed (CheckRedirect is pinned, even for
//     injected clients);
//   - TLS verification is always on (InsecureSkipVerify stays false);
//   - environment proxies are ignored so that requests cannot be rerouted;
//   - every request has a timeout.
func newHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          8,
		IdleConnTimeout:       60 * time.Second,
	}
	return &http.Client{
		Timeout:       timeout,
		Transport:     transport,
		CheckRedirect: noRedirect,
	}
}

func noRedirect(*http.Request, []*http.Request) error {
	// Returning ErrUseLastResponse exposes the original 3xx response to the
	// caller instead of following the Location header.
	return http.ErrUseLastResponse
}

// Config holds portal endpoints and form details.
type Config struct {
	LoginURL      string
	LogoutURL     string
	TestURL       string
	TestURLs      []string
	UsernameField string
	PasswordField string
	SuccessText   string
	Timeout       time.Duration
	UserAgent     string
}

// Portal is a hardened captive-portal client.
type Portal struct {
	cfg    Config
	login  *url.URL
	logout *url.URL
	test   *url.URL
	tests  []*url.URL
	client *http.Client

	probeTimeout time.Duration

	// webMu guards webClient: the quota web session (cookie jar) kept between
	// quota reads, in memory only.
	webMu     sync.Mutex
	webClient *http.Client
	// webFailures counts reads in a row that failed with the kept session.
	webFailures int

	redirectMu       sync.Mutex
	lastRedirectPath string
}

// New builds a portal client with the hardened HTTP transport.
func New(cfg Config) (*Portal, error) {
	return NewWithClient(cfg, nil)
}

// NewWithClient builds a portal client using the supplied HTTP client's
// transport (useful for embedding and tests). Redirect and timeout rules are
// always enforced regardless of the supplied client.
func NewWithClient(cfg Config, base *http.Client) (*Portal, error) {
	login, err := parseURL("login", cfg.LoginURL, true)
	if err != nil {
		return nil, err
	}
	logout, err := parseURL("logout", cfg.LogoutURL, false)
	if err != nil {
		return nil, err
	}
	test, err := parseURL("test", cfg.TestURL, false)
	if err != nil {
		return nil, err
	}
	var tests []*url.URL
	for _, raw := range cfg.TestURLs {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		u, parseErr := parseURL("test", raw, false)
		if parseErr != nil {
			return nil, parseErr
		}
		if u != nil {
			tests = append(tests, u)
		}
	}
	if len(tests) == 0 && test != nil {
		tests = []*url.URL{test}
	}
	if test == nil && len(tests) > 0 {
		test = tests[0]
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUserAgent
	}
	client := newHTTPClient(timeout)
	if base != nil {
		client.Transport = base.Transport
		client.Jar = base.Jar
		if base.Transport == nil {
			client.Transport = newHTTPClient(timeout).Transport
		}
	}

	return &Portal{cfg: cfg, login: login, logout: logout, test: test, tests: tests, client: client, probeTimeout: defaultProbeTimeout}, nil
}

func parseURL(name, raw string, required bool) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if required {
			return nil, fmt.Errorf("%s url must not be empty", name)
		}
		return nil, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s url: %w", name, err)
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("%s url must include a host", name)
	}
	return parsed, nil
}

// LoginHost returns the host credentials are allowed to reach.
func (p *Portal) LoginHost() string { return p.login.Host }

// LastLoginRedirectPath returns only the path (never query or fragment) from
// the most recent accepted same-host login redirect.
func (p *Portal) LastLoginRedirectPath() string {
	p.redirectMu.Lock()
	defer p.redirectMu.Unlock()
	return p.lastRedirectPath
}

func (p *Portal) setLastLoginRedirectPath(path string) {
	if i := strings.IndexAny(path, "?#;"); i >= 0 {
		path = path[:i]
	}
	p.redirectMu.Lock()
	defer p.redirectMu.Unlock()
	p.lastRedirectPath = path
}

// clientFor returns a copy of the client with redirect following disabled.
func (p *Portal) clientFor() *http.Client {
	client := *p.client
	client.CheckRedirect = noRedirect
	if client.Timeout <= 0 {
		client.Timeout = defaultTimeout
	}
	return &client
}

func drain(body io.Reader) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 4096))
}

func readLimited(body io.Reader, limit int64) (string, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit))
	if err != nil {
		return "", err
	}
	return string(data), nil
}
