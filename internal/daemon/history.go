package daemon

import (
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

const (
	// maxOfflineGap is the longest gap between two checks still counted as
	// offline time; a longer one means the computer slept.
	maxOfflineGap     = 20 * time.Minute
	quotaWarnInterval = 24 * time.Hour
)

// loadHistory is called by Run only: `once` and `check` may run next to it and
// must not write the same file.
func (d *Daemon) loadHistory() {
	history, err := plugin.ReadHistory(d.cfg.Paths.StateDir)
	if err != nil {
		d.log.Warn("usage history could not be read; starting a new one",
			"phase", "history", "error_code", "history_read", "reason", safeOSReason(err))
	}
	d.history = &history
}

func (d *Daemon) saveHistory() {
	if d.history == nil || d.skipStateWrite || d.cfg.Paths.StateDir == "" {
		return
	}
	if err := plugin.WriteHistory(d.cfg.Paths.StateDir, *d.history); err != nil {
		d.log.Warn("usage history could not be written",
			"phase", "history", "error_code", "history_write", "reason", safeOSReason(err))
	}
}

// recordCycle adds one check to today's totals. The file is written only when
// something other than the check counter changed.
func (d *Daemon) recordCycle(c *cycle) {
	if d.history == nil {
		return
	}
	today, finished := d.history.Today(c.now)
	changed := finished != nil
	if finished != nil {
		d.logDay(*finished)
	}
	today.Checks++
	if c.loggedIn {
		today.Logins++
		changed = true
	}
	// Off the target network the portal is not checked, so nothing is known.
	offline := !c.status.Details.InternetOnline && c.status.Details.OnTargetNetwork
	if d.wasOffline {
		if gap := c.now.Sub(d.lastCycleAt); gap > 0 && gap <= maxOfflineGap {
			today.OfflineSeconds += int(gap / time.Second)
			d.outage.offline += gap
		}
		changed = true
	}
	if offline && !d.wasOffline {
		today.Outages++
		changed = true
	}
	d.noteOutage(c, offline)
	d.wasOffline, d.lastCycleAt = offline, c.now
	if changed {
		d.saveHistory()
	}
}

func (d *Daemon) logDay(day plugin.DayTotals) {
	d.log.Info("daily summary",
		"phase", "daily_summary",
		"day", day.Day,
		"checks", day.Checks,
		"outages", day.Outages,
		"offline_seconds", day.OfflineSeconds,
		"logins", day.Logins,
		"quota_used_mb", int(day.QuotaUsedMB),
	)
}

// recordQuota stores a fresh quota read, updates the forecast and warns at most
// once a day when a package is expected to run out before its renewal.
func (d *Daemon) recordQuota(c *cycle) {
	if d.history == nil {
		return
	}
	used := d.history.AddSample(c.now, d.quotaPackages)
	today, finished := d.history.Today(c.now)
	if finished != nil {
		d.logDay(*finished)
	}
	today.QuotaUsedMB += used
	d.history.Forecast(d.quotaPackages, c.now)
	d.saveHistory()

	if !d.lastQuotaWarnAt.IsZero() && c.now.Sub(d.lastQuotaWarnAt) < quotaWarnInterval {
		return
	}
	for _, pkg := range d.quotaPackages {
		if pkg.Exhausted() {
			d.lastQuotaWarnAt = c.now
			c.warn("quota is used up", "quota",
				"package", strings.Trim(logx.SafeSSID(pkg.PackageType), `"`),
				"end_date", strings.Trim(logx.SafeSSID(pkg.EndDate), `"`),
			)
			continue
		}
		emptyAt, early := pkg.EmptyBeforeRenewal()
		if !early {
			continue
		}
		d.lastQuotaWarnAt = c.now
		c.warn("quota may run out before its renewal", "quota",
			"package", strings.Trim(logx.SafeSSID(pkg.PackageType), `"`),
			"daily_usage_mb", pkg.DailyUsageMB,
			"estimated_empty_at", emptyAt.Format(time.RFC3339),
		)
	}
}
