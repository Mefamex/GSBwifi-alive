package daemon

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// loginQuotaPortal counts credential sends (fakeQuotaPortal.calls) apart from
// reads that send nothing.
type loginQuotaPortal struct {
	*fakeQuotaPortal
	passive  int
	readable bool // the quota page opens without a login
	readErr  error
}

func (p *loginQuotaPortal) QuotaWithoutLogin(context.Context) (plugin.QuotaReport, string, error) {
	p.passive++
	if p.readErr != nil {
		return plugin.QuotaReport{}, "", p.readErr
	}
	if !p.readable {
		return plugin.QuotaReport{}, "", &portal.Error{Code: portal.CodeLoginFailed, Err: portal.ErrLoginRequired}
	}
	return p.report, portal.WebSessionNone, nil
}

func newLoginQuotaPortal(quotaErr portal.ErrorCode) *loginQuotaPortal {
	p := &loginQuotaPortal{fakeQuotaPortal: &fakeQuotaPortal{
		fakePortal: &fakePortal{},
		report:     plugin.QuotaReport{Packages: []plugin.QuotaPackage{{PackageType: "Toplam", TotalQuotaMB: 10, RemainingQuotaMB: 5}}},
	}}
	if quotaErr != "" {
		p.err = &portal.Error{Code: quotaErr}
	}
	return p
}

// quotaCycles runs n connected cycles, each one quota gap apart, and checks
// that the quota path never disturbs the reported connection.
func quotaCycles(t *testing.T, d *Daemon, now *time.Time, n int) plugin.Status {
	t.Helper()
	var status plugin.Status
	for range n {
		*now = now.Add(plugin.QuotaRefreshMin)
		status = d.Cycle(context.Background())
		if status.State != plugin.StateConnected || !status.Details.InternetOnline || status.LastError != "" {
			t.Fatalf("connected state lost: %+v", status)
		}
	}
	return status
}

func setReload(d *Daemon, password logx.Secret) {
	d.reload = func() (*config.Config, error) {
		cfg := *d.cfg
		cfg.Credentials.Sifre = password
		return &cfg, nil
	}
}

func TestQuotaRejectionStopsQuotaLogins(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	p := newLoginQuotaPortal(portal.CodeInvalidCredentials)
	d := newQuotaTestDaemon(t, p, &now)
	var buf bytes.Buffer
	d.log = slog.New(slog.NewJSONHandler(&buf, nil))
	setReload(d, "secret")

	status := quotaCycles(t, d, &now, 6)
	if p.calls != 1 {
		t.Fatalf("credential sends = %d, want 1 after a rejection", p.calls)
	}
	if status.Details.QuotaError != string(portal.CodeInvalidCredentials) || !status.Details.QuotaStale {
		t.Fatalf("quota status = %+v", status.Details)
	}
	if got := strings.Count(buf.String(), `"level":"WARN"`); got != 2 {
		t.Fatalf("warnings = %d, want the failure and one stop notice: %s", got, buf.String())
	}
	if got := d.nextDelay(status.State); got != d.cfg.CheckInterval {
		t.Fatalf("next delay = %v, want the normal interval", got)
	}

	// A network failure while suspended is reported, not taken for a new stop.
	p.readErr = &portal.Error{Code: portal.CodeTimeout}
	status = quotaCycles(t, d, &now, 1)
	if status.Details.QuotaError != string(portal.CodeTimeout) || strings.Count(buf.String(), "durduruldu") != 1 || !strings.Contains(buf.String(), "yeniden başlatmak") || !strings.Contains(buf.String(), "settings set") {
		t.Fatalf("quota error = %q, log = %s", status.Details.QuotaError, buf.String())
	}

	// New credentials are used on the next check, without waiting for the gap.
	setReload(d, "corrected")
	p.err = nil
	now = now.Add(time.Minute)
	status = d.Cycle(context.Background())
	if p.calls != 2 || p.sifre != "corrected" {
		t.Fatalf("sends = %d, new password used = %v", p.calls, p.sifre == "corrected")
	}
	if status.Details.QuotaError != "" || status.Details.QuotaStale {
		t.Fatalf("quota not restored: %+v", status.Details)
	}
	quotaCycles(t, d, &now, 2)
	if p.calls != 4 {
		t.Fatalf("sends = %d, want normal refreshes again", p.calls)
	}
}

func TestQuotaChangedButWrongCredentialsAreSentOnce(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	p := newLoginQuotaPortal(portal.CodeInvalidCredentials)
	d := newQuotaTestDaemon(t, p, &now)
	setReload(d, "secret")
	quotaCycles(t, d, &now, 3)
	setReload(d, "also-wrong")
	quotaCycles(t, d, &now, 4)
	if p.calls != 2 {
		t.Fatalf("credential sends = %d, want one per credential set", p.calls)
	}
}

