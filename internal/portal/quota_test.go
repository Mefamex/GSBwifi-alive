package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func quotaPageFixture() string {
	return `<!doctype html><html><body>
<div>MEHMET AKİF AKKOÇ</div><div>Location:</div><div>Last Actions</div>
<form id="servisUpdateForm" name="servisUpdateForm" method="post" action="/index.html">
<input type="hidden" name="javax.faces.ViewState" id="j_id1:javax.faces.ViewState:0" value="view-state" autocomplete="off" />
<table id="mainPanel:kota">
<tr><td>Paket Tipi:</td><td>Sosyal Media</td></tr>
<tr><td>Toplam Kota (MB):</td><td>5120.0</td></tr>
<tr><td>Toplam Kalan Kota (MB):</td><td>5119.99</td></tr>
<tr><td>Başlangıç Tarihi:</td><td>01.12.2026</td></tr>
<tr><td>Sona Erme Tarihi:</td><td>31.12.2026</td></tr>
<tr><td>Kalan Kota Zamanı:</td><td>22 gn 2 sa 54 dk 50 sn</td></tr>
<tr><td>Paket Tipi:</td><td>Toplam</td></tr>
<tr><td>Toplam Kota (MB):</td><td>32768.0</td></tr>
<tr><td>Toplam Kalan Kota (MB):</td><td>31867.57</td></tr>
<tr><td>Başlangıç Tarihi:</td><td>01.12.2026</td></tr>
<tr><td>Sona Erme Tarihi:</td><td>31.12.2026</td></tr>
<tr><td>Kalan Kota Zamanı:</td><td>22 gn 2 sa 54 dk 50 sn</td></tr>
</table>
<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127" type="submit">Oturumu Sonlandır</button>
</form></body></html>`
}

