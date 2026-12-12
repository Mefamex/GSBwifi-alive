package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndSessionWithCredentialsFallsBackToWebSessionLogin(t *testing.T) {
	var sawEndSessionPost bool

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			c, err := r.Cookie("JSESSIONID")
			if err != nil || c.Value != "authed-session" {
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
			if r.Method == http.MethodPost {
				sawEndSessionPost = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`<partial-response><changes></changes></partial-response>`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.TrimSpace(`
<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post">
<input type="hidden" name="javax.faces.ViewState" value="vs-123" />
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127">Oturumu Sonlandır</button>
</form>`)))
		case "/login.html":
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "pre-auth"})
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<form><input name="j_username"/><input name="j_password"/></form>`))
		case "/j_spring_security_check":
			_ = r.ParseForm()
			if r.FormValue("j_username") == "10000000146" && r.FormValue("j_password") == "secret" {
				http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "authed-session"})
				http.Redirect(w, r, "/index.html", http.StatusFound)
				return
			}
			http.Redirect(w, r, "/login.html?error=1", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	p, err := NewWithClient(Config{
		LoginURL:      server.URL + "/j_spring_security_check",
		LogoutURL:     server.URL + "/logout",
		TestURL:       server.URL + "/generate_204",
		UsernameField: "j_username",
		PasswordField: "j_password",
		SuccessText:   "giriş başarılı",
	}, server.Client())
	if err != nil {
		t.Fatalf("NewWithClient: %v", err)
	}

	// Without credentials, EndSessionOutcome preserves existing no_session behavior.
	resNoCreds, err := p.EndSessionOutcome(context.Background())
	if err != nil || resNoCreds != EndSessionNoSession {
		t.Fatalf("EndSessionOutcome = (%q, %v), want no_session", resNoCreds, err)
	}

	// With wrong credentials, returns CodeInvalidCredentials.
	_, err = p.EndSessionWithCredentials(context.Background(), "10000000146", "wrong")
	if CodeOf(err) != CodeInvalidCredentials {
		t.Fatalf("wrong creds CodeOf = %q, want %q", CodeOf(err), CodeInvalidCredentials)
	}

	// With valid credentials, logs into web session and submits End Session POST.
	res, err := p.EndSessionWithCredentials(context.Background(), "10000000146", "secret")
	if err != nil || res != EndSessionRequested {
		t.Fatalf("EndSessionWithCredentials = (%q, %v), want requested", res, err)
	}
	if !sawEndSessionPost {
		t.Fatal("expected PrimeFaces End Session POST after web session login")
	}
}