// The run window shows a rejection once a day but a new one at once, so the
// number changes only when the suspension was lifted in between.
func TestRejectionNumber(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	p := newLoginQuotaPortal("")
	d := newQuotaTestDaemon(t, p, &now)
	setReload(d, "secret")
	if got := quotaCycles(t, d, &now, 1).Details.Rejection; got != 0 {
		t.Fatalf("rejection = %d before any rejection", got)
	}
	p.err = &portal.Error{Code: portal.CodeInvalidCredentials}
	first := quotaCycles(t, d, &now, 1).Details.Rejection
	p.readable = true // the page opens without a login; the password is still refused
	if again := quotaCycles(t, d, &now, 2).Details; first == 0 || again.Rejection != first || again.QuotaError != "" {
		t.Fatalf("rejection = %d then %+v", first, again)
	}
	setReload(d, "also-wrong")
	second := quotaCycles(t, d, &now, 1).Details.Rejection
	if second == 0 || second == first {
		t.Fatalf("rejection = %d then %d, want a new number", first, second)
	}
	setReload(d, "corrected")
	p.err = nil
	if got := quotaCycles(t, d, &now, 1).Details.Rejection; got != 0 {
		t.Fatalf("rejection = %d after accepted credentials", got)
	}
}

// A verified portal login disproves a saved quota rejection at once, also when
// the next quota refresh is not due yet.
func TestVerifiedLoginClearsQuotaLoginError(t *testing.T) {
	for _, tc := range []struct {
		code      portal.ErrorCode
		wantError string
		packages  bool
		wantStale bool
	}{
		{portal.CodeInvalidCredentials, "", true, false},
		{portal.CodeInvalidCredentials, "", false, true}, // never read: still stale
		{portal.CodeCaptchaRequired, "", true, false},
		{portal.CodeTimeout, "timeout", true, true},
	} {
		now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
		p := newLoginQuotaPortal("")
		d := newQuotaTestDaemon(t, p, &now)
		setReload(d, "secret")
		if tc.packages {
			quotaCycles(t, d, &now, 1)
		}
		p.err = &portal.Error{Code: tc.code}
		if got := quotaCycles(t, d, &now, 1).Details; got.QuotaError != string(tc.code) || !got.QuotaStale {
			t.Fatalf("%s: before the login: %+v", tc.code, got)
		}
		sends := p.calls
		p.results = append(make([]portal.CheckResult, p.checkCall.Load()), portal.CheckResult{Status: portal.StatusPortalLoginNeeded})
		now = now.Add(time.Minute)
		status := d.Cycle(context.Background())
		if p.loginCall.Load() != 1 || status.State != plugin.StateConnected || p.calls != sends {
			t.Fatalf("%s: logins = %d, sends = %d, state = %s", tc.code, p.loginCall.Load(), p.calls, status.State)
		}
		if got := status.Details; got.QuotaError != tc.wantError || got.Rejection != 0 || got.QuotaStale != tc.wantStale {
			t.Fatalf("%s: after the login: %+v", tc.code, got)
		}
	}
}

func TestQuotaReadsWithoutLoginWhileSuspended(t *testing.T) {
	for name, suspend := range map[string]func(*Daemon){
		"rejected":       func(d *Daemon) { d.rejected = true },
		"captcha":        func(d *Daemon) { d.captchaStreak = captchaStopAfter },
		"quota_rejected": func(d *Daemon) { d.quotaRejected = true },
		"quota_captcha":  func(d *Daemon) { d.quotaCaptchaStreak = captchaStopAfter },
	} {
		t.Run(name, func(t *testing.T) {
			now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
			p := newLoginQuotaPortal("")
			p.readable = true
			d := newQuotaTestDaemon(t, p, &now)
			suspend(d)

			status := quotaCycles(t, d, &now, 3)
			if p.calls != 0 || p.passive != 3 {
				t.Fatalf("sends = %d, reads without login = %d, want 0 and 3", p.calls, p.passive)
			}
			if status.Details.QuotaError != "" || status.Details.QuotaStale {
				t.Fatalf("quota status = %+v", status.Details)
			}

			p.readable = false
			status = quotaCycles(t, d, &now, 3)
			want := string(portal.CodeInvalidCredentials)
			if strings.Contains(name, "captcha") {
				want = string(portal.CodeCaptchaRequired)
			}
			if p.calls != 0 || status.Details.QuotaError != want || len(status.Details.QuotaPackages) != 1 {
				t.Fatalf("sends = %d, quota status = %+v", p.calls, status.Details)
			}
		})
	}
}

// A provider that cannot read without a login is not called at all.
func TestQuotaPlainProviderSkippedWhileSuspended(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	p := newLoginQuotaPortal("").fakeQuotaPortal
	d := newQuotaTestDaemon(t, p, &now)
	d.rejected = true
	quotaCycles(t, d, &now, 3)
	if p.calls != 0 {
		t.Fatalf("credential sends = %d, want 0", p.calls)
	}
}

