package plugin

import (
	"math"
	"testing"
	"time"
)

func TestStatusStaleHandlesBackwardClockJump(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	st := Status{LastCheckAt: now.Add(time.Hour).Format(time.RFC3339)}
	if !st.Stale(now, time.Minute) {
		t.Fatal("expected status from future timestamp to be stale")
	}
}

func TestHistoryAddSampleDropsFutureAndOldSamples(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	h := History{Samples: []QuotaSample{
		{At: now.Add(-10 * 24 * time.Hour)},
		{At: now.Add(2 * time.Hour)},
		{At: now.Add(-time.Hour)},
	}}
	h.AddSample(now, []QuotaPackage{{PackageType: "Total", TotalQuotaMB: 100, RemainingQuotaMB: 50}})
	if len(h.Samples) != 2 {
		t.Fatalf("expected 2 kept samples, got %d: %+v", len(h.Samples), h.Samples)
	}
}

func TestProcessAliveRejectsOverflowPID(t *testing.T) {
	if ProcessAlive(math.MaxInt64) {
		t.Fatal("expected overflow PID to return false")
	}
}
