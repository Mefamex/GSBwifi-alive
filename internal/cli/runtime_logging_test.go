package cli

import (
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func TestApplyLogLevelAcceptsSupportedLevelsAndRejectsUnknown(t *testing.T) {
	for _, level := range []string{"debug", "info", "warn", "warning", "error", "WARN", " Error "} {
		cfg := config.Defaults()
		if err := applyLogLevel(cfg, level); err != nil {
			t.Fatalf("applyLogLevel(%q): %v", level, err)
		}
	}
	cfg := config.Defaults()
	err := applyLogLevel(cfg, "chatty")
	if err == nil {
		t.Fatal("expected unknown log level to fail")
	}
	for _, want := range []string{"debug, info, warn veya error", "gsbwifi-alive settings set log_level info"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("log level error %q missing %q", err.Error(), want)
		}
	}
	if err := applyLogLevel(cfg, ""); err != nil {
		t.Fatalf("empty log level should keep current value: %v", err)
	}
}
