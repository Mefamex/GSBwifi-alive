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
	// WebSessionRelogin: a kept session had expired, so a fresh login was sent.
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
// (cookie jar) kept from the previous successful read, so a long-running `run`
// does not send a new portal login every 15-30 minutes. When the kept session
// no longer shows the quota page, it falls back to a fresh login once. The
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

func (p *Portal) readQuotaSession(ctx context.Context, tcKimlik, sifre string, mayLogin bool) (plugin.QuotaReport, string, error) {
	p.webMu.Lock()
	defer p.webMu.Unlock()

	kept := p.webClient
	p.webClient = nil // re-kept below only after a successful read
	if kept != nil {
		report, ok, err := p.quotaFromKeptSession(ctx, kept)
		if err != nil {
			return plugin.QuotaReport{}, "", err
		}
		if ok {
			p.webClient = kept
			return report, WebSessionReused, nil
		}
	}

	client, err := p.newWebSessionClient()
	if err != nil {
		return plugin.QuotaReport{}, "", err
	}
	report, loggedIn, err := p.quotaWithClient(ctx, client, tcKimlik, sifre, mayLogin)
	if err != nil {
		return plugin.QuotaReport{}, "", err
	}
	outcome := WebSessionNone
	if loggedIn {
		p.webClient = client
		outcome = WebSessionLogin
		if kept != nil {
			outcome = WebSessionRelogin
		}
	}
	return report, outcome, nil
}

// quotaFromKeptSession reads /index.html with a kept session. ok is false when
// the session no longer gives the quota page (login redirect, login form, or a
// page without the quota table), so the caller logs in again. Transport and
// protocol errors are returned as they are; the caller drops the session.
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
		return plugin.QuotaReport{}, false, nil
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
