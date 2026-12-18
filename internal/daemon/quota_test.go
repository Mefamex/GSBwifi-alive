package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

type fakeQuotaPortal struct {
	*fakePortal
	report plugin.QuotaReport
	err    error
	calls  int
	tc     string
	sifre  string
}

func (f *fakeQuotaPortal) Quota(_ context.Context, tcKimlik, sifre string) (plugin.QuotaReport, error) {
	f.calls++
	f.tc = tcKimlik
	f.sifre = sifre
	if f.err != nil {
		return plugin.QuotaReport{}, f.err
	}
	return f.report, nil
}

func newQuotaTestDaemon(t *testing.T, portalImpl Portal, now *time.Time) *Daemon {
	t.Helper()
	paths := config.NewPathsFor(t.TempDir())
	cfg := config.Defaults()
	cfg.Paths = paths
	cfg.Credentials = config.Credentials{TCKimlik: "test-user", Sifre: "secret"}
	runner, err := New(Options{
		Config:  cfg,
		Portal:  portalImpl,
		SSID:    nil,
		Version: "test",
		Now:     func() time.Time { return *now },
	})
	if err != nil {
		t.Fatal(err)
	}
	runner.pickQuotaGap = func() time.Duration { return plugin.QuotaRefreshMin }
	return runner
}

func TestQuotaRefreshFollowsInterval(t *testing.T) {
	connected := portal.CheckResult{Status: portal.StatusConnected}
	current := time.Date(2026, 12, 9, 20, 54, 0, 0, time.UTC)
	fake := &fakeQuotaPortal{
		fakePortal: &fakePortal{constant: &connected},
		report: plugin.QuotaReport{Packages: []plugin.QuotaPackage{{
			PackageType:      "Toplam",
			TotalQuotaMB:     32768,
			RemainingQuotaMB: 31867.57,
			RemainingTime:    "22 gn 2 sa 54 dk 50 sn",
		}}},
	}
	runner := newQuotaTestDaemon(t, fake, &current)
	ctx := context.Background()

	status := runner.Cycle(ctx)
	if fake.calls != 1 {
		t.Fatalf("calls=%d, want 1", fake.calls)
	}
	if fake.tc != "test-user" || fake.sifre != "secret" {
		t.Fatalf("credentials not passed correctly")
	}
	if len(status.Details.QuotaPackages) != 1 || status.Details.QuotaPackages[0].PackageType != "Toplam" {
		t.Fatalf("quota packages = %+v", status.Details.QuotaPackages)
	}
	if status.Details.LastQuotaCheckAt != current.Format(time.RFC3339) || status.Details.QuotaStale || status.Details.QuotaError != "" {
		t.Fatalf("quota metadata = %+v", status.Details)
	}

	current = current.Add(time.Minute)
	runner.Cycle(ctx)
	if fake.calls != 1 {
		t.Fatalf("calls after 1m=%d, want still 1", fake.calls)
	}

	current = current.Add(4 * time.Minute)
	runner.Cycle(ctx)
	if fake.calls != 1 {
		t.Fatalf("calls after 5m=%d, want still 1 (gap is %v)", fake.calls, plugin.QuotaRefreshMin)
	}

	current = current.Add(plugin.QuotaRefreshMin - 5*time.Minute)
	runner.Cycle(ctx)
	if fake.calls != 2 {
		t.Fatalf("calls after %v=%d, want 2", plugin.QuotaRefreshMin, fake.calls)
	}
}

