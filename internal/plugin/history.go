package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
)

// HistoryFileName holds quota samples and daily totals inside StateDir. It is
// not part of the status contract.
const HistoryFileName = "history.json"

const (
	historyKeepDays = 31
	// forecastWindow is how far back the average usage looks.
	forecastWindow = 3 * 24 * time.Hour
	// forecastMinSpan keeps a short busy evening from predicting a whole month.
	forecastMinSpan = 12 * time.Hour
	// maxMidnightGap covers normal refreshes (15-30 min) around midnight.
	maxMidnightGap = time.Hour
	portalDate     = "02.01.2006"
	dayFormat      = "2006-01-02"
)

// QuotaSample is the remaining quota per package type at one moment.
type QuotaSample struct {
	At          time.Time          `json:"at"`
	RemainingMB map[string]float64 `json:"remaining_mb"`
}

// DayTotals summarizes one local calendar day of `run`.
type DayTotals struct {
	Day            string  `json:"day"`
	Checks         int     `json:"checks"`
	Outages        int     `json:"outages"`
	OfflineSeconds int     `json:"offline_seconds"`
	Logins         int     `json:"logins"`
	QuotaUsedMB    float64 `json:"quota_used_mb"`
}

// History is the local usage history kept by `run`.
type History struct {
	Samples []QuotaSample `json:"quota_samples"`
	Days    []DayTotals   `json:"days"`
}

// ReadHistory loads the history; a missing file is an empty history.
func ReadHistory(stateDir string) (History, error) {
	var h History
	data, err := fsutil.ReadFileBounded(filepath.Join(stateDir, HistoryFileName), 8*1024*1024)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, fmt.Errorf("read history: %w", err)
	}
	if err := json.Unmarshal(data, &h); err != nil {
		return History{}, fmt.Errorf("parse history: %w", err)
	}
	return h, nil
}

// WriteHistory atomically writes the history with owner-only permissions.
func WriteHistory(stateDir string, h History) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	data, err := json.Marshal(h)
	if err != nil {
		return fmt.Errorf("encode history: %w", err)
	}
	if err := fsutil.WriteFileAtomic(filepath.Join(stateDir, HistoryFileName), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write history: %w", err)
	}
	return nil
}

// FindDay returns the totals of now's calendar day.
func (h *History) FindDay(now time.Time) (DayTotals, bool) {
	key := now.Format(dayFormat)
	for _, day := range h.Days {
		if day.Day == key {
			return day, true
		}
	}
	return DayTotals{}, false
}

// Today returns the totals of now's day for updating. When that starts a new
// day, finished is the previous recorded day.
func (h *History) Today(now time.Time) (today, finished *DayTotals) {
	key := now.Format(dayFormat)
	if n := len(h.Days); n > 0 {
		if h.Days[n-1].Day == key {
			return &h.Days[n-1], nil
		}
		previous := h.Days[n-1]
		finished = &previous
	}
	h.Days = append(h.Days, DayTotals{Day: key})
	if extra := len(h.Days) - historyKeepDays; extra > 0 {
		h.Days = h.Days[extra:]
	}
	return &h.Days[len(h.Days)-1], finished
}

// AddSample records a quota read and returns the MB used since the previous
// one from the largest package. A renewal (more quota than before) counts as 0,
// and so does use while `run` was closed across midnight: its day is unknown.
func (h *History) AddSample(now time.Time, packages []QuotaPackage) float64 {
	sample := QuotaSample{At: now, RemainingMB: make(map[string]float64, len(packages))}
	var main QuotaPackage
	for _, pkg := range packages {
		sample.RemainingMB[pkg.PackageType] = pkg.RemainingQuotaMB
		if pkg.TotalQuotaMB > main.TotalQuotaMB {
			main = pkg
		}
	}
	used := 0.0
	if n := len(h.Samples); n > 0 {
		previous := h.Samples[n-1]
		sameDay := previous.At.In(now.Location()).Format(dayFormat) == now.Format(dayFormat)
		if before, ok := previous.RemainingMB[main.PackageType]; ok && (sameDay || now.Sub(previous.At) <= maxMidnightGap) {
			used = math.Max(0, before-main.RemainingQuotaMB)
		}
	}
	h.Samples = append(h.Samples, sample)
	kept := make([]QuotaSample, 0, len(h.Samples))
	for _, s := range h.Samples {
		age := now.Sub(s.At)
		if age >= 0 && age <= forecastWindow {
			kept = append(kept, s)
		}
	}
	h.Samples = kept
	return used
}

// dailyUsage is the average MB per day of one package in the window, starting
// after the last renewal. ok is false while the history is too short.
func (h *History) dailyUsage(packageType string, now time.Time) (perDay float64, ok bool) {
	var first, last QuotaSample
	for _, sample := range h.Samples {
		remaining, has := sample.RemainingMB[packageType]
		if !has || sample.At.After(now) || now.Sub(sample.At) > forecastWindow {
			continue
		}
		if first.At.IsZero() || remaining > last.RemainingMB[packageType] {
			first = sample
		}
		last = sample
	}
	span := last.At.Sub(first.At)
	if first.At.IsZero() || span < forecastMinSpan {
		return 0, false
	}
	used := first.RemainingMB[packageType] - last.RemainingMB[packageType]
	return used / span.Hours() * 24, true
}

// Forecast fills DailyUsageMB and EstimatedEmptyAt of every package. readAt is
// when the packages were read.
func (h *History) Forecast(packages []QuotaPackage, readAt time.Time) {
	for i := range packages {
		pkg := &packages[i]
		pkg.DailyUsageMB, pkg.EstimatedEmptyAt = 0, ""
		perDay, ok := h.dailyUsage(pkg.PackageType, readAt)
		if !ok || perDay < 1 {
			continue
		}
		pkg.DailyUsageMB = math.Round(perDay*100) / 100
		hours := pkg.RemainingQuotaMB / perDay * 24
		if hours > 366*24 {
			continue
		}
		pkg.EstimatedEmptyAt = readAt.Add(time.Duration(hours * float64(time.Hour))).Format(time.RFC3339)
	}
}

// Exhausted reports whether a known package has nothing left.
func (p QuotaPackage) Exhausted() bool { return p.TotalQuotaMB > 0 && p.RemainingQuotaMB <= 0 }

// EmptyBeforeRenewal reports whether the package is expected to run out before
// its end date, and when.
func (p QuotaPackage) EmptyBeforeRenewal() (time.Time, bool) {
	emptyAt, err := time.Parse(time.RFC3339, p.EstimatedEmptyAt)
	if err != nil {
		return time.Time{}, false
	}
	end, err := time.ParseInLocation(portalDate, p.EndDate, emptyAt.Location())
	if err != nil {
		return time.Time{}, false
	}
	return emptyAt, emptyAt.Before(end)
}
