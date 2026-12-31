package cli

import (
	"fmt"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func applyLogLevel(cfg *config.Config, level string) error {
	if strings.TrimSpace(level) == "" {
		return nil
	}
	normalized := strings.ToLower(strings.TrimSpace(level))
	switch normalized {
	case "debug", "info", "warn", "warning", "error":
		cfg.LogLevel = normalized
		if normalized == "debug" {
			verboseLogging = true
		}
	default:
		return fmt.Errorf("--log-level / log_level debug, info, warn veya error olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set log_level info", level)
	}
	return nil
}
