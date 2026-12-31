package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// reachableTimeout bounds the reachability check. The portal usually answers in
// well under a second, but 5.1 s was measured live right after a logout.
const reachableTimeout = 20 * time.Second

// Reachable reports whether the configured portal host itself answers over
// verified HTTPS. It requests the site root, never the login endpoint, and
// sends no credentials. A server error or a redirect to another host does not
// count as the portal answering.
func (p *Portal) Reachable(ctx context.Context) error {
	if p.login.Scheme != "https" {
		return &Error{Code: CodeHTTPError, Err: errors.New("login url must use https")}
	}
	ctx, cancel := context.WithTimeout(ctx, reachableTimeout)
	defer cancel()

	root := url.URL{Scheme: p.login.Scheme, Host: p.login.Host, Path: "/"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root.String(), nil)
	if err != nil {
		return &Error{Code: CodeHTTPError, Err: err}
	}
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	req.Header.Set("Cache-Control", "no-store")

	resp, err := p.clientFor().Do(req)
	if err != nil {
		return classify(err)
	}
	defer resp.Body.Close()
	drain(resp.Body)

	if resp.StatusCode >= 500 {
		return &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", resp.StatusCode)}
	}
	if location := strings.TrimSpace(resp.Header.Get("Location")); location != "" {
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return &Error{Code: CodeHTTPError, Err: errors.New("invalid redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, p.login) {
			return &Error{Code: CodeCrossHostRedirect, Err: errors.New("redirect target is not the configured portal origin")}
		}
	}
	return nil
}
