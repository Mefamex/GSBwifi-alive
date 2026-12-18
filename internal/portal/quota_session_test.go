package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// sessionPortal is a fake portal that issues numbered JSESSIONIDs on login and
// can expire them, to test quota web session reuse.
type sessionPortal struct {
	mu       sync.Mutex
	logins   int
	valid    map[string]bool
	indexHit int
	// loginFormOnExpiry renders a 200 login form instead of redirecting.
	loginFormOnExpiry bool
	failIndex         bool
}

func (s *sessionPortal) expireAll() {
	s.mu.Lock()
	s.valid = map[string]bool{}
	s.mu.Unlock()
}

func (s *sessionPortal) handler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.valid == nil {
		s.valid = map[string]bool{}
	}
	session := ""
	if c, err := r.Cookie("JSESSIONID"); err == nil {
		session = c.Value
	}
	switch r.URL.Path {
	case "/login.html":
		w.Write([]byte(`<form action="/j_spring_security_check" method="POST"><input name="j_username"><input name="j_password" type="password"></form>`))
	case "/j_spring_security_check":
		s.logins++
		id := fmt.Sprintf("session-%d", s.logins)
		s.valid[id] = true
		http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: id, Path: "/", HttpOnly: true})
		http.Redirect(w, r, "/", http.StatusFound)
	case "/index.html":
		s.indexHit++
		if s.failIndex {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !s.valid[session] {
			if s.loginFormOnExpiry && session != "" {
				w.Write([]byte(`<form action="/j_spring_security_check" method="POST"><input name="j_username"><input name="j_password" type="password"></form>`))
				return
			}
			http.Redirect(w, r, "/login.html", http.StatusFound)
			return
		}
		w.Write([]byte(quotaPageFixture()))
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func newSessionTestPortal(t *testing.T, fake *sessionPortal) *Portal {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(fake.handler))
	t.Cleanup(server.Close)
	host := server.Listener.Addr().String()
	p, err := NewWithClient(testConfig("https://"+host+"/j_spring_security_check", "", ""), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func quotaOutcome(t *testing.T, p *Portal) string {
	t.Helper()
	report, outcome, err := p.QuotaSession(context.Background(), "test-tc", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Packages) != 2 {
		t.Fatalf("packages = %+v", report.Packages)
	}
	return outcome
}

func TestQuotaSessionReusesKeptCookie(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)

	if got := quotaOutcome(t, p); got != WebSessionLogin {
		t.Fatalf("first read = %q, want %q", got, WebSessionLogin)
	}
	for i := 0; i < 3; i++ {
		if got := quotaOutcome(t, p); got != WebSessionReused {
			t.Fatalf("read %d = %q, want %q", i+2, got, WebSessionReused)
		}
	}
	if fake.logins != 1 {
		t.Fatalf("logins = %d, want 1 for 4 reads with a valid session", fake.logins)
	}
}

func TestQuotaSessionLogsInAgainWhenCookieExpired(t *testing.T) {
	for _, loginForm := range []bool{false, true} {
		t.Run(fmt.Sprintf("login_form=%v", loginForm), func(t *testing.T) {
			fake := &sessionPortal{loginFormOnExpiry: loginForm}
			p := newSessionTestPortal(t, fake)
			quotaOutcome(t, p)
			fake.expireAll()

			if got := quotaOutcome(t, p); got != WebSessionRelogin {
				t.Fatalf("after expiry = %q, want %q", got, WebSessionRelogin)
			}
			if got := quotaOutcome(t, p); got != WebSessionReused {
				t.Fatalf("after relogin = %q, want %q", got, WebSessionReused)
			}
			if fake.logins != 2 {
				t.Fatalf("logins = %d, want 2", fake.logins)
			}
		})
	}
}

func TestQuotaSessionDropsCookieOnError(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)
	quotaOutcome(t, p)

	fake.mu.Lock()
	fake.failIndex = true
	fake.mu.Unlock()
	if _, _, err := p.QuotaSession(context.Background(), "test-tc", "test-password"); CodeOf(err) != CodeHTTPError {
		t.Fatalf("err = %v, want http_error", err)
	}
	fake.mu.Lock()
	fake.failIndex = false
	fake.mu.Unlock()

	// The failed read dropped the session, so the next one is a plain login.
	if got := quotaOutcome(t, p); got != WebSessionLogin {
		t.Fatalf("after error = %q, want %q", got, WebSessionLogin)
	}
}

func TestQuotaSessionForgetWebSession(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)
	quotaOutcome(t, p)
	p.ForgetWebSession()
	if got := quotaOutcome(t, p); got != WebSessionLogin {
		t.Fatalf("after forget = %q, want %q", got, WebSessionLogin)
	}
}

func TestQuotaKeepsSessionForPlainQuotaCalls(t *testing.T) {
	fake := &sessionPortal{}
	p := newSessionTestPortal(t, fake)
	for i := 0; i < 3; i++ {
		if _, err := p.Quota(context.Background(), "test-tc", "test-password"); err != nil {
			t.Fatal(err)
		}
	}
	if fake.logins != 1 {
		t.Fatalf("logins = %d, want 1", fake.logins)
	}
}
