package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func (s *sessionPortal) set(failIndex, unreadable bool) {
	s.mu.Lock()
	s.failIndex, s.unreadable = failIndex, unreadable
	s.mu.Unlock()
}

func TestQuotaSessionSurvivesTemporaryFailures(t *testing.T) {
	for name, fail := range map[string][2]bool{"http_500": {true, false}, "unreadable": {false, true}} {
		for _, mayLogin := range []bool{true, false} {
			fake := &sessionPortal{}
			p := newSessionTestPortal(t, fake)
			quotaOutcome(t, p)
			fake.set(fail[0], fail[1])
			failures := webFailureLimit - 1
			if !mayLogin {
				failures = 20 // it could not be replaced, so it is never given up
			}
			for range failures {
				if _, _, err := p.readQuotaSession(context.Background(), "test-tc", "test-password", mayLogin); CodeOf(err) != CodeHTTPError {
					t.Fatalf("%s: err = %v, want http_error", name, err)
				}
			}
			fake.set(false, false)
			_, outcome, err := p.readQuotaSession(context.Background(), "test-tc", "test-password", mayLogin)
			if err != nil || outcome != WebSessionReused || fake.logins != 1 {
				t.Fatalf("%s, mayLogin=%v: outcome = %q, logins = %d, err = %v", name, mayLogin, outcome, fake.logins, err)
			}
		}
	}
}

func TestQuotaSessionSurvivesTimeout(t *testing.T) {
	fake := &sessionPortal{}
	slow := make(chan struct{}, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-slow:
			<-r.Context().Done()
		default:
			fake.handler(w, r)
		}
	}))
	defer server.Close()
	p, err := NewWithClient(testConfig(server.URL+"/j_spring_security_check", "", ""), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	quotaOutcome(t, p)
	slow <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, _, err := p.QuotaSession(ctx, "test-tc", "test-password"); CodeOf(err) != CodeTimeout {
		t.Fatalf("err = %v, want timeout", err)
	}
	if got := quotaOutcome(t, p); got != WebSessionReused || fake.logins != 1 {
		t.Fatalf("outcome = %q, logins = %d", got, fake.logins)
	}
}

func TestQuotaSessionGivesUpBrokenSession(t *testing.T) {
	broken := true
	fake := &sessionPortal{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("JSESSIONID"); err == nil && c.Value == "session-1" && broken && r.URL.Path == "/index.html" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fake.handler(w, r)
	}))
	defer server.Close()
	p, err := NewWithClient(testConfig(server.URL+"/j_spring_security_check", "", ""), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	for i := range webFailureLimit { // the login's own read counts too
		if _, _, err := p.QuotaSession(context.Background(), "test-tc", "test-password"); CodeOf(err) != CodeHTTPError {
			t.Fatalf("read %d: err = %v, want http_error", i+1, err)
		}
	}
	if fake.logins != 1 {
		t.Fatalf("logins = %d, want 1 before giving up", fake.logins)
	}
	if got := quotaOutcome(t, p); got != WebSessionRelogin || fake.logins != 2 {
		t.Fatalf("outcome = %q, logins = %d, want a new session", got, fake.logins)
	}
	if got := quotaOutcome(t, p); got != WebSessionReused {
		t.Fatalf("outcome = %q, want the new session kept", got)
	}
}

func TestQuotaSessionSuccessRestartsFailureCount(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)
	quotaOutcome(t, p)
	for round := range 2 {
		fake.set(true, false)
		for range webFailureLimit - 1 {
			if _, _, err := p.QuotaSession(context.Background(), "test-tc", "test-password"); CodeOf(err) != CodeHTTPError {
				t.Fatalf("round %d: err = %v, want http_error", round, err)
			}
		}
		fake.set(false, false)
		if got := quotaOutcome(t, p); got != WebSessionReused || fake.logins != 1 {
			t.Fatalf("round %d: outcome = %q, logins = %d, want the session reused", round, got, fake.logins)
		}
	}
}

// 64 reads are one day of `run`.
func TestUnreadableQuotaPageRarelyLogsIn(t *testing.T) {
	fake := &sessionPortal{unreadable: true}
	p := newSessionTestPortal(t, fake)
	for range 64 {
		if _, _, err := p.QuotaSession(context.Background(), "test-tc", "test-password"); CodeOf(err) != CodeHTTPError {
			t.Fatalf("err = %v, want http_error", err)
		}
	}
	if fake.logins != 6 { // reads 1, 13, 25, 37, 49 and 61
		t.Fatalf("logins = %d in 64 reads, want 6", fake.logins)
	}
}

func TestEmptyCredentialsAreNeverPosted(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)
	for _, creds := range [][2]string{{"", ""}, {"test-tc", ""}, {"", "test-password"}, {" ", " "}} {
		if _, _, err := p.QuotaSession(context.Background(), creds[0], creds[1]); CodeOf(err) != CodeLoginFailed {
			t.Fatalf("quota: err = %v, want login_failed", err)
		}
		if err := p.Login(context.Background(), creds[0], creds[1]); CodeOf(err) != CodeLoginFailed {
			t.Fatalf("login: err = %v, want login_failed", err)
		}
	}
	if fake.logins != 0 {
		t.Fatalf("logins = %d, want 0", fake.logins)
	}
}

// The page after an accepted login: a login form alone means the login did not
// work, but a readable quota table counts even when a form is on the page.
func TestLoginFormAfterAcceptedLogin(t *testing.T) {
	const form = `<form><input name="j_username"><input name="j_password" type="password"></form>`
	for name, page := range map[string]string{"form_only": form, "table_and_form": quotaPageFixture() + form} {
		t.Run(name, func(t *testing.T) {
			logins := 0
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/j_spring_security_check":
					logins++
					http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "s", Path: "/"})
					http.Redirect(w, r, "/", http.StatusFound)
				case "/index.html":
					if _, err := r.Cookie("JSESSIONID"); err != nil {
						http.Redirect(w, r, "/login.html", http.StatusFound)
						return
					}
					w.Write([]byte(page))
				}
			}))
			defer server.Close()
			p, err := NewWithClient(testConfig(server.URL+"/j_spring_security_check", "", ""), server.Client())
			if err != nil {
				t.Fatal(err)
			}
			if name == "form_only" {
				if _, _, err := p.QuotaSession(context.Background(), "test-tc", "test-password"); CodeOf(err) != CodeInvalidCredentials {
					t.Fatalf("err = %v, want invalid_credentials", err)
				}
				return
			}
			if got := quotaOutcome(t, p); got != WebSessionLogin {
				t.Fatalf("first read = %q, want login", got)
			}
			if got := quotaOutcome(t, p); got != WebSessionReused || logins != 1 {
				t.Fatalf("second read = %q, logins = %d, want the session reused", got, logins)
			}
		})
	}
}
