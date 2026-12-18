package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// forecastText describes the expected end of a package, empty when unknown.
func forecastText(pkg plugin.QuotaPackage, now time.Time) string {
	if pkg.Exhausted() {
		return "kota bitti, yenilenme " + orDash(pkg.EndDate)
	}
	emptyAt, err := time.Parse(time.RFC3339, pkg.EstimatedEmptyAt)
	if err != nil || !emptyAt.After(now) {
		return ""
	}
	if _, early := pkg.EmptyBeforeRenewal(); !early {
		return fmt.Sprintf("günde ~%.0f MB, yenilenene kadar yeter", pkg.DailyUsageMB)
	}
	return fmt.Sprintf("DİKKAT: günde ~%.0f MB ile yaklaşık %s sonra biter (%s), yenilenme %s",
		pkg.DailyUsageMB, roughDuration(emptyAt.Sub(now)), emptyAt.Local().Format("02.01 15:04"), pkg.EndDate)
}

func roughDuration(d time.Duration) string {
	if d < 48*time.Hour {
		return fmt.Sprintf("%d saat", max(1, int(d.Hours())))
	}
	return fmt.Sprintf("%.1f gün", d.Hours()/24)
}

// newQuotaNotice returns a printer that repeats the early-end and the used-up
// warning at most once a day each, per package, in the run window.
func newQuotaNotice(w io.Writer) func(plugin.Status, time.Time) {
	last := make(map[string]time.Time)
	return func(status plugin.Status, now time.Time) {
		for _, pkg := range status.Details.QuotaPackages {
			_, early := pkg.EmptyBeforeRenewal()
			key := fmt.Sprintf("%s/%t", pkg.PackageType, pkg.Exhausted())
			if !early && !pkg.Exhausted() || !last[key].IsZero() && now.Sub(last[key]) < 24*time.Hour {
				continue
			}
			if text := forecastText(pkg, now); text != "" {
				last[key] = now
				fmt.Fprintf(w, "%s  kota (%s): %s\n", now.Format("15:04:05"), packageName(pkg), text)
			}
		}
	}
}

func packageName(pkg plugin.QuotaPackage) string {
	return strings.Trim(logx.SafeSSID(pkg.PackageType), `"`)
}

func printDays(w io.Writer, history plugin.History, now time.Time) {
	for _, row := range []struct {
		label string
		at    time.Time
	}{{"bugün", now}, {"dün", now.AddDate(0, 0, -1)}} {
		day, ok := history.FindDay(row.at)
		if !ok {
			continue
		}
		fmt.Fprintf(w, "%s%d kopma (%s), %d giriş, %.0f MB kota\n", padLabel(row.label),
			day.Outages, time.Duration(day.OfflineSeconds)*time.Second, day.Logins, day.QuotaUsedMB)
	}
}

// padLabel aligns with the other status rows; %-15s counts runes, as needed
// for Turkish letters.
func padLabel(label string) string { return fmt.Sprintf("%-15s", label) }
