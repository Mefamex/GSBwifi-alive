package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// stubPortal points the CLI at a local TLS server and returns its address.
func stubPortal(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	host := server.Listener.Addr().String()
	original := newPortalClient
	newPortalClient = func(portal.Config) (*portal.Portal, error) {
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
	return host
}

func emptyConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestQuotaWithoutCredentialsFailsBeforeAnyRequest(t *testing.T) {
	isolateEnvironment(t)
	hits := 0
	stubPortal(t, func(http.ResponseWriter, *http.Request) { hits++ })

	code, out, errOut := runCLI("quota", "--config", emptyConfig(t))
	if code != exitError || out != "" || errOut == "" {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
	if hits != 0 {
		t.Fatalf("portal was contacted %d times without credentials", hits)
	}
}

func TestQuotaPortalFailureReportsCode(t *testing.T) {
	isolateEnvironment(t)
	stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")

	code, out, errOut := runCLI("quota", "--config", emptyConfig(t))
	if code != exitError || out != "" {
		t.Fatalf("exit=%d out=%q", code, out)
	}
	if !strings.Contains(errOut, "kota okunamadı: ") {
		t.Fatalf("stderr = %q", errOut)
	}
	if strings.Contains(errOut, "secret") {
		t.Fatalf("password leaked: %q", errOut)
	}
}

func TestLogoutPortalFailureReportsCodeAndExitsWithError(t *testing.T) {
	isolateEnvironment(t)
	stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")

	code, out, errOut := runCLI("logout", "--config", emptyConfig(t))
	if code != exitError {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(errOut, "çıkış başarısız: ") || strings.Contains(out, "çıkış isteği gönderildi") {
		t.Fatalf("out=%q err=%q", out, errOut)
	}
}

func TestLogoutWithoutCredentialsDoesNotContactPortal(t *testing.T) {
	isolateEnvironment(t)
	hits := 0
	stubPortal(t, func(http.ResponseWriter, *http.Request) { hits++ })
	code, _, _ := runCLI("logout", "--config", emptyConfig(t))
	if code == exitOK || hits != 0 {
		t.Fatalf("exit=%d hits=%d", code, hits)
	}
}
