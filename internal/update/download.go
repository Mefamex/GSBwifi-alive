package update

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var allowedGitHubHosts = map[string]bool{
	"api.github.com":                       true,
	"github.com":                           true,
	"objects.githubusercontent.com":        true,
	"release-assets.githubusercontent.com": true,
}

func safeHTTPClient(base *http.Client, allowInsecure bool) *http.Client {
	var c http.Client
	if base != nil {
		c = *base
		if c.Timeout <= 0 {
			c.Timeout = applyTimeout
		}
	} else {
		dialer := &net.Dialer{Timeout: applyTimeout, KeepAlive: 30 * time.Second}
		c = http.Client{
			Timeout: applyTimeout,
			Transport: &http.Transport{
				Proxy:                 nil,
				DialContext:           dialer.DialContext,
				ForceAttemptHTTP2:     true,
				TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
				TLSHandshakeTimeout:   applyTimeout,
				ResponseHeaderTimeout: applyTimeout,
				MaxIdleConns:          4,
				IdleConnTimeout:       60 * time.Second,
			},
		}
	}
	c.Jar = nil
	prev := c.CheckRedirect
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		if err := checkDownloadURL(req.URL.String(), allowInsecure); err != nil {
			return err
		}
		if prev != nil {
			return prev(req, via)
		}
		return nil
	}
	return &c
}

func checkDownloadURL(raw string, allowInsecure bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid download URL")
	}
	if u.User != nil {
		return fmt.Errorf("refusing URL with user info")
	}
	if allowInsecure && u.Scheme == "http" {
		return nil
	}
	if u.Scheme != "https" {
		return fmt.Errorf("refusing non-HTTPS URL scheme %q", u.Scheme)
	}
	if !allowInsecure {
		host := strings.ToLower(u.Hostname())
		if !allowedGitHubHosts[host] {
			return fmt.Errorf("refusing untrusted update host %q", host)
		}
		if port := u.Port(); port != "" && port != "443" {
			return fmt.Errorf("refusing non-default HTTPS port %q", port)
		}
	}
	return nil
}

func downloadBytes(ctx context.Context, client *http.Client, rawURL, current string, limit int64) ([]byte, error) {
	data, _, err := download(ctx, client, rawURL, current, limit)
	return data, err
}

func download(ctx context.Context, client *http.Client, rawURL, current string, limit int64) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "gsbwifi-alive/"+current)
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > limit {
		return nil, nil, fmt.Errorf("download exceeds %d bytes", limit)
	}
	return data, resp.Header, nil
}
