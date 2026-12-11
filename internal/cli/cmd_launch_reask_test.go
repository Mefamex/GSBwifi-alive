package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func rejectedStatus() plugin.Status {
	return plugin.Status{State: plugin.StateLoginFailed, LastError: string(portal.CodeInvalidCredentials)}
}

func TestCredentialReaskAsksOnRejection(t *testing.T) {
	var printed, asked int
	answer := true
	var out bytes.Buffer
	onCycle := withCredentialReask(func(plugin.Status) { printed++ }, func() bool {
		asked++
		return answer
	}, &out)

	onCycle(plugin.Status{State: plugin.StateConnected})
	if asked != 0 {
		t.Fatalf("asked on connected status")
	}
	onCycle(rejectedStatus())
	if asked != 1 || !strings.Contains(out.String(), "kaydedildi") {
		t.Fatalf("asked=%d out=%q", asked, out.String())
	}
	// New credentials rejected again: ask again.
	onCycle(rejectedStatus())
	if asked != 2 {
		t.Fatalf("asked=%d, want 2 after a second rejection", asked)
	}
	// The user gives up: do not ask on every following cycle.
	answer = false
	onCycle(rejectedStatus())
	onCycle(rejectedStatus())
	if asked != 3 {
		t.Fatalf("asked=%d, want 3 (no repeat after giving up)", asked)
	}
	// A later different outcome resets it.
	onCycle(plugin.Status{State: plugin.StateDisconnected})
	onCycle(rejectedStatus())
	if asked != 4 {
		t.Fatalf("asked=%d, want 4 after reset", asked)
	}
	if printed != 7 {
		t.Fatalf("printed=%d, want every cycle printed", printed)
	}
}

func TestCredentialReaskIgnoresOtherFailures(t *testing.T) {
	asked := 0
	onCycle := withCredentialReask(nil, func() bool { asked++; return true }, &bytes.Buffer{})
	onCycle(plugin.Status{State: plugin.StateLoginFailed, LastError: string(portal.CodeLoginFailed)})
	onCycle(plugin.Status{State: plugin.StateCaptchaRequired, LastError: string(portal.CodeCaptchaRequired)})
	if asked != 0 {
		t.Fatalf("asked=%d for non-credential failures", asked)
	}
}

func TestReaskCredentialsDoesNotPromptWhenEnvironmentOverrides(t *testing.T) {
	t.Setenv("GSBWIFI_TC_KIMLIK", "")
	t.Setenv("GSBWIFI_SIFRE", "from-env")
	var out bytes.Buffer
	if reaskCredentials(&out, &bytes.Buffer{}) {
		t.Fatal("reask saved although the environment overrides .env")
	}
	if !strings.Contains(out.String(), "ortam değişkenlerinden") {
		t.Fatalf("missing environment hint: %q", out.String())
	}
}
