package portal

import (
	"context"
	"errors"
	"net/http"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// Web session outcomes of one quota read, logged as `web_session`.
const (
	// WebSessionReused: the kept JSESSIONID still worked; no login was sent.
	WebSessionReused = "reused"
	// WebSessionRelogin: a kept session had expired or was given up, so a fresh login was sent.
	WebSessionRelogin = "relogin"
	// WebSessionLogin: no session was kept yet, so a login was sent.
	WebSessionLogin = "login"
	// WebSessionNone: the page was readable without a login (no session kept).
	WebSessionNone = "none"
)

// ErrLoginRequired is wrapped by QuotaWithoutLogin errors when the quota page
// is only shown after a login.
var ErrLoginRequired = errors.New("web session needs a login")

// QuotaSession reads the quota like Quota, but first tries the web session
// (cookie jar) kept from the previous login, so a long-running `run`
// does not send a new portal login every 15-30 minutes. When the portal
// asks for a login again, it falls back to a fresh login once. The
// cookie stays in memory only; it is never written to disk or logged.
//
// The second result says which of the WebSession* outcomes happened.
func (p *Portal) QuotaSession(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, string, error) {
	return p.readQuotaSession(ctx, tcKimlik, sifre, true)
}

// QuotaWithoutLogin reads the quota without ever sending credentials: from the
// kept web session, or from a page that is readable without a login. Otherwise
// the error wraps ErrLoginRequired.
func (p *Portal) QuotaWithoutLogin(ctx context.Context) (plugin.QuotaReport, string, error) {
	return p.readQuotaSession(ctx, "", "", false)
}

// webFailureLimit is how many reads in a row may fail with a kept session
// before it is given up for a new login: 3, then 6, 12 and 24 while no read
// succeeds. A broken session is replaced soon, but a page that stays unreadable
// does not cost a login at every refresh.
func (p *Portal) webFailureLimit() int {
	return 3 << min(p.webGiveUps, 3)
}

// readQuotaSession keeps the web session until the portal asks for a login or
// it is given up. Without mayLogin it is never given up: it could not be replaced.
func (p *Portal) readQuotaSession(ctx context.Context, tcKimlik, sifre string, mayLogin bool) (plugin.QuotaReport, string, error) {
	p.webMu.Lock()
	defer p.webMu.Unlock()

	kept := p.webClient
	if kept != nil && mayLogin && p.webFailures >= p.webFailureLimit() {
		p.webGiveUps++
	} else if kept != nil {
		report, ok, err := p.quotaFromKeptSession(ctx, kept)
		if err != nil {
			p.webFailures++
			kept.CloseIdleConnections() // the next read must not reuse a dead connection
			return plugin.QuotaReport{}, "", err
		}
		if ok {
			p.webFailures, p.webGiveUps = 0, 0
			return report, WebSessionReused, nil
		}
	}
	p.webClient, p.webFailures = nil, 0

	client, err := p.newWebSessionClient()
	if err != nil {
		return plugin.QuotaReport{}, "", err
	}
	report, loggedIn, err := p.quotaWithClient(ctx, client, tcKimlik, sifre, mayLogin)
	if loggedIn {
		p.webClient = client
	}
	if err != nil {
		if loggedIn {
			p.webFailures = 1
		}
		return plugin.QuotaReport{}, "", err
	}
	p.webGiveUps = 0
	outcome := WebSessionNone
	if loggedIn {
		outcome = WebSessionLogin
		if kept != nil {
			outcome = WebSessionRelogin
		}
	}
	return report, outcome, nil
}

// quotaFromKeptSession reads /index.html with a kept session. ok is false only
// when the portal asks for a login (redirect or login form), so the caller logs
// in again. Any other failure, also a page that is not understood, is returned
// as it is: it does not show that the session ended.
func (p *Portal) quotaFromKeptSession(ctx context.Context, client *http.Client) (plugin.QuotaReport, bool, error) {
	body, needsLogin, err := p.fetchWebPage(ctx, client, p.portalURL("/index.html"))
	if err != nil {
		return plugin.QuotaReport{}, false, err
	}
	if needsLogin || p.pageHasLoginForm(body) {
		return plugin.QuotaReport{}, false, nil
	}
	report, err := parseQuotaReport(body)
	if err != nil {
		return plugin.QuotaReport{}, false, &Error{Code: CodeHTTPError, Err: err}
	}
	return report, true, nil
}

// ForgetWebSession drops the kept quota web session, so the next quota read
// logs in again.
func (p *Portal) ForgetWebSession() {
	p.webMu.Lock()
	p.webClient = nil
	p.webMu.Unlock()
}
