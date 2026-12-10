package cli

import (
	"bytes"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestCheckIncludesPersistedQuotaSnapshot(t *testing.T) {
	cfg := config.Defaults()
	cfg.Paths = config.NewPathsFor(t.TempDir())

	status := plugin.NewStatus("test")
	status.Details.QuotaPackages = []plugin.QuotaPackage{{PackageType: "Toplam", TotalQuotaMB: 32768, RemainingQuotaMB: 31867.57}}
	status.Details.LastQuotaCheckAt = time.Now().Format(time.RFC3339)
	if err := plugin.WriteStatus(cfg.Paths.StateDir, status); err != nil {
		t.Fatal(err)
	}

	report := newCheckReport(cfg)
	checkSavedQuota(cfg, report, time.Now())
	if len(report.QuotaPackages) != 1 || report.QuotaPackages[0].PackageType != "Toplam" || report.LastQuotaCheckAt == "" || report.QuotaStale {
		t.Fatalf("quota snapshot not loaded: %+v", report)
	}

	var out bytes.Buffer
	printCheck(&out, report)
	if !bytes.Contains(out.Bytes(), []byte("Toplam")) || !bytes.Contains(out.Bytes(), []byte("31867.57")) {
		t.Fatalf("quota not printed:\n%s", out.String())
	}
}

func TestCheckQuotaSnapshotStaleAndError(t *testing.T) {
	cfg := config.Defaults()
	cfg.Paths = config.NewPathsFor(t.TempDir())
	status := plugin.NewStatus("test")
	status.Details.QuotaPackages = []plugin.QuotaPackage{{PackageType: "Toplam"}}
	status.Details.LastQuotaCheckAt = time.Now().Add(-10 * time.Minute).Format(time.RFC3339)
	status.Details.QuotaError = "timeout"
	if err := plugin.WriteStatus(cfg.Paths.StateDir, status); err != nil {
		t.Fatal(err)
	}

	report := newCheckReport(cfg)
	checkSavedQuota(cfg, report, time.Now())
	if !report.QuotaStale || report.QuotaError != "timeout" {
		t.Fatalf("stale/error not preserved: %+v", report)
	}
}
