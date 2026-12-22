package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func TestQuotaCommandJSONAndRegistration(t *testing.T) {
	isolateEnvironment(t)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/index.html" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Write([]byte(`<form id="servisUpdateForm" name="servisUpdateForm" action="/index.html" method="post">
<input type="hidden" name="javax.faces.ViewState" value="view-state" />
<table><tr><td>Paket Tipi:</td><td>Sosyal Media</td></tr>
<tr><td>Toplam Kota (MB):</td><td>5120.0</td></tr>
<tr><td>Toplam Kalan Kota (MB):</td><td>5119.99</td></tr>
<tr><td>Başlangıç Tarihi:</td><td>01.12.2026</td></tr>
<tr><td>Sona Erme Tarihi:</td><td>31.12.2026</td></tr>
<tr><td>Kalan Kota Zamanı:</td><td>22 gn 2 sa 54 dk 50 sn</td></tr></table></form>`))
	}))
	defer server.Close()

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GSBWIFI_CONFIG", configPath)
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")
	host := server.Listener.Addr().String()
	t.Setenv("GSBWIFI_LOGIN_URL", "https://"+host+"/j_spring_security_check")
	t.Setenv("GSBWIFI_LOGOUT_URL", "https://"+host+"/logout")
	t.Setenv("GSBWIFI_TEST_URL", "https://"+host+"/test")

	original := newPortalClient
	newPortalClient = func(portal.Config) (*portal.Portal, error) {
		cfg := portal.Config{
			LoginURL:      "https://" + host + "/j_spring_security_check",
			LogoutURL:     "https://" + host + "/logout",
			TestURL:       "https://" + host + "/test",
			UsernameField: "j_username",
			PasswordField: "j_password",
			SuccessText:   "giriş başarılı",
		}
		return portal.NewWithClient(cfg, server.Client())
	}
	t.Cleanup(func() { newPortalClient = original })

	var stdout, stderr bytes.Buffer
	if code := run([]string{"quota", "--json", "--config", configPath}, &stdout, &stderr); code != exitOK {
		t.Fatalf("run quota exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	var report plugin.QuotaReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout.String(), err)
	}
	if len(report.Packages) != 1 || report.Packages[0].PackageType != "Sosyal Media" || report.Packages[0].TotalQuotaMB != 5120 || report.Packages[0].RemainingQuotaMB != 5119.99 || report.Packages[0].RemainingTime != "22 gn 2 sa 54 dk 50 sn" {
		t.Fatalf("unexpected quota report: %+v", report)
	}
	if strings.Contains(stdout.String(), "MEHMET AKİF AKKOÇ") || strings.Contains(stdout.String(), "Last Actions") {
		t.Fatalf("personal data leaked: %s", stdout.String())
	}
}

func TestPrintQuotaHuman(t *testing.T) {
	var out bytes.Buffer
	printQuota(&out, plugin.QuotaReport{Packages: []plugin.QuotaPackage{{
		PackageType:      "Toplam",
		TotalQuotaMB:     32768,
		RemainingQuotaMB: 31867.57,
		StartDate:        "01.12.2026",
		EndDate:          "31.12.2026",
		RemainingTime:    "22 gn 2 sa 54 dk 50 sn",
	}}})
	text := out.String()
	for _, want := range []string{"Toplam", "32768.00", "31867.57", "MB", "01.12.2026", "31.12.2026", "22 gn 2 sa 54 dk 50 sn"} {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
}

func TestQuotaCommandShowsSafeReasonOnUnrecognizedPage(t *testing.T) {
	isolateEnvironment(t)
	hits := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`<html><body>page-secret-marker</body></html>`))
	}))
	defer server.Close()

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GSBWIFI_CONFIG", configPath)
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")
	host := server.Listener.Addr().String()
	if !strings.HasPrefix(host, "127.0.0.1:") {
		t.Fatalf("stub must be on loopback, got %s", host)
	}
	t.Setenv("GSBWIFI_LOGIN_URL", "https://"+host+"/j_spring_security_check")
	t.Setenv("GSBWIFI_LOGOUT_URL", "https://"+host+"/logout")
	t.Setenv("GSBWIFI_TEST_URL", "https://"+host+"/test")

	original := newPortalClient
	used := false
	newPortalClient = func(portal.Config) (*portal.Portal, error) {
		used = true
		return portal.NewWithClient(portal.Config{
			LoginURL:      "https://" + host + "/j_spring_security_check",
			LogoutURL:     "https://" + host + "/logout",
			TestURL:       "https://" + host + "/test",
			UsernameField: "j_username",
			PasswordField: "j_password",
			SuccessText:   "giriş başarılı",
		}, server.Client())
	}
	t.Cleanup(func() { newPortalClient = original })

	var stdout, stderr bytes.Buffer
	if code := run([]string{"quota", "--config", configPath}, &stdout, &stderr); code == exitOK {
		t.Fatal("unrecognized page must fail")
	}
	if !used || hits == 0 {
		t.Fatalf("stub not used: used=%v hits=%d", used, hits)
	}
	out := stderr.String()
	if !strings.Contains(out, "http_error") || !strings.Contains(out, "quota_page_unrecognized") {
		t.Fatalf("stderr = %q", out)
	}
	if strings.Contains(out, "page-secret-marker") {
		t.Fatal("page content leaked")
	}
}