func TestQuotaReadsAllPackagesWithoutPersonalData(t *testing.T) {
	var loginUser, loginPassword string
	var sawLogin bool
	var sawQuotaWithSession bool
	var sawLogout bool

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hasSession := func() bool {
			cookie, err := r.Cookie("JSESSIONID")
			return err == nil && cookie.Value != ""
		}
		switch r.URL.Path {
		case "/login.html":
			if hasSession() {
				http.Redirect(w, r, "/index.html", http.StatusFound)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "session", Path: "/", HttpOnly: true})
			w.Write([]byte(`<form name="f" action="/j_spring_security_check" method="POST"><input name="j_username"><input name="j_password" type="password"></form>`))
		case "/j_spring_security_check":
			sawLogin = true
			_ = r.ParseForm()
			loginUser = r.PostForm.Get("j_username")
			loginPassword = r.PostForm.Get("j_password")
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "session", Path: "/", HttpOnly: true})
			http.Redirect(w, r, "/", http.StatusFound)
		case "/index.html":
			if !hasSession() {
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
			sawQuotaWithSession = true
			w.Write([]byte(quotaPageFixture()))
		case "/logout":
			sawLogout = true
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	host := server.Listener.Addr().String()
	cfg := testConfig("https://"+host+"/j_spring_security_check", "https://"+host+"/logout", "https://"+host+"/test")
	cfg.Timeout = 2 * time.Second
	p, err := NewWithClient(cfg, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	report, err := p.Quota(context.Background(), "test-tc", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if !sawLogin || loginUser != "test-tc" || loginPassword != "test-password" {
		t.Fatalf("login form not submitted correctly: saw=%v user-set=%v password-set=%v", sawLogin, loginUser != "", loginPassword != "")
	}
	if !sawQuotaWithSession {
		t.Fatal("quota page was not read with a session cookie")
	}
	if sawLogout {
		t.Fatal("quota check must not log out")
	}

	want := []plugin.QuotaPackage{
		{PackageType: "Sosyal Media", TotalQuotaMB: 5120, RemainingQuotaMB: 5119.99, StartDate: "01.12.2026", EndDate: "31.12.2026", RemainingTime: "22 gn 2 sa 54 dk 50 sn"},
		{PackageType: "Toplam", TotalQuotaMB: 32768, RemainingQuotaMB: 31867.57, StartDate: "01.12.2026", EndDate: "31.12.2026", RemainingTime: "22 gn 2 sa 54 dk 50 sn"},
	}
	if len(report.Packages) != len(want) {
		t.Fatalf("packages = %+v, want %+v", report.Packages, want)
	}
	for i := range want {
		if report.Packages[i] != want[i] {
			t.Fatalf("package %d = %+v, want %+v", i, report.Packages[i], want[i])
		}
	}

	// Ensure no personal fields are accidentally exposed by formatting output.
	rendered := fmt.Sprintf("%+v", report)
	for _, forbidden := range []string{"MEHMET AKİF AKKOÇ", "Last Actions", "Location"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("personal data leaked in quota output: %q", rendered)
		}
	}
}

func TestQuotaDoesNotLoginWhenQuotaAvailableWithoutServisUpdateForm(t *testing.T) {
	var sawLogin bool
	body := quotaPageFixture()
	body = strings.Replace(body, `<form id="servisUpdateForm" name="servisUpdateForm" method="post" action="/index.html">`, `<div>`, 1)
	body = strings.Replace(body, `<button id="servisUpdateForm:j_idt127" name="servisUpdateForm:j_idt127" type="submit">Oturumu Sonlandır</button>`, ``, 1)
	body = strings.Replace(body, `</form>`, `</div>`, 1)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/j_spring_security_check" {
			sawLogin = true
		}
		if r.URL.Path == "/index.html" {
			w.Write([]byte(body))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	report, err := p.Quota(context.Background(), "test-tc", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Packages) != 2 || sawLogin {
		t.Fatalf("packages=%d sawLogin=%v", len(report.Packages), sawLogin)
	}
}

func TestQuotaServisUpdateFormWithoutQuotaDoesNotLogin(t *testing.T) {
	var sawLogin bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/j_spring_security_check" {
			sawLogin = true
		}
		if r.URL.Path == "/index.html" {
			w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post"></form>`))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	p := testPortalForHost(t, server, server.Client())

	if _, err := p.Quota(context.Background(), "test-tc", "test-password"); err == nil {
		t.Fatal("expected missing quota error")
	}
	if sawLogin {
		t.Fatal("servisUpdateForm without quota must not trigger login")
	}
}

func TestParseQuotaNumberRejectsNonFiniteAndNegativeValues(t *testing.T) {
	for _, input := range []string{"NaN", "Inf", "+Inf", "-Inf", "Infinity", "+Infinity", "-Infinity", "1e9999", "-1e9999", "-1", "-0.01"} {
		if _, err := parseQuotaNumber(input); err == nil {
			t.Fatalf("parseQuotaNumber(%q) accepted invalid number", input)
		} else if strings.Contains(err.Error(), input) {
			t.Fatalf("error for %q leaks raw value: %v", input, err)
		}
	}
}

func TestParseQuotaNumber(t *testing.T) {
	cases := map[string]float64{
		"5120.0":   5120,
		"31867.57": 31867.57,
		"1,234.56": 1234.56,
		"1.234,56": 1234.56,
		"1,5":      1.5,
		" 512 MB":  512,
	}
	for input, want := range cases {
		got, err := parseQuotaNumber(input)
		if err != nil {
			t.Fatalf("parseQuotaNumber(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("parseQuotaNumber(%q) = %v, want %v", input, got, want)
		}
	}
}

// Same policy as Login (#3, #4): only 401 is a confirmed credential
// rejection; 403 is login_failed.
func TestQuotaWebLoginStatusCodes(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   ErrorCode
	}{
		{http.StatusUnauthorized, CodeInvalidCredentials},
		{http.StatusForbidden, CodeLoginFailed},
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/index.html":
				http.Redirect(w, r, "/login.html", http.StatusFound)
			case "/j_spring_security_check":
				w.WriteHeader(tc.status)
			default:
				w.WriteHeader(http.StatusOK)
			}
		}))
		p := testPortalForHost(t, server, server.Client())
		_, err := p.Quota(context.Background(), "test-tc", "test-password")
		server.Close()
		if got := CodeOf(err); got != tc.want {
			t.Errorf("status %d: code = %q, want %q", tc.status, got, tc.want)
		}
	}
}
