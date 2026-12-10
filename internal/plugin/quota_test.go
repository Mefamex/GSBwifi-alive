package plugin

import (
	"encoding/json"
	"testing"
)

func TestQuotaStatusJSONSchema(t *testing.T) {
	status := NewStatus("test-version")
	status.Details.QuotaPackages = []QuotaPackage{{
		PackageType:      "Sosyal Media",
		TotalQuotaMB:     5120,
		RemainingQuotaMB: 5119.99,
		StartDate:        "01.12.2026",
		EndDate:          "31.12.2026",
		RemainingTime:    "22 gn 2 sa 54 dk 50 sn",
	}}
	status.Details.LastQuotaCheckAt = "2026-12-09T20:54:00+03:00"
	status.Details.QuotaStale = true
	status.Details.QuotaError = "timeout"

	data, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	details, ok := decoded["details"].(map[string]any)
	if !ok {
		t.Fatalf("details is not an object: %s", data)
	}
	for _, key := range []string{"quota_packages", "last_quota_check_at", "quota_stale", "quota_error"} {
		if _, ok := details[key]; !ok {
			t.Fatalf("missing details.%s in %s", key, data)
		}
	}
	packages, ok := details["quota_packages"].([]any)
	if !ok || len(packages) != 1 {
		t.Fatalf("quota_packages malformed: %s", data)
	}
	pkg, ok := packages[0].(map[string]any)
	if !ok {
		t.Fatalf("quota package malformed: %s", data)
	}
	for _, key := range []string{"package_type", "total_quota_mb", "remaining_quota_mb", "start_date", "end_date", "remaining_time"} {
		if _, ok := pkg[key]; !ok {
			t.Fatalf("missing quota package key %s in %s", key, data)
		}
	}
}
