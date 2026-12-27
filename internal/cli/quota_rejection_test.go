package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

const (
	rejectedOnlineText  = "Portal kayıtlı şifreyi kabul etmedi. İnternet şu an çalışıyor, ama koparsa yeniden bağlanılamayabilir. Şifrenizi değiştirdiyseniz: gsbwifi-alive settings set"
	rejectedNeutralText = "Portal kayıtlı şifreyi kabul etmedi. Bu şifreyle internete yeniden bağlanılamayabilir. Şifrenizi değiştirdiyseniz: gsbwifi-alive settings set"
	captchaText         = "Portal insan doğrulaması istiyor. Portalı tarayıcıda açıp doğrulamayı tamamlayın; düzelmezse programı yeniden başlatın"
	mainRejectedText    = "Şifre ya da TC yanlış."
)

// quotaRejectedStatus is what a running program saves after a rejected quota login.
func quotaRejectedStatus() plugin.Status {
	status := plugin.NewStatus("test")
	status.Running = true
	status.State = plugin.StateConnected
	status.LastCheckAt = time.Now().Format(time.RFC3339)
	status.Details.InternetOnline = true
	status.Details.QuotaError = "invalid_credentials"
	return status
}

// holdRunLock makes a saved running=true snapshot believable, as a live run
// would: status needs the lock to be held.
func holdRunLock(t *testing.T, stateDir string) {
	t.Helper()
	lock, err := plugin.AcquireLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Release() })
}

func TestStatusExplainsQuotaLoginError(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*plugin.Status)
		want   string
	}{
		"connected":   {func(*plugin.Status) {}, rejectedOnlineText},
		"not running": {func(s *plugin.Status) { s.Running = false }, rejectedNeutralText},
		"stale": {func(s *plugin.Status) {
			s.Running = false
			s.LastCheckAt = time.Now().Add(-time.Hour).Format(time.RFC3339)
		}, ""},
		"disconnected": {func(s *plugin.Status) {
			s.State, s.LastError, s.Details.InternetOnline = plugin.StateDisconnected, "timeout", false
		}, rejectedNeutralText},
		"main login rejected": {func(s *plugin.Status) {
			s.State, s.LastError, s.Details.InternetOnline = plugin.StateLoginFailed, "invalid_credentials", false
		}, mainRejectedText},
		"captcha":     {func(s *plugin.Status) { s.Details.QuotaError = "captcha_required" }, captchaText},
		"other error": {func(s *plugin.Status) { s.Details.QuotaError = "timeout" }, ""},
		"no error":    {func(s *plugin.Status) { s.Details.QuotaError = "" }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			isolateEnvironment(t)
			paths, err := resolvePaths("")
			if err != nil {
				t.Fatal(err)
			}
			status := quotaRejectedStatus()
			tc.change(&status)
			holdRunLock(t, paths.StateDir)
			if err := plugin.WriteStatus(paths.StateDir, status); err != nil {
				t.Fatal(err)
			}
			code, out, errOut := runCLI("status")
			if code != exitOK || errOut != "" {
				t.Fatalf("exit=%d err=%q", code, errOut)
			}
			for _, text := range []string{rejectedOnlineText, rejectedNeutralText, captchaText, mainRejectedText} {
				want := 0
				if text == tc.want {
					want = 1
				}
				if got := strings.Count(out, text); got != want {
					t.Errorf("%q printed %d times, want %d:\n%s", text, got, want, out)
				}
			}
			if status.Details.QuotaError != "" && !strings.Contains(out, "kota hata      "+status.Details.QuotaError) {
				t.Errorf("the error code row is missing:\n%s", out)
			}
			if _, out, _ = runCLI("status", "--json"); strings.Contains(out, "Portal") {
				t.Errorf("JSON carries the human text:\n%s", out)
			}
		})
	}
}

func TestCheckExplainsQuotaLoginError(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*checkReport)
		want   string
	}{
		"online":         {func(*checkReport) {}, rejectedOnlineText},
		"offline":        {func(r *checkReport) { r.InternetOnline = false }, rejectedNeutralText},
		"logged out now": {func(r *checkReport) { r.TestLogout = "ok" }, rejectedNeutralText},
		"login accepted": {func(r *checkReport) { r.TestLogin = "ok" }, ""},
		"captcha":        {func(r *checkReport) { r.QuotaError = "captcha_required" }, captchaText},
		"timeout":        {func(r *checkReport) { r.QuotaError = "timeout" }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			report := newCheckReport(config.Defaults())
			report.InternetOnline = true
			report.QuotaError = "invalid_credentials"
			tc.change(report)
			var out bytes.Buffer
			printCheck(&out, report)
			_, after, found := strings.Cut(out.String(), "kota hata      "+report.QuotaError+"\n")
			if !found || strings.TrimSuffix(after, "\n") != tc.want {
				t.Fatalf("text after the error row = %q, want %q", after, tc.want)
			}
		})
	}
}

