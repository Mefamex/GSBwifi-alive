package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// Logout requests the configured logout URL without following redirects.
func (p *Portal) Logout(ctx context.Context) error {
	if p.logout == nil {
		return &Error{Code: CodeHTTPError, Err: errors.New("logout url is not configured")}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.logout.String(), nil)
	if err != nil {
		return &Error{Code: CodeHTTPError, Err: err}
	}
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	resp, err := p.clientFor().Do(req)
	if err != nil {
		return classify(err)
	}
	defer resp.Body.Close()
	drain(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent,
		http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return nil
	default:
		return &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", resp.StatusCode)}
	}
}
