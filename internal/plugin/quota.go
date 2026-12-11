package plugin

import "time"

// Every quota refresh is a fresh portal web login, so refreshes are spaced a
// random 15-30 minutes apart (2026-12-11, Mefamex) instead of following the
// portal's own 5-minute update.
const (
	QuotaRefreshMin = 15 * time.Minute
	QuotaRefreshMax = 30 * time.Minute
)

// QuotaRefreshInterval is the longest gap between two refreshes; quota older
// than this is stale.
const QuotaRefreshInterval = QuotaRefreshMax

// QuotaPackage describes one portal quota package. Values contain no
// credentials or personal portal fields.
type QuotaPackage struct {
	PackageType      string  `json:"package_type,omitempty"`
	TotalQuotaMB     float64 `json:"total_quota_mb"`
	RemainingQuotaMB float64 `json:"remaining_quota_mb"`
	StartDate        string  `json:"start_date,omitempty"`
	EndDate          string  `json:"end_date,omitempty"`
	RemainingTime    string  `json:"remaining_time,omitempty"`
}

// QuotaReport is a point-in-time read of all quota packages shown by the portal.
type QuotaReport struct {
	Packages []QuotaPackage `json:"packages"`
}
