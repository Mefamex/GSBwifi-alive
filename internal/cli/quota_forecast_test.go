package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestForecastTextAndNotice(t *testing.T) {
	now := time.Date(2026, 12, 16, 23, 44, 0, 0, time.Local)
	early := plugin.QuotaPackage{PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: 9980, DailyUsageMB: 3992,
		EndDate: "31.12.2026", EstimatedEmptyAt: now.Add(60 * time.Hour).Format(time.RFC3339)}
	late := early
	late.EstimatedEmptyAt = now.AddDate(0, 1, 0).Format(time.RFC3339)

	if got := forecastText(early, now); !strings.Contains(got, "yaklaşık 2.5 gün sonra biter (19.12 11:44), yenilenme 31.12.2026") {
		t.Fatalf("early: %q", got)
	}
	if got := forecastText(late, now); got != "günde ~3992 MB, yenilenene kadar yeter" {
		t.Fatalf("late: %q", got)
	}
	if got := forecastText(plugin.QuotaPackage{PackageType: "Total"}, now); got != "" {
		t.Fatalf("unknown: %q", got)
	}
	if got := forecastText(early, now.AddDate(0, 0, 5)); got != "" {
		t.Fatalf("an old estimate must not be shown: %q", got)
	}

	var buf bytes.Buffer
	notice := newQuotaNotice(&buf)
	status := plugin.NewStatus("test")
	status.Details.QuotaPackages = []plugin.QuotaPackage{late, early}
	for minute := range 120 {
		notice(status, now.Add(time.Duration(minute)*time.Minute))
	}
	if got := strings.Count(buf.String(), "\n"); got != 1 {
		t.Fatalf("notice printed %d times:\n%s", got, &buf)
	}

	used := early
	used.TotalQuotaMB, used.RemainingQuotaMB = 32768, 0
	status.Details.QuotaPackages = []plugin.QuotaPackage{used}
	buf.Reset()
	notice(status, now.Add(3*time.Hour))
	notice(status, now.Add(4*time.Hour))
	if got := buf.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "kota bitti, yenilenme 31.12.2026") {
		t.Fatalf("used-up notice: %q", got)
	}
}

func TestPrintDays(t *testing.T) {
	now := time.Date(2026, 12, 16, 23, 44, 0, 0, time.Local)
	history := plugin.History{Days: []plugin.DayTotals{
		{Day: "2026-12-15", Outages: 2, OfflineSeconds: 25, Logins: 3, QuotaUsedMB: 4000.4},
		{Day: "2026-12-16", Logins: 1, QuotaUsedMB: 12},
	}}
	var buf bytes.Buffer
	printDays(&buf, history, now)
	want := "bugün          0 kopma (0s), 1 giriş, 12 MB kota\ndün            2 kopma (25s), 3 giriş, 4000 MB kota\n"
	if buf.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", &buf, want)
	}
}
