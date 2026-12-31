package cli

import (
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func checkSavedQuota(cfg *config.Config, report *checkReport, now time.Time) {
	if report == nil {
		return
	}
	report.QuotaPackages = []plugin.QuotaPackage{}
	report.LastQuotaCheckAt = ""
	report.QuotaStale = true
	report.QuotaError = ""

	if cfg == nil || cfg.Paths.StateDir == "" {
		return
	}
	status, err := plugin.ReadStatus(cfg.Paths.StateDir)
	if err != nil {
		return
	}

	details := status.Details
	report.QuotaPackages = details.QuotaPackages
	if report.QuotaPackages == nil {
		report.QuotaPackages = []plugin.QuotaPackage{}
	}
	report.LastQuotaCheckAt = details.LastQuotaCheckAt
	report.QuotaError = details.QuotaError
	report.quotaErrorOutdated = quotaErrorOutdated(status, cfg.Paths.EnvFile, now, cfg.CheckInterval)
	report.QuotaStale = savedQuotaStale(report.QuotaPackages, report.LastQuotaCheckAt, report.QuotaError, now)
}

func savedQuotaStale(packages []plugin.QuotaPackage, checkedAt, quotaError string, now time.Time) bool {
	if len(packages) == 0 || checkedAt == "" || quotaError != "" {
		return true
	}
	lastCheck, err := time.Parse(time.RFC3339, checkedAt)
	if err != nil {
		return true
	}
	age := now.Sub(lastCheck)
	return age < 0 || age > plugin.QuotaRefreshInterval
}
