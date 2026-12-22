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
func stubPortal(t *testing.T, handler http.HandlerFunc) *int {
	t.Helper()
	hits := new(int)
	counted := func(w http.ResponseWriter, r *http.Request) {
		*hits++
		handler(w, r)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(counted))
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
	return hits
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
	hits := stubPortal(t, func(http.ResponseWriter, *http.Request) {})

	code, out, errOut := runCLI("quota", "--config", emptyConfig(t))
	if code != exitError || out != "" || errOut == "" {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
	if *hits != 0 {
		t.Fatalf("portal was contacted %d times without credentials", *hits)
	}
}

func TestQuotaPortalFailureReportsCode(t *testing.T) {
	isolateEnvironment(t)
	hits := stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")

	code, out, errOut := runCLI("quota", "--config", emptyConfig(t))
	if code != exitError || out != "" {
		t.Fatalf("exit=%d out=%q", code, out)
	}
	if *hits == 0 {
		t.Fatal("the stub portal was never contacted")
	}
	if !strings.Contains(errOut, "kota okunamadı: http_error") {
		t.Fatalf("stderr = %q", errOut)
	}
	if strings.Contains(errOut, "secret") {
		t.Fatalf("password leaked: %q", errOut)
	}
}

func TestLogoutPortalFailureReportsCodeAndExitsWithError(t *testing.T) {
	isolateEnvironment(t)
	hits := stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")

	code, out, errOut := runCLI("logout", "--config", emptyConfig(t))
	if code != exitError {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
	if *hits == 0 {
		t.Fatal("the stub portal was never contacted")
	}
	if !strings.Contains(errOut, "çıkış başarısız: http_error") || strings.Contains(out, "çıkış isteği gönderildi") {
		t.Fatalf("out=%q err=%q", out, errOut)
	}
}

func TestLogoutWithoutCredentialsDoesNotContactPortal(t *testing.T) {
	isolateEnvironment(t)
	hits := stubPortal(t, func(http.ResponseWriter, *http.Request) {})
	code, _, _ := runCLI("logout", "--config", emptyConfig(t))
	if code == exitOK || *hits != 0 {
		t.Fatalf("exit=%d hits=%d", code, *hits)
	}
}
