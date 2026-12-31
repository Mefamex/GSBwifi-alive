package daemon

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func verifyTestConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg := config.Defaults()
	cfg.Paths.StateDir = t.TempDir()
	cfg.Credentials.TCKimlik = "test-user"
	cfg.Credentials.Sifre = "secret"
	return cfg
}

type scriptedVerifyPortal struct {
	checks []struct {
		res portal.CheckResult
		err error
	}
	checkCalls   int
	loginCalls   int
	redirectPath string
}

func (s *scriptedVerifyPortal) LastLoginRedirectPath() string { return s.redirectPath }

func (s *scriptedVerifyPortal) CheckInternet(_ context.Context) (portal.CheckResult, error) {
	idx := s.checkCalls
	s.checkCalls++
	if idx < len(s.checks) {
		return s.checks[idx].res, s.checks[idx].err
	}
	return portal.CheckResult{Status: portal.StatusDisconnected}, &portal.Error{Code: portal.CodeTimeout, Err: errors.New("timeout")}
}

func (s *scriptedVerifyPortal) Login(_ context.Context, _, _ string) error {
	s.loginCalls++
	return nil
}

func TestVerifyRetriesAfterInitialTimeout(t *testing.T) {
	p := &scriptedVerifyPortal{
		checks: []struct {
			res portal.CheckResult
			err error
		}{
			// Initial probe detects captive portal.
			{res: portal.CheckResult{Status: portal.StatusPortalLoginNeeded}},
			// First post-login verify times out while portal opens NAT.
			{res: portal.CheckResult{Status: portal.StatusDisconnected}, err: &portal.Error{Code: portal.CodeTimeout, Err: errors.New("timeout")}},
			// Second post-login verify succeeds.
			{res: portal.CheckResult{Status: portal.StatusConnected}},
		},
	}

	d, err := New(Options{
		Config:               verifyTestConfig(t),
		Portal:               p,
		Version:              "test",
		VerifyRetries:        3,
		VerifyDelay:          time.Millisecond,
		VerifyAttemptTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	st := d.Cycle(context.Background())
	if st.State != plugin.StateConnected {
		t.Fatalf("State = %q, want %q (error=%q)", st.State, plugin.StateConnected, st.LastError)
	}
	if !st.Details.InternetOnline {
		t.Fatal("InternetOnline = false, want true")
	}
	if st.Details.LastLoginAt == "" {
		t.Fatal("LastLoginAt should be recorded after retry succeeds")
	}
	if p.loginCalls != 1 || p.checkCalls != 3 {
		t.Fatalf("calls: login=%d check=%d, want 1 and 3", p.loginCalls, p.checkCalls)
	}
}

func TestVerifyFailsAfterExhaustingRetries(t *testing.T) {
	timeoutErr := &portal.Error{Code: portal.CodeTimeout, Err: errors.New("timeout")}
	p := &scriptedVerifyPortal{
		checks: []struct {
			res portal.CheckResult
			err error
		}{
			{res: portal.CheckResult{Status: portal.StatusPortalLoginNeeded}},
			{res: portal.CheckResult{Status: portal.StatusDisconnected}, err: timeoutErr},
			{res: portal.CheckResult{Status: portal.StatusDisconnected}, err: timeoutErr},
			{res: portal.CheckResult{Status: portal.StatusDisconnected}, err: timeoutErr},
		},
	}

	d, err := New(Options{
		Config:               verifyTestConfig(t),
		Portal:               p,
		Version:              "test",
		VerifyRetries:        3,
		VerifyDelay:          time.Millisecond,
		VerifyAttemptTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	st := d.Cycle(context.Background())
	if st.State != plugin.StateLoginFailed {
		t.Fatalf("State = %q, want %q", st.State, plugin.StateLoginFailed)
	}
	if p.checkCalls != 4 {
		t.Fatalf("checkCalls = %d, want 4 (1 probe + 3 verify)", p.checkCalls)
	}
}

func TestVerifyLogsRedirectAndLocationPathWithoutSecrets(t *testing.T) {
	p := &scriptedVerifyPortal{
		redirectPath: "/index.html?token=secret-redirect#top",
		checks: []struct {
			res portal.CheckResult
			err error
		}{
			{res: portal.CheckResult{Status: portal.StatusPortalLoginNeeded}},
			{res: portal.CheckResult{Status: portal.StatusPortalLoginNeeded, Location: "https://user:pass@wifi.gsb.gov.tr/login/page?session=secret-query#frag"}},
		},
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	d, err := New(Options{
		Config:        verifyTestConfig(t),
		Portal:        p,
		Logger:        logger,
		Version:       "test",
		VerifyRetries: 1,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	st := d.Cycle(context.Background())
	if st.State != plugin.StateLoginFailed {
		t.Fatalf("State = %q, want %q", st.State, plugin.StateLoginFailed)
	}
	out := logs.String()
	for _, want := range []string{"reason=login_not_effective", "redirect_path=/index.html", "location_path=/login/page"} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %q:\n%s", want, out)
		}
	}
	for _, leak := range []string{"secret-redirect", "secret-query", "user:pass", "#top", "#frag"} {
		if strings.Contains(out, leak) {
			t.Errorf("log leaked %q:\n%s", leak, out)
		}
	}
}
