package update

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func safeHTTPClient(base *http.Client, allowInsecure bool) *http.Client {
	var c http.Client
	if base != nil {
		c = *base
		if c.Timeout <= 0 {
			c.Timeout = applyTimeout
		}
	} else {
		c = http.Client{Timeout: applyTimeout}
	}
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
	if u.Scheme == "https" {
		return nil
	}
	if allowInsecure && u.Scheme == "http" {
		return nil
	}
	return fmt.Errorf("refusing non-HTTPS URL scheme %q", u.Scheme)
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
