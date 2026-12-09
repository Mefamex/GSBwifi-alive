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

// CheckInternet probes test_url without following redirects. A redirect whose
// Location host matches login_url is reported as portal_login_needed.
func (p *Portal) CheckInternet(ctx context.Context) (CheckResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.test.String(), nil)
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
		if strings.TrimSpace(body) == "" || !expects204(p.test) {
			return CheckResult{Status: StatusConnected}, nil
		}
		// A generate_204 endpoint answered 200 with content: a captive portal
		// intercepted the request without redirecting. The body is never logged.
		return CheckResult{Status: StatusPortalLoginNeeded}, nil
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

// expects204 reports whether the test URL is a "generate_204" style endpoint
// that answers 204 on a real connection, so any non-empty 200 means a portal.
func expects204(u *url.URL) bool {
	if u == nil {
		return false
	}
	path := strings.ToLower(u.Path)
	return strings.HasSuffix(path, "generate_204") || strings.HasSuffix(path, "/204") || strings.HasSuffix(path, "gen_204")
}
