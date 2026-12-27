package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// Run executes a cycle immediately and then repeatedly until ctx is
// cancelled. Shutdown is graceful: the final status is marked not running.
func (d *Daemon) Run(ctx context.Context) error {
	runStarted := time.Now()
	d.running = true
	d.log.Info("daemon started",
		"interval_seconds", int(d.cfg.CheckInterval/time.Second),
		"check_interval_ms", d.cfg.CheckInterval.Milliseconds(),
		"target_ssid_filter", d.cfg.TargetSSID != "",
		"target_ssid", logx.SafeSSID(d.cfg.TargetSSID),
		"state_dir", d.cfg.Paths.StateDir,
		"log_dir", d.cfg.Paths.LogDir,
		"check_stage", "startup",
	)
	d.loadHistory()
	defer d.shutdown(runStarted, ctx)

	for {
		status := d.Cycle(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if d.onCycle != nil {
			d.onCycle(status)
		}
		delay := d.scheduleNext(status)
		// Round(0) strips the monotonic clock, which stops while suspended.
		due := time.Now().Round(0).Add(delay)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
			d.noteResume(due, time.Now())
		}
	}
}

func (d *Daemon) shutdown(runStarted time.Time, ctx context.Context) {
	status := d.Status()
	status.Running = false
	// Still marked as running for this write: the caller holds the run lock, and
	// the once-only guard in persist must not mistake it for another run's.
	d.persist(status)
	d.running = false
	d.saveHistory()
	stopReason := "shutdown"
	if ctx.Err() != nil {
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			stopReason = "context_cancelled"
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			stopReason = "context_deadline_exceeded"
		default:
			stopReason = "context_stopped"
		}
	}
	d.log.Info("daemon stopped",
		"reason", stopReason,
		"cycle_count", d.cycleSeq,
		"failures", d.failures,
		"duration_ms", durationMS(runStarted),
		"last_error", status.LastError,
		"state", status.State,
	)
}

func (d *Daemon) scheduleNext(status plugin.Status) time.Duration {
	return d.scheduleNextAt(status, time.Now())
}

func (d *Daemon) scheduleNextAt(status plugin.Status, now time.Time) time.Duration {
	delay := d.nextDelay(status.State)
	multiplier := 1 << uint(min(d.failures, 4))
	if status.State != plugin.StateLoginFailed && status.State != plugin.StateCaptchaRequired {
		multiplier = 1
	}

	if status.State == plugin.StateConnected {
		if quotaRemaining, ok := d.timeUntilNextQuotaAttempt(now); ok && quotaRemaining < delay {
			delay = quotaRemaining
		}
	}

	level := slog.LevelInfo
	if status.State == plugin.StateConnected {
		level = slog.LevelDebug
	}
	d.log.Log(context.Background(), level, "next cycle scheduled",
		"cycle_id", fmt.Sprintf("cycle-%d", d.cycleSeq),
		"phase", "next_cycle",
		"state", status.State,
		"error_code", status.LastError,
		"delay_ms", delay.Milliseconds(),
		"check_interval_ms", d.cfg.CheckInterval.Milliseconds(),
		"backoff_multiplier", multiplier,
		"failures", d.failures,
		"next_check_at", now.Add(delay).Format(time.RFC3339),
	)
	return delay
}

// Once performs a single cycle and leaves the status marked not running.
func (d *Daemon) Once(ctx context.Context) plugin.Status {
	status := d.Cycle(ctx)
	status.Running = false
	d.persist(status)
	return status
}
