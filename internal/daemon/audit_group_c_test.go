package daemon

import (
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestNextDelayConnectedDoesNotStickAtCaptchaBackoff(t *testing.T) {
	cfg := config.Defaults()
	cfg.CheckInterval = 60 * time.Second
	d := &Daemon{cfg: cfg, captchaStreak: captchaStopAfter}

	if got := d.nextDelay(plugin.StateConnected); got != cfg.CheckInterval {
		t.Fatalf("connected delay after captcha streak = %v, want %v", got, cfg.CheckInterval)
	}
	if got := d.nextDelay(plugin.StateCaptchaRequired); got != 15*time.Minute {
		t.Fatalf("captcha delay = %v, want 15m", got)
	}
}

func TestQuotaRefreshDueHandlesBackwardClockJump(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	d := &Daemon{
		quotaGap:           20 * time.Minute,
		lastQuotaAttemptAt: now.Add(time.Hour), // clock moved backwards
		lastQuotaCheckAt:   now.Add(time.Hour),
		quotaPackages:      []plugin.QuotaPackage{{PackageType: "Total"}},
	}
	if !d.quotaRefreshDue(now) {
		t.Fatal("expected quota refresh to be due after backward clock jump")
	}
	if remaining, ok := d.timeUntilNextQuotaAttempt(now); ok && remaining != 0 {
		t.Fatalf("timeUntilNextQuotaAttempt after backward jump = %v, want 0", remaining)
	}
	var st plugin.Status
	d.syncQuotaStatus(&st, now)
	if !st.Details.QuotaStale {
		t.Fatal("expected quota to be marked stale after backward clock jump")
	}
}
