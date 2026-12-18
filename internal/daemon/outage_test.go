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

func TestOutageEndIsLoggedOnceWithDuration(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	down := &portal.Error{Code: portal.CodeNetworkError}
	slow := &portal.Error{Code: portal.CodeTimeout}
	d, _ := newTestDaemon(t, &fakePortal{errs: []error{nil, down, slow, slow, nil, nil}}, nil, "")
	d.now = func() time.Time { return now }
	d.loadHistory()
	buf := logTo(d, slog.LevelInfo)
	for _, wait := range []time.Duration{time.Minute, 10 * time.Second, 3 * time.Hour, 10 * time.Second, time.Minute, 0} {
		d.Cycle(context.Background())
		now = now.Add(wait)
	}
	want := "phase=outage started_at=2026-12-16T12:01:00Z offline_seconds=20 failed_checks=3 first_error_code=network_error logged_in=false"
	if out := buf.String(); strings.Count(out, "connection restored") != 1 || !strings.Contains(out, want) {
		t.Fatalf("want one line with %q (3 h of sleep not counted):\n%s", want, out)
	}
}

// cancelPortal stops the program while a check is in progress, like Ctrl+C.
type cancelPortal struct {
	calls  int
	cancel context.CancelFunc
}

func (p *cancelPortal) CheckInternet(ctx context.Context) (portal.CheckResult, error) {
	if p.calls++; p.calls == 1 {
		return portal.CheckResult{Status: portal.StatusConnected}, nil
	}
	p.cancel()
	return portal.CheckResult{}, &portal.Error{Code: portal.CodeNetworkError, Err: ctx.Err()}
}

func (p *cancelPortal) Login(context.Context, string, string) error { return nil }

func TestStopDuringCheckIsNotAnOutage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d, paths := newTestDaemon(t, &fakePortal{}, nil, "")
	d.portal = &cancelPortal{cancel: cancel}
	d.cfg.CheckInterval = time.Millisecond
	buf := logTo(d, slog.LevelInfo)
	if err := d.Run(ctx); err != nil {
		t.Fatal(err)
	}
	status, err := plugin.ReadStatus(paths.StateDir)
	if err != nil || status.State != plugin.StateConnected || status.LastError != "" || status.Running {
		t.Fatalf("the last real result must stay: %+v, %v", status, err)
	}
	history, err := plugin.ReadHistory(paths.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	if today, _ := history.FindDay(time.Now()); today.Outages != 0 || today.Checks != 1 {
		t.Fatalf("stopping counted as an outage: %+v", today)
	}
	if out := buf.String(); strings.Contains(out, "connectivity check failed") || strings.Contains(out, "state=disconnected") {
		t.Fatalf("stopping logged as a problem:\n%s", out)
	}
}
