package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Login sends the credentials to login_url. It succeeds on a same-host
// redirect or when the 200 response contains success_text. CAPTCHA challenges
// are reported as captcha_required and never solved.
//
// After an accepted login idle connections are dropped: GSBWIFI stops answering
// on TCP connections opened before the login, so reusing the one that carried
// the portal redirect stalled the first verification probe until its timeout.
func (p *Portal) Login(ctx context.Context, tcKimlik, sifre string) error {
	err := p.postLogin(ctx, tcKimlik, sifre)
	if err == nil {
		p.client.CloseIdleConnections()
	}
	return err
}

// requireCredentials refuses a login that would post an empty username or
// password. It is not a rejection by the portal, so the code is login_failed.
func requireCredentials(tcKimlik, sifre string) error {
	if strings.TrimSpace(tcKimlik) == "" || strings.TrimSpace(sifre) == "" {
		return &Error{Code: CodeLoginFailed, Err: errors.New("credentials are not set")}
	}
	return nil
}

func (p *Portal) postLogin(ctx context.Context, tcKimlik, sifre string) error {
	p.setLastLoginRedirectPath("")
	if p.login.Scheme != "https" {
		return &Error{Code: CodeHTTPError, Err: errors.New("login url must use https")}
	}

	if err := requireCredentials(tcKimlik, sifre); err != nil {
		return err
	}
	form := url.Values{}
	form.Set(p.cfg.UsernameField, tcKimlik)
	form.Set(p.cfg.PasswordField, sifre)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.login.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return &Error{Code: CodeHTTPError, Err: err}
	}
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := p.clientFor().Do(req)
	if err != nil {
		return classify(err)
	}
	defer resp.Body.Close()

	switch code := resp.StatusCode; {
	case code >= 300 && code < 400:
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return &Error{Code: CodeHTTPError, Err: errors.New("login redirect without Location")}
		}
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return &Error{Code: CodeHTTPError, Err: errors.New("invalid login redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, p.login) {
			return &Error{Code: CodeCrossHostRedirect, Err: errors.New("login redirected to a different origin")}
		}
		if isFailureRedirect(target, p.login) {
			return &Error{Code: CodeInvalidCredentials, Err: errors.New("portal rejected the credentials")}
		}
		p.setLastLoginRedirectPath(target.Path)
		return nil
	case code == http.StatusOK:
		body, readErr := readLimited(resp.Body, 256*1024)
		if readErr != nil {
			return &Error{Code: CodeNetworkError, Err: readErr}
		}
		if containsSuccess(body, p.cfg.SuccessText) {
			return nil
		}
		if containsCaptcha(body) {
			return &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		if containsRejection(body) {
			return &Error{Code: CodeInvalidCredentials, Err: errors.New("portal rejected the credentials")}
		}
		return &Error{Code: CodeLoginFailed, Err: errors.New("unrecognized login response")}
	case code == http.StatusUnauthorized:
		body, _ := readLimited(resp.Body, 64*1024)
		if containsCaptcha(body) {
			return &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		return &Error{Code: CodeInvalidCredentials, Err: fmt.Errorf("portal returned status %d", code)}
	case code == http.StatusForbidden:
		body, _ := readLimited(resp.Body, 64*1024)
		if containsCaptcha(body) {
			return &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		return &Error{Code: CodeLoginFailed, Err: fmt.Errorf("portal returned status %d", code)}
	default:
		return &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", code)}
	}
}

func sameHost(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Hostname(), b.Hostname())
}

// failureMarkers are URL fragments that show a same-host redirect went to an
// error page instead of a success page.
var failureMarkers = []string{"error", "fail", "hata", "denied"}

// isFailureRedirect reports whether a same-host login redirect points at an
// error or login page. Spring Security portals redirect wrong passwords to
// /login?error instead of returning 401, so the redirect target must be
// inspected to classify the rejection correctly.
func isFailureRedirect(target, login *url.URL) bool {
	path := strings.ToLower(target.Path)
	probe := path + "?" + strings.ToLower(target.RawQuery)
	for _, marker := range failureMarkers {
		if strings.Contains(probe, marker) {
			return true
		}
	}
	loginPath := strings.TrimSuffix(strings.ToLower(login.Path), "/")
	if loginPath != "" && strings.TrimSuffix(path, "/") == loginPath {
		return true
	}
	base := path
	if index := strings.LastIndex(base, "/"); index >= 0 {
		base = base[index+1:]
	}
	switch base {
	case "login", "signin", "login.html", "signin.html":
		return true
	}
	return false
}

func containsSuccess(body, successText string) bool {
	return containsFolded(body, successText)
}

var captchaMarkers = []string{
	"captcha",
	"dogrulama kodu",
	"guvenlik kodu",
	"tek kullanimlik sifre",
}

func containsCaptcha(body string) bool {
	for _, marker := range captchaMarkers {
		if containsFolded(body, marker) {
			return true
		}
	}
	return false
}
