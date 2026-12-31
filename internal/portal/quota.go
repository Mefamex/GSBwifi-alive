package portal

import (
	"context"
	"errors"
	"net/http"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

const (
	endSessionButtonID = "servisUpdateForm:j_idt127"
	servisFormID       = "servisUpdateForm"
)

// Quota reads portal quota information without changing the current internet
// session. It reuses the web session kept from the previous read when it still
// works (see QuotaSession) and otherwise creates a separate web session, logging
// in only when /index.html asks for it.
func (p *Portal) Quota(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, error) {
	report, _, err := p.QuotaSession(ctx, tcKimlik, sifre)
	return report, err
}

// quotaWithClient reads the quota with a fresh web session client. loggedIn
// reports whether a portal login was accepted, so the session is worth keeping
// even when the page after it could not be read.
// With mayLogin false no credentials are sent and a page that asks for a login
// gives ErrLoginRequired.
func (p *Portal) quotaWithClient(ctx context.Context, client *http.Client, tcKimlik, sifre string, mayLogin bool) (plugin.QuotaReport, bool, error) {
	if p.login.Scheme != "https" {
		return plugin.QuotaReport{}, false, &Error{Code: CodeHTTPError, Err: errors.New("login url must use https")}
	}
	indexURL := p.portalURL("/index.html")

	body, needsLogin, err := p.fetchWebPage(ctx, client, indexURL)
	if err != nil {
		return plugin.QuotaReport{}, false, err
	}
	if !needsLogin {
		if report, parseErr := parseQuotaReport(body); parseErr == nil {
			return report, false, nil
		}
	}

	loggedIn := false
	if needsLogin || p.pageHasLoginForm(body) {
		if !mayLogin {
			return plugin.QuotaReport{}, false, &Error{Code: CodeLoginFailed, Err: ErrLoginRequired}
		}
		if err := p.webSessionLogin(ctx, client, tcKimlik, sifre); err != nil {
			return plugin.QuotaReport{}, false, err
		}
		loggedIn = true
		body, needsLogin, err = p.fetchWebPage(ctx, client, indexURL)
		if err != nil {
			return plugin.QuotaReport{}, true, err
		}
		if needsLogin {
			return plugin.QuotaReport{}, false, errWebLoginRejected()
		}
	}

	report, err := parseQuotaReport(body)
	if err != nil {
		if loggedIn && p.pageHasLoginForm(body) {
			return plugin.QuotaReport{}, false, errWebLoginRejected()
		}
		return plugin.QuotaReport{}, loggedIn, &Error{Code: CodeHTTPError, Err: err}
	}
	return report, loggedIn, nil
}

// errWebLoginRejected is for a portal that still asks for a login after it
// seemed to accept one. Because the rejection was not explicitly confirmed, it
// reports CodeLoginFailed instead of CodeInvalidCredentials so quota login is
// not suspended permanently on a transient redirect loop.
func errWebLoginRejected() error {
	return &Error{Code: CodeLoginFailed, Err: errors.New("portal web session login did not complete")}
}

func (p *Portal) pageHasLoginForm(page string) bool {
	if p.cfg.UsernameField == "" || p.cfg.PasswordField == "" {
		return false
	}
	var hasUsername, hasPassword bool
	for _, tag := range inputTagRE.FindAllString(page, -1) {
		attrs := htmlAttrs(tag)
		if attrs["name"] == p.cfg.UsernameField {
			hasUsername = true
		}
		if attrs["name"] == p.cfg.PasswordField {
			hasPassword = true
		}
	}
	return hasUsername && hasPassword
}