// A password saved after the last check was not tried yet, so nothing may say
// that the portal refused it.
func TestQuotaErrorTextHiddenForUntriedCredentials(t *testing.T) {
	now := time.Now()
	for name, tc := range map[string]struct {
		running  bool
		checked  time.Duration
		envSaved time.Duration
		want     bool
	}{
		"stopped, old password":           {false, -time.Minute, -time.Hour, true},
		"stopped, new password":           {false, -time.Minute, -10 * time.Second, false},
		"stopped, stale":                  {false, -time.Hour, -2 * time.Hour, false},
		"running, old password":           {true, -time.Hour, -2 * time.Hour, true},
		"running, new password not tried": {true, -time.Minute, -10 * time.Second, false},
	} {
		t.Run(name, func(t *testing.T) {
			isolateEnvironment(t)
			paths, err := resolvePaths("")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(paths.EnvFile, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(paths.EnvFile, now.Add(tc.envSaved), now.Add(tc.envSaved)); err != nil {
				t.Fatal(err)
			}
			status := quotaRejectedStatus()
			status.Running = tc.running
			status.LastCheckAt = now.Add(tc.checked).Format(time.RFC3339)
			holdRunLock(t, paths.StateDir)
			if err := plugin.WriteStatus(paths.StateDir, status); err != nil {
				t.Fatal(err)
			}

			_, statusOut, _ := runCLI("status")
			cfg := config.Defaults()
			cfg.Paths = paths
			report := newCheckReport(cfg)
			checkSavedQuota(cfg, report, now)
			var checkOut bytes.Buffer
			printCheck(&checkOut, report)
			for command, out := range map[string]string{"status": statusOut, "check": checkOut.String()} {
				if !strings.Contains(out, "kota hata      invalid_credentials") {
					t.Errorf("%s: the error row is missing:\n%s", command, out)
				}
				if got := strings.Contains(out, "Portal kayıtlı"); got != tc.want {
					t.Errorf("%s: text shown = %v, want %v:\n%s", command, got, tc.want, out)
				}
			}
		})
	}
}

func TestQuotaCommandExplainsRejection(t *testing.T) {
	isolateEnvironment(t)
	hits := stubPortal(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.html":
			http.Redirect(w, r, "/login.html", http.StatusFound)
		case "/j_spring_security_check":
			w.WriteHeader(http.StatusUnauthorized)
		}
	})
	t.Setenv("GSBWIFI_TC_KIMLIK", validTestTC())
	t.Setenv("GSBWIFI_SIFRE", "secret")
	configPath := emptyConfig(t)

	code, out, errOut := runCLI("quota", "--config", configPath)
	if code != exitError || out != "" || *hits == 0 {
		t.Fatalf("exit=%d out=%q hits=%d", code, out, *hits)
	}
	if !strings.Contains(errOut, "kota okunamadı: invalid_credentials") || !strings.HasSuffix(errOut, "\n"+rejectedNeutralText+"\n") {
		t.Fatalf("stderr = %q", errOut)
	}

	code, out, errOut = runCLI("quota", "--json", "--config", configPath)
	if code != exitError || out != "" || strings.Contains(errOut, "Portal kayıtlı") {
		t.Fatalf("--json changed: exit=%d out=%q err=%q", code, out, errOut)
	}
}

func TestRejectionNoticeRepeatsDaily(t *testing.T) {
	start := time.Date(2026, 12, 23, 9, 0, 0, 0, time.Local)
	var buf bytes.Buffer
	notice := newRejectionNotice(&buf)
	printed := func(status plugin.Status, at time.Duration) string {
		buf.Reset()
		notice(status, start.Add(at))
		return buf.String()
	}
	status := quotaRejectedStatus()
	status.Details.Rejection = 1

	if got := printed(status, 0); got != "09:00:00  "+rejectedOnlineText+"\n" {
		t.Fatalf("first notice = %q", got)
	}
	for at := time.Minute; at < 24*time.Hour; at += time.Minute {
		flapping := status
		if at%time.Hour == 0 { // a read without login worked or timed out
			flapping.Details.QuotaError = ""
		}
		if got := printed(flapping, at); got != "" {
			t.Fatalf("repeated after %v: %q", at, got)
		}
	}
	if got := printed(status, 24*time.Hour); !strings.Contains(got, rejectedOnlineText) {
		t.Fatalf("not repeated after 24 h: %q", got)
	}

	// Another password was saved and rejected within one check.
	status.Details.Rejection = 2
	if got := printed(status, 25*time.Hour); !strings.Contains(got, rejectedOnlineText) {
		t.Fatalf("a new rejection was not shown: %q", got)
	}
	cleared := status
	cleared.Details.Rejection, cleared.Details.QuotaError = 0, ""
	if got := printed(cleared, 50*time.Hour); got != "" {
		t.Fatalf("notice without a rejection: %q", got)
	}
	status.Details.Rejection = 3
	if got := printed(status, 50*time.Hour+time.Minute); !strings.Contains(got, rejectedOnlineText) {
		t.Fatalf("a returning rejection was not shown: %q", got)
	}
}

func TestRejectionNoticeFollowsState(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.Local)
	var buf bytes.Buffer
	notice := newRejectionNotice(&buf)

	status := quotaRejectedStatus()
	status.Details.Rejection = 1
	status.State, status.LastError, status.Details.InternetOnline = plugin.StateLoginFailed, "invalid_credentials", false
	notice(status, now)
	if buf.Len() != 0 {
		t.Fatalf("the cycle line already explains a rejected main login: %q", buf.String())
	}
	status.State, status.LastError = plugin.StateDisconnected, "timeout"
	notice(status, now.Add(time.Minute))
	if !strings.Contains(buf.String(), rejectedNeutralText) {
		t.Fatalf("offline notice = %q", buf.String())
	}

	// An error saved by an earlier run says nothing about this one yet.
	buf.Reset()
	newRejectionNotice(&buf)(quotaRejectedStatus(), now)
	if buf.Len() != 0 {
		t.Fatalf("notice for an old error: %q", buf.String())
	}
}

func TestRejectionStaysOutOfJSON(t *testing.T) {
	with, without := quotaRejectedStatus(), quotaRejectedStatus()
	with.Details.Rejection = 7
	a, errA := json.Marshal(with)
	b, errB := json.Marshal(without)
	if errA != nil || errB != nil || !bytes.Equal(a, b) {
		t.Fatalf("JSON differs:\n%s\n%s", a, b)
	}
}
