package plugin

import "time"

// QuotaRefreshInterval is the portal quota refresh period. Every refresh is a
// fresh portal web login, so it is kept well above the portal's own 5-minute
// update (2026-12-11, Mefamex).
const QuotaRefreshInterval = 15 * time.Minute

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
