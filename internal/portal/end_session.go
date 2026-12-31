package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// EndSessionResult reports whether an end-session request was sent or no
// session was present. It does not claim server-side confirmation beyond the
// portal's accepted response.
type EndSessionResult string

const (
	EndSessionRequested EndSessionResult = "requested"
	EndSessionNoSession EndSessionResult = "no_session"
	EndSessionFailed    EndSessionResult = "failed"
)

// EndSession terminates the active internet session. On GSBWIFI this is the
// portal's `End Session` / `Oturumu Sonlandır` PrimeFaces button, not the
// Spring `/logout` web-session route. An absent session is already ended.
func (p *Portal) EndSession(ctx context.Context) error {
	_, err := p.EndSessionOutcome(ctx)
	return err
}

// EndSessionOutcome exposes the no-session case while preserving EndSession's
// simpler error-only API for existing callers.
func (p *Portal) EndSessionOutcome(ctx context.Context) (EndSessionResult, error) {
	return p.EndSessionWithCredentials(ctx, "", "")
}

// EndSessionWithCredentials terminates the active internet session. It first
// checks /index.html without logging in; if the portal ties the page to a web
// JSESSIONID and credentials are provided, it establishes a web session first
// before submitting the PrimeFaces End Session action.
func (p *Portal) EndSessionWithCredentials(ctx context.Context, tcKimlik, sifre string) (EndSessionResult, error) {
	if p.login.Scheme != "https" {
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("login url must use https")}
	}

	client, err := p.newWebSessionClient()
	if err != nil {
		return EndSessionFailed, err
	}
	indexURL := p.portalURL("/index.html")

	body, needsLogin, err := p.fetchWebPage(ctx, client, indexURL)
	if err != nil {
		return EndSessionFailed, err
	}
	if needsLogin || p.pageHasLoginForm(body) {
		if strings.TrimSpace(tcKimlik) == "" || strings.TrimSpace(sifre) == "" {
			return EndSessionNoSession, nil
		}
		if err := p.webSessionLogin(ctx, client, tcKimlik, sifre); err != nil {
			return EndSessionFailed, err
		}
		body, needsLogin, err = p.fetchWebPage(ctx, client, indexURL)
		if err != nil {
			return EndSessionFailed, err
		}
		if needsLogin || p.pageHasLoginForm(body) {
			return EndSessionNoSession, nil
		}
	}

	formAttrs, ok := findServisUpdateForm(body)
	if !ok {
		if p.pageHasLoginForm(body) {
			return EndSessionNoSession, nil
		}
		if containsCaptcha(body) {
			return EndSessionFailed, &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("end-session form not found")}
	}

	viewState := findViewState(body)
	if viewState == "" {
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("PrimeFaces ViewState not found")}
	}

	sourceID := findEndSessionButton(body)
	if sourceID == "" {
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("end-session button not found")}
	}

	formID := strings.TrimSpace(formAttrs["id"])
	if formID == "" {
		formID = servisFormID
	}
	formName := strings.TrimSpace(formAttrs["name"])
	if formName == "" {
		formName = formID
	}

	formURL := indexURL
	if action := strings.TrimSpace(formAttrs["action"]); action != "" {
		formURL, err = reqURLParse(indexURL, action)
		if err != nil {
			return EndSessionFailed, &Error{Code: CodeHTTPError, Err: err}
		}
	}
	if !validEndSessionFormURL(formURL, indexURL) {
		return EndSessionFailed, &Error{Code: CodeCrossHostRedirect, Err: errors.New("end-session form action is not the configured /index.html page")}
	}

	form := url.Values{}
	form.Set("javax.faces.partial.ajax", "true")
	form.Set("javax.faces.source", sourceID)
	form.Set("javax.faces.partial.execute", "@all")
	form.Set("javax.faces.ViewState", viewState)
	form.Set(formName, formName)
	form.Set(sourceID, sourceID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, formURL.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: err}
	}
	p.setWebHeaders(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "text/xml,application/xml")
	req.Header.Set("Faces-Request", "partial/ajax")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", indexURL.String())

	resp, err := client.Do(req)
	if err != nil {
		return EndSessionFailed, classify(err)
	}
	defer resp.Body.Close()

	switch code := resp.StatusCode; {
	case code >= 300 && code < 400:
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("end-session redirect without Location")}
		}
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("invalid redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, req.URL) {
			return EndSessionFailed, &Error{Code: CodeCrossHostRedirect, Err: errors.New("end-session redirected to a different origin")}
		}
		if isFailureRedirect(target, p.login) || isLoginRedirect(target) {
			return EndSessionFailed, &Error{Code: CodeLoginFailed, Err: errors.New("end-session redirected to login or error page")}
		}
		drain(resp.Body)
		return EndSessionRequested, nil
	case code == http.StatusOK:
		responseBody, readErr := readLimited(resp.Body, 256*1024)
		if readErr != nil {
			return EndSessionFailed, &Error{Code: CodeNetworkError, Err: readErr}
		}
		if !partialResponseOK(responseBody) {
			return EndSessionFailed, &Error{Code: CodeHTTPError, Err: errors.New("portal did not return an accepted PrimeFaces partial response")}
		}
		return EndSessionRequested, nil
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		body, _ := readLimited(resp.Body, 64*1024)
		if containsCaptcha(body) {
			return EndSessionFailed, &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		if code == http.StatusForbidden {
			return EndSessionFailed, &Error{Code: CodeLoginFailed, Err: fmt.Errorf("portal returned status %d", code)}
		}
		return EndSessionFailed, &Error{Code: CodeInvalidCredentials, Err: fmt.Errorf("portal returned status %d", code)}
	default:
		return EndSessionFailed, &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", code)}
	}
}

func partialResponseOK(responseBody string) bool {
	cleaned := htmlCommentRE.ReplaceAllString(responseBody, " ")
	lower := strings.ToLower(cleaned)
	if !strings.Contains(lower, "<partial-response") {
		return false
	}
	return !strings.Contains(lower, "<error") && !strings.Contains(lower, "<error-name") && !strings.Contains(lower, "<redirect")
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	if !strings.EqualFold(a.Scheme, b.Scheme) || !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	return urlPort(a) == urlPort(b)
}

func reqURLParse(base *url.URL, ref string) (*url.URL, error) {
	return base.Parse(ref)
}

func validEndSessionFormURL(formURL, indexURL *url.URL) bool {
	if formURL == nil || indexURL == nil {
		return false
	}
	// EndSession always returns to the already verified HTTPS origin. We do
	// not permit rendered markup to redirect ViewState to any other page.
	if formURL.Scheme != "https" || indexURL.Scheme != "https" || formURL.User != nil || formURL.Opaque != "" {
		return false
	}
	if !sameOrigin(formURL, indexURL) {
		return false
	}
	if formURL.Path != "/index.html" || formURL.RawQuery != "" || formURL.Fragment != "" || formURL.ForceQuery {
		return false
	}
	// A rendered `/index.html` or `index.html` action resolves to this path;
	// query/fragment variants were rejected above.
	return true
}

func urlPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	if u.Scheme == "http" {
		return "80"
	}
	return ""
}
