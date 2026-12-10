package portal

import (
	"context"
	"errors"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

const (
	endSessionButtonID = "servisUpdateForm:j_idt127"
	servisFormID       = "servisUpdateForm"
)

// Quota reads portal quota information without changing the current internet
// session. It creates a separate web session only when /index.html asks for
// login, using the supplied portal credentials.
func (p *Portal) Quota(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, error) {
	if p.login.Scheme != "https" {
		return plugin.QuotaReport{}, &Error{Code: CodeHTTPError, Err: errors.New("login url must use https")}
	}

	client, err := p.newWebSessionClient()
	if err != nil {
		return plugin.QuotaReport{}, err
	}
	indexURL := p.portalURL("/index.html")

	body, needsLogin, err := p.fetchWebPage(ctx, client, indexURL)
	if err != nil {
		return plugin.QuotaReport{}, err
	}
	if !needsLogin {
		if report, parseErr := parseQuotaReport(body); parseErr == nil {
			return report, nil
		}
	}

	if needsLogin || p.pageHasLoginForm(body) {
		if err := p.webSessionLogin(ctx, client, tcKimlik, sifre); err != nil {
			return plugin.QuotaReport{}, err
		}
		body, needsLogin, err = p.fetchWebPage(ctx, client, indexURL)
		if err != nil {
			return plugin.QuotaReport{}, err
		}
		if needsLogin {
			return plugin.QuotaReport{}, &Error{Code: CodeInvalidCredentials, Err: errors.New("portal web session login rejected")}
		}
	}

	report, err := parseQuotaReport(body)
	if err != nil {
		return plugin.QuotaReport{}, &Error{Code: CodeHTTPError, Err: err}
	}
	return report, nil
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
