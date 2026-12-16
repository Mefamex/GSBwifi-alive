package daemon

import (
	"fmt"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// resumeLateAfter is how late a check must be before it is reported as a
// resume from sleep (or a clock change) instead of normal scheduling delay.
const resumeLateAfter = 30 * time.Second

// noteNetwork logs a change of Wi-Fi network once. An unknown SSID (lookup
// failed or not connected) is not a change.
func (d *Daemon) noteNetwork(c *cycle) {
	current := c.status.Details.CurrentSSID
	if current == "" || current == d.lastSSID {
		return
	}
	if d.lastSSID != "" {
		c.info("network changed", "ssid",
			"previous_ssid", logx.SafeSSID(d.lastSSID),
			"current_ssid", logx.SafeSSID(current),
		)
	}
	d.lastSSID = current
}

// noteResume explains a gap in the log: the next check was due at due but only
// runs now because the computer slept or the clock was moved forward.
func (d *Daemon) noteResume(due, now time.Time) {
	late := now.Round(0).Sub(due)
	if late < resumeLateAfter {
		return
	}
	d.log.Info("check is late: resumed from sleep or clock changed",
		"phase", "resume",
		"late_seconds", int(late/time.Second),
		"due_at", due.Format(time.RFC3339),
	)
}

// quotaLogValue renders packages as "Total 9980.81/32768.00; ...".
func quotaLogValue(packages []plugin.QuotaPackage) string {
	parts := make([]string, 0, len(packages))
	for _, pkg := range packages {
		name := strings.Trim(logx.SafeSSID(pkg.PackageType), `"`)
		parts = append(parts, fmt.Sprintf("%s %.2f/%.2f", name, pkg.RemainingQuotaMB, pkg.TotalQuotaMB))
	}
	return strings.Join(parts, "; ")
}
