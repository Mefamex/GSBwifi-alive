package daemon

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

type changingSSID struct{ name string }

func (s *changingSSID) CurrentSSID(context.Context) (string, error) { return s.name, nil }

func logTo(d *Daemon, level slog.Level) *bytes.Buffer {
	var buf bytes.Buffer
	d.log = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: level}))
	return &buf
}

func runCycle(d *Daemon, now time.Time) {
	d.scheduleNextAt(d.Cycle(context.Background()), now)
}

func TestHealthyCycleLogsOneInfoLine(t *testing.T) {
	d, _ := newTestDaemon(t, &fakePortal{}, nil, "")
	d.lastQuotaAttemptAt, d.quotaGap = time.Now(), time.Hour
	buf := logTo(d, slog.LevelInfo)
	runCycle(d, time.Now())
	if got := strings.Count(buf.String(), "\n"); got != 1 {
		t.Fatalf("healthy cycle wrote %d info lines, want 1:\n%s", got, buf)
	}
	if !strings.Contains(buf.String(), "probe_ms=") {
		t.Fatalf("cycle line must carry the probe time:\n%s", buf)
	}

	buf = logTo(d, slog.LevelDebug)
	runCycle(d, time.Now())
	for _, want := range []string{"cycle started", "connectivity check completed", "next cycle scheduled"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("debug log misses %q:\n%s", want, buf)
		}
	}
}

func TestProblemCycleKeepsDetailAtInfo(t *testing.T) {
	d, _ := newTestDaemon(t, &fakePortal{errs: []error{&portal.Error{Code: portal.CodeNetworkError}}}, nil, "")
	buf := logTo(d, slog.LevelInfo)
	runCycle(d, time.Now())
	for _, want := range []string{"connectivity check failed", "next cycle scheduled", "state=disconnected"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("log misses %q:\n%s", want, buf)
		}
	}
}

func TestNetworkChangeIsLoggedOnce(t *testing.T) {
	ssid := &changingSSID{name: "GSBWIFI"}
	d, _ := newTestDaemon(t, &fakePortal{}, ssid, "")
	buf := logTo(d, slog.LevelInfo)
	for _, name := range []string{"GSBWIFI", "GSBWIFI", "", "OTHER", "OTHER"} {
		ssid.name = name
		d.Cycle(context.Background())
	}
	if got := strings.Count(buf.String(), "network changed"); got != 1 {
		t.Fatalf("network changed logged %d times, want 1:\n%s", got, buf)
	}
	if !strings.Contains(buf.String(), `previous_ssid="\"GSBWIFI\"" current_ssid="\"OTHER\""`) {
		t.Fatalf("missing SSID pair:\n%s", buf)
	}
}

func TestQuotaLogCarriesValuesAndReason(t *testing.T) {
	now := time.Now()
	p := &fakeQuotaPortal{fakePortal: &fakePortal{}, report: plugin.QuotaReport{Packages: []plugin.QuotaPackage{
		{PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: 9980.81},
	}}}
	d := newQuotaTestDaemon(t, p, &now)
	buf := logTo(d, slog.LevelInfo)
	d.Cycle(context.Background())
	if !strings.Contains(buf.String(), `remaining_mb="Total 9980.81/32768.00"`) {
		t.Fatalf("quota values missing:\n%s", buf)
	}

	p.err = &portal.Error{Code: portal.CodeNetworkError, Err: errString("lookup portal.example: no such host")}
	now = now.Add(time.Hour)
	buf = logTo(d, slog.LevelInfo)
	d.Cycle(context.Background())
	if !strings.Contains(buf.String(), "reason=dns") || strings.Contains(buf.String(), "portal.example") {
		t.Fatalf("quota failure must log a safe, specific reason:\n%s", buf)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestResumeIsLoggedWhenCheckIsLate(t *testing.T) {
	d, _ := newTestDaemon(t, &fakePortal{}, nil, "")
	buf := logTo(d, slog.LevelInfo)
	due := time.Date(2026, 12, 16, 15, 17, 57, 0, time.UTC)
	d.noteResume(due, due.Add(5*time.Second))
	d.noteResume(due, due.Add(-time.Hour))
	if buf.Len() != 0 {
		t.Fatalf("a check on time must not be logged:\n%s", buf)
	}
	d.noteResume(due, due.Add(2*time.Hour))
	if !strings.Contains(buf.String(), "late_seconds=7200") {
		t.Fatalf("missing resume line:\n%s", buf)
	}
}
