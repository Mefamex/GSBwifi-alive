package daemon

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

func TestRunHistoryCountsDayAndWarnsOnce(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, time.Local)
	p := &fakeQuotaPortal{fakePortal: &fakePortal{}}
	setRemaining := func(mb float64) {
		p.report = plugin.QuotaReport{Packages: []plugin.QuotaPackage{{
			PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: mb, EndDate: "31.12.2026"}}}
	}
	d := newQuotaTestDaemon(t, p, &now)
	buf := logTo(d, slog.LevelInfo)
	d.loadHistory()

	var status plugin.Status
	remaining := 18000.0
	for range 40 { // 40 hours, 100 MB each
		setRemaining(remaining)
		status = d.Cycle(context.Background())
		remaining -= 100
		now = now.Add(time.Hour)
	}
	pkg := status.Details.QuotaPackages[0]
	if pkg.DailyUsageMB != 2400 {
		t.Fatalf("daily usage = %v", pkg.DailyUsageMB)
	}
	if _, early := pkg.EmptyBeforeRenewal(); !early {
		t.Fatalf("expected an early end: %+v", pkg)
	}
	if got := strings.Count(buf.String(), "quota may run out"); got != 2 {
		t.Fatalf("warned %d times in 40 h, want once a day:\n%s", got, buf)
	}
	if !strings.Contains(buf.String(), `msg="daily summary" phase=daily_summary day=2026-12-14 checks=16 outages=0 offline_seconds=0 logins=0 quota_used_mb=1500`) {
		t.Fatalf("missing daily summary:\n%s", buf)
	}
	saved, err := plugin.ReadHistory(d.cfg.Paths.StateDir)
	if err != nil || len(saved.Days) != 2 {
		t.Fatalf("saved history %+v, %v", saved.Days, err)
	}
}

func TestRunHistoryCountsOutageAndLogin(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local)
	down := &portal.Error{Code: portal.CodeNetworkError}
	p := &fakePortal{errs: []error{nil, down, down, nil}}
	d, _ := newTestDaemon(t, p, nil, "")
	d.now = func() time.Time { return now }
	d.loadHistory()
	for range 4 {
		d.Cycle(context.Background())
		now = now.Add(10 * time.Second)
	}
	today, _ := d.history.FindDay(now)
	if today.Checks != 4 || today.Outages != 1 || today.OfflineSeconds != 20 || today.Logins != 0 {
		t.Fatalf("after an outage: %+v", today)
	}

	login := &fakePortal{results: []portal.CheckResult{{Status: portal.StatusPortalLoginNeeded}, {Status: portal.StatusConnected}}}
	d.portal = login
	d.Cycle(context.Background())
	if today, _ = d.history.FindDay(now); today.Logins != 1 || today.Outages != 1 {
		t.Fatalf("after a login: %+v", today)
	}
}

func TestOnceDoesNotTouchHistory(t *testing.T) {
	d, paths := newTestDaemon(t, &fakePortal{}, nil, "")
	d.Once(context.Background())
	if h, err := plugin.ReadHistory(paths.StateDir); err != nil || len(h.Days) != 0 {
		t.Fatalf("once wrote history: %+v, %v", h, err)
	}
}

func TestUsedUpQuotaIsNotLoggedAsForecast(t *testing.T) {
	now := time.Date(2026, 12, 19, 0, 32, 0, 0, time.Local)
	p := &fakeQuotaPortal{fakePortal: &fakePortal{}, report: plugin.QuotaReport{Packages: []plugin.QuotaPackage{{
		PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: 0, EndDate: "31.12.2026"}}}}
	d := newQuotaTestDaemon(t, p, &now)
	buf := logTo(d, slog.LevelInfo)
	d.loadHistory()
	d.history.AddSample(now.Add(-48*time.Hour), []plugin.QuotaPackage{{PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: 9627}})
	d.Cycle(context.Background())
	if out := buf.String(); !strings.Contains(out, "quota is used up") || strings.Contains(out, "may run out") {
		t.Fatalf("unexpected log:\n%s", out)
	}
	if today, _ := d.history.FindDay(now); today.QuotaUsedMB != 0 {
		t.Fatalf("two days of use given to today: %+v", today)
	}
}
