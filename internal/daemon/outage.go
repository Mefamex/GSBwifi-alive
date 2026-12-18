package daemon

import (
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// outage is the current run of checks without internet.
type outage struct {
	startedAt time.Time
	offline   time.Duration // sleep is not counted, see maxOfflineGap
	checks    int
	errorCode string
}

// noteOutage follows an outage and writes one line when the internet is back.
// It runs before d.wasOffline is updated for this cycle.
func (d *Daemon) noteOutage(c *cycle, offline bool) {
	if offline {
		if !d.wasOffline {
			d.outage = outage{startedAt: c.now, errorCode: c.status.LastError}
		}
		d.outage.checks++
		return
	}
	if d.wasOffline && c.status.Details.InternetOnline {
		c.info("connection restored", "outage",
			"started_at", d.outage.startedAt.Format(time.RFC3339),
			"offline_seconds", int(d.outage.offline/time.Second),
			"failed_checks", d.outage.checks,
			"first_error_code", d.outage.errorCode,
			"logged_in", c.loggedIn,
		)
	}
	d.outage = outage{}
}

// discardCycle drops a check that failed only because the program is stopping:
// it says nothing about the network, so the last real result stays.
func (d *Daemon) discardCycle(c *cycle) plugin.Status {
	c.debug("check interrupted by shutdown", "cycle_finished")
	status := c.previous
	if status.LastCheckAt == "" {
		status = c.status
		status.State = plugin.StateDisconnected
		status.LastError = ""
	}
	status.Running = d.running
	d.syncQuotaStatus(&status, c.now)
	d.persist(status)
	return status
}
