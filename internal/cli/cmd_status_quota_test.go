package cli

import (
	"bytes"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestPrintStatusIncludesQuota(t *testing.T) {
	status := plugin.NewStatus("test")
	status.Details.QuotaPackages = []plugin.QuotaPackage{{PackageType: "Toplam", TotalQuotaMB: 32768, RemainingQuotaMB: 31867.57}}
	status.Details.LastQuotaCheckAt = "2026-12-09T20:54:00+03:00"
	status.Details.QuotaStale = true
	status.Details.QuotaError = "timeout"

	var out bytes.Buffer
	printStatus(&out, status, true)
	text := out.String()
	for _, want := range []string{"Toplam", "31867.57", "32768.00", "kota kontrol", "kota bayat", "timeout"} {
		if !bytes.Contains(out.Bytes(), []byte(want)) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
}
