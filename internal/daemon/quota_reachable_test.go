package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/portal"
)

type reachableQuotaPortal struct {
	*fakeQuotaPortal
	reachErr error
}

func (p *reachableQuotaPortal) Reachable(context.Context) error { return p.reachErr }

// On another network (for example a phone hotspot) the internet works but the
// portal does not exist: no quota login, no error, last values kept.
func TestQuotaSkippedWhenPortalUnreachable(t *testing.T) {
	now := time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC)
	p := &reachableQuotaPortal{fakeQuotaPortal: &fakeQuotaPortal{
		fakePortal: &fakePortal{},
		report:     plugin.QuotaReport{Packages: []plugin.QuotaPackage{{PackageType: "Total", TotalQuotaMB: 10, RemainingQuotaMB: 5}}},
	}}
	d := newQuotaTestDaemon(t, p, &now)
	d.Cycle(context.Background())
	if p.calls != 1 {
		t.Fatalf("calls = %d, want 1 while reachable", p.calls)
	}

	p.reachErr = &portal.Error{Code: portal.CodeNetworkError}
	now = now.Add(time.Hour)
	status := d.Cycle(context.Background())
	if p.calls != 1 {
		t.Fatalf("calls = %d, want no quota login off the portal network", p.calls)
	}
	if status.Details.QuotaError != "" || !status.Details.QuotaStale || len(status.Details.QuotaPackages) != 1 {
		t.Fatalf("unexpected quota status %+v", status.Details)
	}
	if status.State != plugin.StateConnected {
		t.Fatalf("state = %s", status.State)
	}

	p.reachErr = nil
	now = now.Add(time.Hour)
	if status = d.Cycle(context.Background()); p.calls != 2 || status.Details.QuotaStale {
		t.Fatalf("calls = %d, stale = %v after returning", p.calls, status.Details.QuotaStale)
	}
}
