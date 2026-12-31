package daemon

import (
	"context"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

const (
	// silentLoginLimit is the number of consecutive silent-probe logins that may
	// fail to bring the internet back before they are paused.
	silentLoginLimit = 3
	// silentLoginPause is the minimum gap between silent-probe logins once the
	// limit is reached. Connectivity is still polled during the pause.
	silentLoginPause = 15 * time.Minute
)

// ReachabilityChecker is implemented by portal clients that can tell whether
// the portal host itself answers over HTTPS, without sending credentials.
// Without it a silent probe is always treated as offline.
type ReachabilityChecker interface {
	Reachable(ctx context.Context) error
}

var _ ReachabilityChecker = (*portal.Portal)(nil)

// silentPortal reports whether a failed probe looks like a logged-out GSBWIFI
// that drops plain HTTP instead of redirecting it: the probe timed out, but the
// portal host still answers over HTTPS.
func (d *Daemon) silentPortal(ctx context.Context, c *cycle, probeErr error) bool {
	if portal.CodeOf(probeErr) != portal.CodeTimeout || ctx.Err() != nil {
		return false
	}
	checker, ok := d.portal.(ReachabilityChecker)
	if !ok {
		return false
	}
	silentAge := c.now.Sub(d.lastSilentLoginAt)
	if !d.loginSuspended() && d.silentLogins >= silentLoginLimit && silentAge >= 0 && silentAge < silentLoginPause {
		c.debug("silent probe login paused", "portal_check",
			"reason", "silent_login_paused",
			"failures", d.silentLogins,
		)
		return false
	}

	started := time.Now()
	if err := checker.Reachable(ctx); err != nil {
		c.info("probe timed out and the portal is not reachable", "portal_check",
			"error_code", string(portal.CodeOf(err)),
			"reason", safeReason(err),
			"http_status", portal.HTTPStatusOf(err),
			"duration_ms", durationMS(started),
			"portal_host", d.portalHost(),
		)
		return false
	}
	c.info("probe timed out but the portal is reachable; treating as logged out", "portal_check",
		"check_status", string(portal.StatusPortalLoginNeeded),
		"reason", "silent_probe_portal_reachable",
		"duration_ms", durationMS(started),
		"portal_host", d.portalHost(),
	)
	return true
}
