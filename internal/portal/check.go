package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Status is the result of a connectivity check.
type Status string

const (
	// StatusConnected means the connectivity endpoint answered 200/204.
	StatusConnected Status = "connected"
	// StatusPortalLoginNeeded means the endpoint redirected to the configured
	// portal host.
	StatusPortalLoginNeeded Status = "portal_login_needed"
	// StatusDisconnected means no usable internet and no matching portal.
	StatusDisconnected Status = "disconnected"
)

// CheckResult describes one connectivity probe.
type CheckResult struct {
	Status   Status
	Location string
}

// CheckInternet probes the configured test URL(s) without following redirects.
// When multiple URLs are configured, any portal redirect or interception takes
// precedence over a whitelisted 204 endpoint, and at least one verified endpoint
// confirms connectivity when others fail with transient errors.
func (p *Portal) CheckInternet(ctx context.Context) (CheckResult, error) {
	urls := p.tests
	if len(urls) == 0 && p.test != nil {
		urls = []*url.URL{p.test}
	}
	if len(urls) == 0 {
		return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeHTTPError, Err: errors.New("no test url configured")}
	}
	if len(urls) == 1 {
		return p.checkOne(ctx, urls[0])
	}

	var anyConnected bool
	var lastErr error
	for _, u := range urls {
		res, err := p.checkOne(ctx, u)
		if res.Status == StatusPortalLoginNeeded {
			return res, nil
		}
		if err == nil && res.Status == StatusConnected {
			anyConnected = true
			continue
		}
		// A timeout is kept only when every probe timed out, so callers can tell
		// a silent network from one that answered with something unexpected.
		if err != nil && (lastErr == nil || CodeOf(err) != CodeTimeout) {
			lastErr = err
		}
	}
	if anyConnected {
		return CheckResult{Status: StatusConnected}, nil
	}
	return CheckResult{Status: StatusDisconnected}, lastErr
}

func (p *Portal) checkOne(ctx context.Context, targetURL *url.URL) (CheckResult, error) {
	if p.probeTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.probeTimeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL.String(), nil)
	if err != nil {
		return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeHTTPError, Err: err}
	}
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	req.Header.Set("Cache-Control", "no-store")
	req.Header.Set("Pragma", "no-cache")

	resp, err := p.clientFor().Do(req)
	if err != nil {
		return CheckResult{Status: StatusDisconnected}, classify(err)
	}
	defer resp.Body.Close()

	switch code := resp.StatusCode; {
	case code == http.StatusNoContent:
		drain(resp.Body)
		return CheckResult{Status: StatusConnected}, nil
	case code == http.StatusOK:
		body, _ := readLimited(resp.Body, 4096)
		if expects204(targetURL) {
			if strings.TrimSpace(body) == "" {
				return CheckResult{Status: StatusConnected}, nil
			}
			// A generate_204 endpoint answered 200 with content: a captive portal
			// intercepted the request without redirecting. The body is never logged.
			return CheckResult{Status: StatusPortalLoginNeeded}, nil
		}
		if expected := expectedBodyToken(targetURL); expected != "" {
			if strings.Contains(strings.ToLower(body), expected) {
				return CheckResult{Status: StatusConnected}, nil
			}
			return CheckResult{Status: StatusPortalLoginNeeded}, nil
		}
		if hasPortalMarker(body) {
			return CheckResult{Status: StatusPortalLoginNeeded}, nil
		}
		return CheckResult{Status: StatusConnected}, nil
	case code >= 300 && code < 400:
		drain(resp.Body)
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeHTTPError, Err: errors.New("redirect without Location")}
		}
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeHTTPError, Err: errors.New("invalid redirect Location")}
		}
		if sameHost(target, p.login) {
			return CheckResult{Status: StatusPortalLoginNeeded, Location: target.String()}, nil
		}
		return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeCrossHostRedirect, Err: errors.New("redirect target is not the configured portal host")}
	default:
		drain(resp.Body)
		return CheckResult{Status: StatusDisconnected}, &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", code)}
	}
}

// expectedBodyToken returns a case-insensitive substring expected in 200 OK
// responses for well-known plain-HTTP connectivity endpoints.
func expectedBodyToken(u *url.URL) string {
	if u == nil {
		return ""
	}
	path := strings.ToLower(u.Path)
	switch {
	case strings.HasSuffix(path, "/success.txt"):
		return "success"
	case strings.HasSuffix(path, "/connecttest.txt"):
		return "microsoft connect test"
	default:
		return ""
	}
}

func hasPortalMarker(body string) bool {
	lower := strings.ToLower(body)
	for _, marker := range []string{"wifi.gsb.gov.tr", "j_spring_security_check", "gsbwifi", "captive portal"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// expects204 reports whether the test URL is a "generate_204" style endpoint
// that answers 204 on a real connection, so any non-empty 200 means a portal.
func expects204(u *url.URL) bool {
	if u == nil {
		return false
	}
	path := strings.ToLower(u.Path)
	return strings.HasSuffix(path, "generate_204") || strings.HasSuffix(path, "/204") || strings.HasSuffix(path, "gen_204")
}