func TestQuotaCaptchaStopsAfterThreeInARow(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	p := newLoginQuotaPortal(portal.CodeCaptchaRequired)
	d := newQuotaTestDaemon(t, p, &now)
	var buf bytes.Buffer
	d.log = slog.New(slog.NewJSONHandler(&buf, nil))
	setReload(d, "secret")

	quotaCycles(t, d, &now, 2)
	p.err = nil // an accepted login ends the streak
	quotaCycles(t, d, &now, 1)
	p.err = &portal.Error{Code: portal.CodeCaptchaRequired}
	status := quotaCycles(t, d, &now, 6)
	if want := 3 + captchaStopAfter; p.calls != want {
		t.Fatalf("credential sends = %d, want %d", p.calls, want)
	}
	if status.Details.QuotaError != string(portal.CodeCaptchaRequired) {
		t.Fatalf("quota error = %q", status.Details.QuotaError)
	}
	if strings.Count(buf.String(), "tarayıcıda") != 1 || strings.Contains(buf.String(), "settings set") {
		t.Fatalf("the CAPTCHA notice must point to the browser: %s", buf.String())
	}
	if got := d.nextDelay(status.State); got != d.cfg.CheckInterval {
		t.Fatalf("next delay = %v, want the normal interval", got)
	}

	setReload(d, "corrected")
	quotaCycles(t, d, &now, 1)
	if want := 4 + captchaStopAfter; p.calls != want {
		t.Fatalf("credential sends = %d, want %d after a change", p.calls, want)
	}
}

// A quota rejection leaves the captive-portal login one attempt: a rejection
// there stops everything, an accepted login proves the credentials.
func TestQuotaRejectionLeavesOnePortalLogin(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
		p := newLoginQuotaPortal(portal.CodeInvalidCredentials)
		d := newQuotaTestDaemon(t, p, &now)
		setReload(d, "secret")
		quotaCycles(t, d, &now, 3)

		needed := portal.CheckResult{Status: portal.StatusPortalLoginNeeded}
		if accepted {
			p.results = append(make([]portal.CheckResult, p.checkCall.Load()), needed)
			p.err = nil
		} else {
			p.constant = &needed
			p.loginErr = &portal.Error{Code: portal.CodeInvalidCredentials}
		}
		var status plugin.Status
		for range 4 {
			now = now.Add(plugin.QuotaRefreshMin)
			status = d.Cycle(context.Background())
		}
		if got := p.loginCall.Load(); got != 1 {
			t.Fatalf("accepted=%v: portal logins = %d, want 1", accepted, got)
		}
		if accepted {
			if status.State != plugin.StateConnected || p.calls != 5 || status.Details.QuotaError != "" {
				t.Fatalf("quota not resumed: sends = %d, status = %+v", p.calls, status)
			}
			continue
		}
		if p.calls != 1 || status.State != plugin.StateLoginFailed {
			t.Fatalf("quota sends = %d, state = %s", p.calls, status.State)
		}
		p.constant = nil // the user opened the internet in a browser
		quotaCycles(t, d, &now, 3)
		if p.calls != 1 {
			t.Fatalf("quota sends = %d, want none after the portal rejection", p.calls)
		}
	}
}

// An edited .env must not clear the suspension while the new credentials
// cannot be loaded: the old, rejected password would be sent again.
func TestFailedReloadKeepsLoginSuspended(t *testing.T) {
	for name, reload := range map[string]func() (*config.Config, error){
		"broken config":  func() (*config.Config, error) { return nil, errors.New("invalid yaml") },
		"no credentials": func() (*config.Config, error) { return config.Defaults(), nil },
	} {
		for _, online := range []bool{true, false} {
			now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
			p := newLoginQuotaPortal(portal.CodeInvalidCredentials)
			p.loginErr = p.err
			if !online {
				p.constant = &portal.CheckResult{Status: portal.StatusPortalLoginNeeded}
			}
			d := newQuotaTestDaemon(t, p, &now)
			sends := func() int { return p.calls + int(p.loginCall.Load()) }
			cycles := func(n int) {
				for range n {
					now = now.Add(plugin.QuotaRefreshMin)
					d.Cycle(context.Background())
				}
			}
			cycles(1)
			d.reload = reload
			var buf bytes.Buffer
			d.log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			notes := func() int { return strings.Count(buf.String(), "config_reload_failed") }
			cycles(2)
			if notes() != 0 {
				t.Fatalf("%s: %d notes without a change", name, notes())
			}
			if err := os.MkdirAll(d.cfg.Paths.ConfigDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(d.cfg.Paths.EnvFile, []byte("GSBWIFI_SIFRE=corrected\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cycles(3)
			if sends() != 1 {
				t.Fatalf("%s, online=%v: sends = %d, want 1", name, online, sends())
			}
			if notes() != 1 {
				t.Fatalf("%s: %d notes for one change, want 1", name, notes())
			}
			later := time.Now().Add(time.Hour)
			if err := os.Chtimes(d.cfg.Paths.EnvFile, later, later); err != nil {
				t.Fatal(err)
			}
			cycles(2)
			if notes() != 2 || sends() != 1 {
				t.Fatalf("%s: notes = %d, sends = %d after a second change", name, notes(), sends())
			}
			setReload(d, "corrected")
			cycles(1)
			if sends() != 2 {
				t.Fatalf("%s, online=%v: sends = %d, want 2 once loaded", name, online, sends())
			}
		}
	}
}
