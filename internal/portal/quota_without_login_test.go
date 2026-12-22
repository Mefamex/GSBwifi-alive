package portal

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuotaWithoutLoginNeverSendsCredentials(t *testing.T) {
	for _, loginForm := range []bool{false, true} {
		fake := &sessionPortal{loginFormOnExpiry: loginForm}
		p := newSessionTestPortal(t, fake)
		ctx := context.Background()

		if _, _, err := p.QuotaWithoutLogin(ctx); !errors.Is(err, ErrLoginRequired) {
			t.Fatalf("no session: err = %v, want ErrLoginRequired", err)
		}
		if fake.logins != 0 {
			t.Fatalf("logins = %d, want 0", fake.logins)
		}

		quotaOutcome(t, p) // a normal read keeps its session
		if _, outcome, err := p.QuotaWithoutLogin(ctx); err != nil || outcome != WebSessionReused {
			t.Fatalf("kept session: outcome = %q, err = %v", outcome, err)
		}
		fake.expireAll()
		if _, _, err := p.QuotaWithoutLogin(ctx); !errors.Is(err, ErrLoginRequired) {
			t.Fatalf("expired session: err = %v, want ErrLoginRequired", err)
		}
		if fake.logins != 1 {
			t.Fatalf("logins = %d, want only the normal read's login", fake.logins)
		}
	}
}

func TestQuotaWithoutLoginReadsOpenPage(t *testing.T) {
	for name, page := range map[string]string{
		"quota":      quotaPageFixture(),
		"login_form": `<form><input name="j_username"><input name="j_password" type="password"></form>`,
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/index.html" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.Write([]byte(page))
			}))
			defer server.Close()
			p, err := NewWithClient(testConfig(server.URL+"/j_spring_security_check", "", ""), server.Client())
			if err != nil {
				t.Fatal(err)
			}
			report, outcome, err := p.QuotaWithoutLogin(context.Background())
			if name == "login_form" {
				if !errors.Is(err, ErrLoginRequired) {
					t.Fatalf("err = %v, want ErrLoginRequired", err)
				}
				return
			}
			if err != nil || outcome != WebSessionNone || len(report.Packages) != 2 {
				t.Fatalf("outcome = %q, packages = %d, err = %v", outcome, len(report.Packages), err)
			}
		})
	}
}
