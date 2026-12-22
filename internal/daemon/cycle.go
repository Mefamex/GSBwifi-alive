package daemon

import (
	"context"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

// Cycle performs one probe/login round and persists the resulting status.
func (d *Daemon) Cycle(ctx context.Context) plugin.Status {
	c := d.newCycle(ctx)

	if d.quotaLoginSuspended() { // includes loginSuspended
		d.refreshCredentialState()
	} else {
		d.credentialKey = d.currentCredentialKey()
	}

	c.debug("cycle started", "cycle_started",
		"target_ssid_filter", d.cfg.TargetSSID != "",
		"check_interval_seconds", int(d.cfg.CheckInterval/time.Second),
	)

	onTarget := d.checkTarget(ctx, c)
	d.noteNetwork(c)
	if !onTarget {
		return c.finish(d)
	}

	result, err := d.probe(ctx, c)
	silent := err != nil && d.silentPortal(ctx, c, err)
	if silent {
		c.status.LastError = ""
		result = portal.CheckResult{Status: portal.StatusPortalLoginNeeded}
	} else if err != nil {
		return c.finish(d)
	}

	switch result.Status {
	case portal.StatusConnected:
		c.status.State = plugin.StateConnected
		c.status.Details.InternetOnline = true
		d.silentLogins = 0
		d.refreshQuota(ctx, c)
	case portal.StatusPortalLoginNeeded:
		c.status.State = plugin.StateLoginInProgress
		c.status.Details.InternetOnline = false
		if d.loginSuspended() {
			d.suspendLogin(c)
			return c.finish(d)
		}
		if silent {
			d.silentLogins++
			d.lastSilentLoginAt = c.now
		}
		if err := d.login(ctx, c, result); err != nil {
			return c.finish(d)
		}
		d.verify(ctx, c)
		if c.status.Details.InternetOnline {
			d.silentLogins = 0
			d.refreshQuota(ctx, c)
		}
	default:
		c.status.State = plugin.StateDisconnected
		c.status.Details.InternetOnline = false
		c.warn("unexpected connectivity check result", "portal_check",
			"check_status", string(result.Status),
			"error_code", string(portal.CodeHTTPError),
			"reason", "unexpected_check_status",
		)
	}

	return c.finish(d)
}
