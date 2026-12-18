package daemon

import (
	"context"
	"math"
	"math/rand/v2"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// QuotaProvider is implemented by portal clients that can read portal quota.
// Keeping it optional preserves lightweight test portals and embedders.
type QuotaProvider interface {
	Quota(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, error)
}

// QuotaSessionProvider is implemented by portal clients that keep the quota
// web session between reads; the extra result names the web session outcome
// (portal.WebSession*) for the log.
type QuotaSessionProvider interface {
	QuotaSession(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, string, error)
}

// randomQuotaGap picks the wait before the next quota refresh, uniformly in
// [QuotaRefreshMin, QuotaRefreshMax], so refreshes do not form a fixed pattern.
func randomQuotaGap() time.Duration {
	return plugin.QuotaRefreshMin + rand.N(plugin.QuotaRefreshMax-plugin.QuotaRefreshMin+1)
}

// currentQuotaGap is the wait chosen at the last refresh attempt; the minimum
// before any attempt has chosen one.
func (d *Daemon) currentQuotaGap() time.Duration {
	if d.quotaGap <= 0 {
		return plugin.QuotaRefreshMin
	}
	return d.quotaGap
}

func (d *Daemon) quotaRefreshDue(now time.Time) bool {
	if d.lastQuotaAttemptAt.IsZero() {
		return true
	}
	return now.Sub(d.lastQuotaAttemptAt) >= d.currentQuotaGap()
}

func (d *Daemon) timeUntilNextQuotaAttempt(now time.Time) (time.Duration, bool) {
	if _, ok := d.portal.(QuotaProvider); !ok {
		return 0, false
	}
	if d.lastQuotaAttemptAt.IsZero() {
		return 0, true
	}
	remaining := d.currentQuotaGap() - now.Sub(d.lastQuotaAttemptAt)
	if remaining < 0 {
		remaining = 0
	}
	return remaining, true
}

func (d *Daemon) refreshQuota(ctx context.Context, c *cycle) {
	if !d.quotaRefreshDue(c.now) {
		return
	}
	d.lastQuotaAttemptAt = c.now
	d.quotaGap = d.pickQuotaGap()

	provider, ok := d.portal.(QuotaProvider)
	if !ok {
		d.quotaError = "quota_unsupported"
		c.warn("quota refresh failed", "quota",
			"error_code", d.quotaError,
			"reason", d.quotaError,
		)
		return
	}

	// The portal exists only on the GSBWIFI network. Elsewhere (for example on a
	// phone hotspot) the internet works but a quota login can only fail.
	if checker, ok := d.portal.(ReachabilityChecker); ok {
		if err := checker.Reachable(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			c.info("quota refresh skipped: portal is not reachable", "quota",
				"reason", "portal_unreachable",
				"error_code", string(portal.CodeOf(err)),
			)
			return
		}
	}

	started := time.Now()
	report, webSession, err := readQuota(ctx, provider, d.cfg.Credentials.TCKimlik.Reveal(), d.cfg.Credentials.Sifre.Reveal())
	if err != nil && ctx.Err() != nil {
		return // the program is stopping; the portal did not fail
	}
	if err != nil {
		d.quotaError = string(portal.CodeOf(err))
		c.warn("quota refresh failed", "quota",
			"error_code", d.quotaError,
			"reason", safeReason(err),
			"http_status", portal.HTTPStatusOf(err),
			"duration_ms", durationMS(started),
			"current_ssid", logx.SafeSSID(c.status.Details.CurrentSSID),
		)
		return
	}
	if !validQuotaReport(report) {
		d.quotaError = string(portal.CodeHTTPError)
		c.warn("quota refresh failed", "quota",
			"error_code", d.quotaError,
			"reason", d.quotaError,
		)
		return
	}

	d.quotaPackages = append([]plugin.QuotaPackage(nil), report.Packages...)
	d.lastQuotaCheckAt = c.now
	d.quotaError = ""
	c.info("quota refresh completed", "quota",
		"package_count", len(d.quotaPackages),
		"remaining_mb", quotaLogValue(d.quotaPackages),
		"web_session", webSession,
		"duration_ms", durationMS(started),
	)
	d.recordQuota(c)
}

// readQuota prefers QuotaSessionProvider so the log shows whether the portal
// web session was reused; plain providers report "unknown".
func readQuota(ctx context.Context, provider QuotaProvider, tcKimlik, sifre string) (plugin.QuotaReport, string, error) {
	if sp, ok := provider.(QuotaSessionProvider); ok {
		return sp.QuotaSession(ctx, tcKimlik, sifre)
	}
	report, err := provider.Quota(ctx, tcKimlik, sifre)
	return report, "unknown", err
}

func validQuotaReport(report plugin.QuotaReport) bool {
	if len(report.Packages) == 0 {
		return false
	}
	for _, pkg := range report.Packages {
		if !validQuotaNumber(pkg.TotalQuotaMB) || !validQuotaNumber(pkg.RemainingQuotaMB) {
			return false
		}
	}
	return true
}

func validQuotaNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

func (d *Daemon) syncQuotaStatus(status *plugin.Status, now time.Time) {
	status.Details.QuotaPackages = append([]plugin.QuotaPackage{}, d.quotaPackages...)
	if !d.lastQuotaCheckAt.IsZero() {
		status.Details.LastQuotaCheckAt = d.lastQuotaCheckAt.Format(time.RFC3339)
	} else {
		status.Details.LastQuotaCheckAt = ""
	}
	status.Details.QuotaError = d.quotaError
	status.Details.QuotaStale = len(d.quotaPackages) == 0 ||
		d.lastQuotaCheckAt.IsZero() ||
		now.Sub(d.lastQuotaCheckAt) > plugin.QuotaRefreshInterval ||
		d.quotaError != ""
}
