package plugin

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func totalPackage(remaining float64) []QuotaPackage {
	return []QuotaPackage{
		{PackageType: "Social Media", TotalQuotaMB: 5120, RemainingQuotaMB: 5110, EndDate: "31.12.2026"},
		{PackageType: "Total", TotalQuotaMB: 32768, RemainingQuotaMB: remaining, EndDate: "31.12.2026"},
	}
}

func TestForecastWarnsBeforeRenewal(t *testing.T) {
	start := time.Date(2026, 12, 14, 12, 0, 0, 0, time.Local)
	var h History
	for i := 0; i <= 48; i++ { // 4000 MB per day for two days
		h.AddSample(start.Add(time.Duration(i)*time.Hour), totalPackage(18000-float64(i)*4000/24))
	}
	now := start.Add(48 * time.Hour)
	packages := totalPackage(10000)
	h.Forecast(packages, now)
	total := packages[1]
	if math.Abs(total.DailyUsageMB-4000) > 1 {
		t.Fatalf("daily usage = %v, want 4000", total.DailyUsageMB)
	}
	emptyAt, warn := total.EmptyBeforeRenewal()
	if want := now.Add(60 * time.Hour); !warn || emptyAt.Sub(want).Abs() > time.Minute {
		t.Fatalf("empty at %v (warn %v), want %v", emptyAt, warn, want)
	}
	if _, warn := packages[0].EmptyBeforeRenewal(); warn || packages[0].EstimatedEmptyAt != "" {
		t.Fatalf("unused package must have no forecast: %+v", packages[0])
	}
}

func TestForecastStaysQuiet(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local)
	for name, samples := range map[string]map[time.Duration]float64{
		"no history":        {},
		"short history":     {-3 * time.Hour: 12000, 0: 10000},
		"renewed just now":  {-48 * time.Hour: 9000, -24 * time.Hour: 100, -time.Hour: 32768, 0: 32000},
		"enough until then": {-48 * time.Hour: 10200, 0: 10000},
	} {
		t.Run(name, func(t *testing.T) {
			var h History
			for _, at := range []time.Duration{-48 * time.Hour, -24 * time.Hour, -3 * time.Hour, -time.Hour, 0} {
				if remaining, ok := samples[at]; ok {
					h.AddSample(now.Add(at), totalPackage(remaining))
				}
			}
			packages := totalPackage(10000)
			h.Forecast(packages, now)
			if at, warn := packages[1].EmptyBeforeRenewal(); warn {
				t.Fatalf("unexpected warning for %v: %+v", at, packages[1])
			}
		})
	}
}

func TestAddSampleCountsUsageNotRenewal(t *testing.T) {
	now := time.Date(2026, 12, 30, 23, 0, 0, 0, time.Local)
	var h History
	for i, step := range []struct{ remaining, used float64 }{{500, 0}, {380, 120}, {32768, 0}, {32700, 68}} {
		if got := h.AddSample(now.Add(time.Duration(i)*time.Hour), totalPackage(step.remaining)); got != step.used {
			t.Fatalf("step %d used %v, want %v", i, got, step.used)
		}
	}
	if got := h.AddSample(now.Add(50*time.Hour), totalPackage(20000)); got != 0 {
		t.Fatalf("use of unknown days must not be given to one day, got %v", got)
	}
	h.AddSample(now.Add(30*24*time.Hour), totalPackage(30000))
	if len(h.Samples) != 1 {
		t.Fatalf("old samples must be dropped, have %d", len(h.Samples))
	}
}

func TestHistoryDaysRollAndPersist(t *testing.T) {
	dir := t.TempDir()
	h, err := ReadHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 11, 1, 10, 0, 0, 0, time.Local)
	for i := range 40 {
		today, finished := h.Today(day.AddDate(0, 0, i))
		today.Checks = i
		if (i == 0) != (finished == nil) || finished != nil && finished.Checks != i-1 {
			t.Fatalf("day %d: finished = %+v", i, finished)
		}
	}
	if _, finished := h.Today(day.AddDate(0, 0, 39)); finished != nil {
		t.Fatal("the same day must not finish twice")
	}
	if err := WriteHistory(dir, h); err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadHistory(dir)
	if err != nil || len(loaded.Days) != historyKeepDays {
		t.Fatalf("%d days, %v", len(loaded.Days), err)
	}
	if got, ok := loaded.FindDay(day.AddDate(0, 0, 38)); !ok || got.Checks != 38 {
		t.Fatalf("yesterday = %+v, %v", got, ok)
	}
	if err := os.WriteFile(filepath.Join(dir, HistoryFileName), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadHistory(dir); err == nil {
		t.Fatal("a damaged file must be reported")
	}
}
