package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func TestRunTestLogoutUsesEndSession(t *testing.T) {
	var sawEndSession bool
	var sawLogout bool

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			if r.Method == http.MethodPost {
				sawEndSession = true
				w.Write([]byte(`<partial-response><changes></changes></partial-response>`))
				return
			}
			w.Write([]byte(strings.TrimSpace(`
<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post">
<input type="hidden" name="javax.faces.ViewState" value="view-state" />
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127">Oturumu Sonlandır</button>
</form>`)))
		case "/logout":
			sawLogout = true
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	host := server.Listener.Addr().String()
	cfg := portal.Config{
		LoginURL:      "https://" + host + "/j_spring_security_check",
		LogoutURL:     "https://" + host + "/logout",
		TestURL:       "https://" + host + "/test",
		UsernameField: "j_username",
		PasswordField: "j_password",
		SuccessText:   "giriş başarılı",
		Timeout:       2 * time.Second,
	}
	client, err := portal.NewWithClient(cfg, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	report := &checkReport{ConfigOK: true}
	if code := runTestLogout(context.Background(), client, report, logx.NewDiscardLogger(), "check-1", io.Discard); code != exitOK {
		t.Fatalf("runTestLogout exit = %d", code)
	}
	if report.TestLogout != "ok" {
		t.Fatalf("report.TestLogout = %q", report.TestLogout)
	}
	if !sawEndSession || sawLogout {
		t.Fatalf("sawEndSession=%v sawLogout=%v", sawEndSession, sawLogout)
	}
}
