package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
)

func (p *Portal) newWebSessionClient() (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, &Error{Code: CodeHTTPError, Err: err}
	}
	timeout := defaultTimeout
	if p.client != nil && p.client.Timeout > 0 {
		timeout = p.client.Timeout
	}
	client := newHTTPClient(timeout)
	client.Jar = jar
	client.CheckRedirect = noRedirect
	if p.client != nil && p.client.Transport != nil {
		client.Transport = p.client.Transport
	}
	return client, nil
}

func (p *Portal) portalURL(path string) *url.URL {
	ref, _ := url.Parse(path)
	return p.login.ResolveReference(ref)
}

func (p *Portal) fetchWebPage(ctx context.Context, client *http.Client, pageURL *url.URL) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL.String(), nil)
	if err != nil {
		return "", false, &Error{Code: CodeHTTPError, Err: err}
	}
	p.setWebHeaders(req)
	resp, err := client.Do(req)
	if err != nil {
		return "", false, classify(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		drain(resp.Body)
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return "", false, &Error{Code: CodeHTTPError, Err: errors.New("redirect without Location")}
		}
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return "", false, &Error{Code: CodeHTTPError, Err: errors.New("invalid redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, req.URL) {
			return "", false, &Error{Code: CodeCrossHostRedirect, Err: errors.New("redirect target is not the configured portal origin")}
		}
		if isLoginRedirect(target) {
			return "", true, nil
		}
		return "", false, &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected web redirect status %d", resp.StatusCode)}
	}
	if resp.StatusCode != http.StatusOK {
		drain(resp.Body)
		return "", false, &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", resp.StatusCode)}
	}
	body, err := readLimited(resp.Body, 1024*1024)
	if err != nil {
		return "", false, &Error{Code: CodeNetworkError, Err: err}
	}
	return body, false, nil
}

func isLoginRedirect(target *url.URL) bool {
	if target == nil {
		return false
	}
	path := strings.ToLower(target.Path)
	return strings.Contains(path, "login") || strings.HasSuffix(path, "/cikisson.html")
}

func (p *Portal) webSessionLogin(ctx context.Context, client *http.Client, tcKimlik, sifre string) error {
	if err := requireCredentials(tcKimlik, sifre); err != nil {
		return err
	}
	loginPageURL := p.portalURL("/login.html")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loginPageURL.String(), nil)
	if err != nil {
		return &Error{Code: CodeHTTPError, Err: err}
	}
	p.setWebHeaders(req)
	resp, err := client.Do(req)
	if err != nil {
		return classify(err)
	}
	resp.Body.Close() // PrimeFaces login only needs server-set session cookies.

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return &Error{Code: CodeHTTPError, Err: errors.New("login page redirect without Location")}
		}
		target, parseErr := req.URL.Parse(location)
		if parseErr != nil {
			return &Error{Code: CodeHTTPError, Err: errors.New("invalid redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, req.URL) {
			return &Error{Code: CodeCrossHostRedirect, Err: errors.New("login redirected to a different origin")}
		}
		if strings.Contains(strings.ToLower(target.Path), "index") || target.Path == "/" {
			return nil
		}
	} else if resp.StatusCode != http.StatusOK {
		return &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected login page status %d", resp.StatusCode)}
	}

	form := url.Values{}
	form.Set(p.cfg.UsernameField, tcKimlik)
	form.Set(p.cfg.PasswordField, sifre)
	postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.login.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return &Error{Code: CodeHTTPError, Err: err}
	}
	p.setWebHeaders(postReq)
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.Header.Set("Accept", "text/html,application/xhtml+xml")

	postResp, err := client.Do(postReq)
	if err != nil {
		return classify(err)
	}
	defer postResp.Body.Close()

	switch code := postResp.StatusCode; {
	case code >= 300 && code < 400:
		location := strings.TrimSpace(postResp.Header.Get("Location"))
		if location == "" {
			return &Error{Code: CodeHTTPError, Err: errors.New("login redirect without Location")}
		}
		target, parseErr := postReq.URL.Parse(location)
		if parseErr != nil {
			return &Error{Code: CodeHTTPError, Err: errors.New("invalid login redirect Location")}
		}
		if target.Scheme != "https" || target.User != nil || !sameOrigin(target, p.login) {
			return &Error{Code: CodeCrossHostRedirect, Err: errors.New("login redirected to a different origin")}
		}
		if isFailureRedirect(target, p.login) {
			return &Error{Code: CodeInvalidCredentials, Err: errors.New("portal rejected the credentials")}
		}
		drain(postResp.Body)
		return nil
	case code == http.StatusOK:
		body, readErr := readLimited(postResp.Body, 256*1024)
		if readErr != nil {
			return &Error{Code: CodeNetworkError, Err: readErr}
		}
		if containsSuccess(body, p.cfg.SuccessText) || strings.Contains(body, servisFormID) {
			return nil
		}
		if containsCaptcha(body) {
			return &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		if containsRejection(body) {
			return &Error{Code: CodeInvalidCredentials, Err: errors.New("portal rejected the credentials")}
		}
		// The following authenticated GET is the authoritative check.
		return nil
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		body, _ := readLimited(postResp.Body, 64*1024)
		if containsCaptcha(body) {
			return &Error{Code: CodeCaptchaRequired, Err: errors.New("portal requires human verification")}
		}
		if code == http.StatusForbidden {
			return &Error{Code: CodeLoginFailed, Err: fmt.Errorf("portal returned status %d", code)}
		}
		return &Error{Code: CodeInvalidCredentials, Err: fmt.Errorf("portal returned status %d", code)}
	default:
		return &Error{Code: CodeHTTPError, Err: fmt.Errorf("unexpected status %d", code)}
	}
}

func (p *Portal) setWebHeaders(req *http.Request) {
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	req.Header.Set("Cache-Control", "no-store")
	req.Header.Set("Pragma", "no-cache")
	if p.cfg.UserAgent == "" {
		req.Header.Set("User-Agent", defaultUserAgent)
	}
}
