package daemon

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// Integrators read state.json through `status --json`; it must never carry the
// credentials, whether the login succeeds or is rejected.
func TestStateFileNeverCarriesCredentials(t *testing.T) {
	const tc, password = "99999999999", "sentinel-password-value"
	for name, loginErr := range map[string]error{
		"login accepted": nil,
		"login rejected": &portal.Error{Code: portal.CodeInvalidCredentials},
	} {
		t.Run(name, func(t *testing.T) {
			fake := &fakePortal{
				results:  []portal.CheckResult{{Status: portal.StatusPortalLoginNeeded}},
				loginErr: loginErr,
			}
			runner, paths := newTestDaemon(t, fake, nil, "")
			runner.cfg.Credentials = config.Credentials{TCKimlik: tc, Sifre: password}

			assertClean := func() {
				data, err := os.ReadFile(plugin.StatusPath(paths.StateDir))
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(data), tc) || strings.Contains(string(data), password) {
					t.Fatalf("state file carries credentials:\n%s", data)
				}
			}
			runner.onLoginStart = assertClean // the login_in_progress write

			runner.Once(context.Background())
			if fake.loginCall.Load() != 1 {
				t.Fatalf("expected one login attempt, got %d", fake.loginCall.Load())
			}
			assertClean()
		})
	}
}