func TestLoginIntermediatePersistKeepsQuota(t *testing.T) {
	paths := config.NewPathsFor(t.TempDir())
	cfg := config.Defaults()
	cfg.Paths = paths
	checkedAt := time.Date(2026, 12, 9, 20, 54, 0, 0, time.UTC).Format(time.RFC3339)
	saved := plugin.NewStatus("test")
	saved.Details.QuotaPackages = []plugin.QuotaPackage{{PackageType: "Toplam", RemainingQuotaMB: 3, TotalQuotaMB: 10}}
	saved.Details.LastQuotaCheckAt = checkedAt
	saved.Details.QuotaError = "timeout"
	if err := plugin.WriteStatus(paths.StateDir, saved); err != nil {
		t.Fatal(err)
	}

	connected := portal.CheckResult{Status: portal.StatusPortalLoginNeeded}
	fake := &fakePortal{constant: &connected}
	runner, err := New(Options{Config: cfg, Portal: fake, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}

	var atStart plugin.Status
	runner.onLoginStart = func() {
		atStart, _ = plugin.ReadStatus(paths.StateDir)
	}
	runner.Cycle(context.Background())

	if len(atStart.Details.QuotaPackages) != 1 || atStart.Details.QuotaPackages[0].PackageType != "Toplam" {
		t.Fatalf("quota packages wiped before login: %+v", atStart.Details.QuotaPackages)
	}
	if atStart.Details.LastQuotaCheckAt != checkedAt || atStart.Details.QuotaError != "timeout" || !atStart.Details.QuotaStale {
		t.Fatalf("quota metadata wiped before login: %+v", atStart.Details)
	}
}

func TestQuotaRefreshFailureKeepsLastKnownAndSafeError(t *testing.T) {
	connected := portal.CheckResult{Status: portal.StatusConnected}
	current := time.Date(2026, 12, 9, 20, 54, 0, 0, time.UTC)
	fake := &fakeQuotaPortal{
		fakePortal: &fakePortal{constant: &connected},
		report:     plugin.QuotaReport{Packages: []plugin.QuotaPackage{{PackageType: "Toplam", RemainingQuotaMB: 100}}},
	}
	runner := newQuotaTestDaemon(t, fake, &current)
	ctx := context.Background()

	first := runner.Cycle(ctx)
	firstCheckedAt := first.Details.LastQuotaCheckAt
	current = current.Add(plugin.QuotaRefreshInterval)
	fake.err = &portal.Error{Code: portal.CodeTimeout, Err: errors.New("raw secret transport response")}

	failed := runner.Cycle(ctx)
	if failed.Details.QuotaError != string(portal.CodeTimeout) {
		t.Fatalf("quota error = %q", failed.Details.QuotaError)
	}
	if len(failed.Details.QuotaPackages) != 1 || failed.Details.QuotaPackages[0].PackageType != "Toplam" {
		t.Fatalf("last known quota lost: %+v", failed.Details.QuotaPackages)
	}
	if failed.Details.LastQuotaCheckAt != firstCheckedAt || !failed.Details.QuotaStale {
		t.Fatalf("quota freshness wrong after failure: %+v", failed.Details)
	}
}

func TestQuotaRefreshRejectsInvalidProviderResults(t *testing.T) {
	connected := portal.CheckResult{Status: portal.StatusConnected}
	for name, report := range map[string]plugin.QuotaReport{
		"empty":    {Packages: nil},
		"nan":      {Packages: []plugin.QuotaPackage{{TotalQuotaMB: math.NaN(), RemainingQuotaMB: 1}}},
		"inf":      {Packages: []plugin.QuotaPackage{{TotalQuotaMB: math.Inf(1), RemainingQuotaMB: 1}}},
		"negative": {Packages: []plugin.QuotaPackage{{TotalQuotaMB: 1, RemainingQuotaMB: -1}}},
	} {
		t.Run(name, func(t *testing.T) {
			current := time.Now()
			fake := &fakeQuotaPortal{fakePortal: &fakePortal{constant: &connected}, report: report}
			runner := newQuotaTestDaemon(t, fake, &current)
			status := runner.Cycle(context.Background())
			if status.Details.QuotaError != string(portal.CodeHTTPError) || !status.Details.QuotaStale {
				t.Fatalf("invalid provider result accepted: %+v", status.Details)
			}
			if _, err := json.Marshal(status); err != nil {
				t.Fatalf("status not JSON-safe: %v", err)
			}
		})
	}
}

func TestQuotaSchedulingClampsCheckInterval(t *testing.T) {
	current := time.Date(2026, 12, 9, 20, 54, 0, 0, time.UTC)
	for _, checkInterval := range []time.Duration{time.Minute, 5 * time.Minute, 10 * time.Minute, 30 * time.Minute} {
		t.Run(checkInterval.String(), func(t *testing.T) {
			fake := &fakeQuotaPortal{fakePortal: &fakePortal{}}
			runner := newQuotaTestDaemon(t, fake, &current)
			runner.cfg.CheckInterval = checkInterval
			runner.lastQuotaAttemptAt = current
			status := plugin.NewStatus("test")
			status.State = plugin.StateConnected

			got := runner.scheduleNextAt(status, current)
			want := checkInterval
			if want > plugin.QuotaRefreshMin {
				want = plugin.QuotaRefreshMin
			}
			if got != want {
				t.Fatalf("check_interval=%v scheduled=%v, want %v", checkInterval, got, want)
			}
		})
	}
}

func TestQuotaSchedulingDoesNotClampDisconnectedOrUnsupported(t *testing.T) {
	current := time.Now()
	connectedStatus := plugin.NewStatus("test")
	connectedStatus.State = plugin.StateConnected

	runner := newQuotaTestDaemon(t, &fakeQuotaPortal{fakePortal: &fakePortal{}}, &current)
	runner.cfg.CheckInterval = 10 * time.Minute
	runner.lastQuotaAttemptAt = current
	disconnected := plugin.NewStatus("test")
	disconnected.State = plugin.StateDisconnected
	if got := runner.scheduleNextAt(disconnected, current); got != fastPollInterval {
		t.Fatalf("disconnected scheduling changed: %v", got)
	}

	runnerWithoutQuota := newQuotaTestDaemon(t, &fakePortal{}, &current)
	runnerWithoutQuota.cfg.CheckInterval = 10 * time.Minute
	runnerWithoutQuota.lastQuotaAttemptAt = current
	if got := runnerWithoutQuota.scheduleNextAt(connectedStatus, current); got != 10*time.Minute {
		t.Fatalf("unsupported quota scheduling changed: %v", got)
	}
}

func TestQuotaProviderOptional(t *testing.T) {
	current := time.Now()
	connected := portal.CheckResult{Status: portal.StatusConnected}
	runner := newQuotaTestDaemon(t, &fakePortal{constant: &connected}, &current)
	status := runner.Cycle(context.Background())
	if status.Details.QuotaError != "quota_unsupported" || !status.Details.QuotaStale {
		t.Fatalf("unsupported quota provider state = %+v", status.Details)
	}
}

func TestQuotaStateRestored(t *testing.T) {
	paths := config.NewPathsFor(t.TempDir())
	cfg := config.Defaults()
	cfg.Paths = paths
	checkedAt := time.Date(2026, 12, 9, 20, 54, 0, 0, time.UTC).Format(time.RFC3339)
	saved := plugin.NewStatus("test")
	saved.Details.QuotaPackages = []plugin.QuotaPackage{{PackageType: "Toplam", RemainingQuotaMB: 3}}
	saved.Details.LastQuotaCheckAt = checkedAt
	saved.Details.QuotaError = "timeout"
	if err := plugin.WriteStatus(paths.StateDir, saved); err != nil {
		t.Fatal(err)
	}

	runner, err := New(Options{Config: cfg, Portal: &fakePortal{}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if len(runner.quotaPackages) != 1 || runner.quotaPackages[0].PackageType != "Toplam" {
		t.Fatalf("restored packages = %+v", runner.quotaPackages)
	}
	if runner.lastQuotaCheckAt.Format(time.RFC3339) != checkedAt || runner.quotaError != "timeout" {
		t.Fatalf("restored quota metadata checkedAt=%v error=%q", runner.lastQuotaCheckAt, runner.quotaError)
	}
}

func TestRandomQuotaGapStaysInRange(t *testing.T) {
	seen := map[time.Duration]bool{}
	for i := 0; i < 200; i++ {
		gap := randomQuotaGap()
		if gap < plugin.QuotaRefreshMin || gap > plugin.QuotaRefreshMax {
			t.Fatalf("gap %v outside [%v, %v]", gap, plugin.QuotaRefreshMin, plugin.QuotaRefreshMax)
		}
		seen[gap] = true
	}
	if len(seen) < 2 {
		t.Fatal("quota gap is not random")
	}
}

func TestQuotaRefreshUsesChosenGap(t *testing.T) {
	connected := portal.CheckResult{Status: portal.StatusConnected}
	current := time.Date(2026, 12, 11, 3, 30, 0, 0, time.UTC)
	fake := &fakeQuotaPortal{
		fakePortal: &fakePortal{constant: &connected},
		report:     plugin.QuotaReport{Packages: []plugin.QuotaPackage{{PackageType: "Toplam", RemainingQuotaMB: 1}}},
	}
	runner := newQuotaTestDaemon(t, fake, &current)
	runner.pickQuotaGap = func() time.Duration { return 22 * time.Minute }
	ctx := context.Background()

	runner.Cycle(ctx)
	current = current.Add(21 * time.Minute)
	runner.Cycle(ctx)
	if fake.calls != 1 {
		t.Fatalf("calls after 21m=%d, want 1", fake.calls)
	}
	if got := runner.scheduleNextAt(plugin.Status{State: plugin.StateConnected}, current); got != time.Minute {
		t.Fatalf("next cycle in %v, want the 1m left of the gap", got)
	}
	current = current.Add(time.Minute)
	runner.Cycle(ctx)
	if fake.calls != 2 {
		t.Fatalf("calls after 22m=%d, want 2", fake.calls)
	}
}

type fakeQuotaSessionPortal struct {
	*fakeQuotaPortal
	outcome string
}

func (f *fakeQuotaSessionPortal) QuotaSession(ctx context.Context, tcKimlik, sifre string) (plugin.QuotaReport, string, error) {
	report, err := f.Quota(ctx, tcKimlik, sifre)
	return report, f.outcome, err
}

func TestQuotaRefreshLogsWebSessionOutcome(t *testing.T) {
	connected := portal.CheckResult{Status: portal.StatusConnected}
	current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	fake := &fakeQuotaSessionPortal{
		fakeQuotaPortal: &fakeQuotaPortal{
			fakePortal: &fakePortal{constant: &connected},
			report:     plugin.QuotaReport{Packages: []plugin.QuotaPackage{{PackageType: "Toplam", TotalQuotaMB: 10, RemainingQuotaMB: 5}}},
		},
		outcome: portal.WebSessionReused,
	}
	var buf bytes.Buffer
	runner := newQuotaTestDaemon(t, fake, &current)
	runner.log = slog.New(slog.NewJSONHandler(&buf, nil))
	runner.Cycle(context.Background())
	if fake.calls != 1 {
		t.Fatalf("calls = %d, want 1", fake.calls)
	}
	if !strings.Contains(buf.String(), `"web_session":"reused"`) {
		t.Fatalf("log lacks web_session outcome: %s", buf.String())
	}
}
