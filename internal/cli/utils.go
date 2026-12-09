package cli

import (
	"encoding/json"
	"io"
	"os"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/config"
)

func orDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func existsLabel(path string) string {
	if path == "" {
		return "(yok)"
	}
	if _, err := os.Stat(path); err == nil {
		return "var"
	}
	return "yok"
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func resolvePaths(configPath string) (config.Paths, error) {
	if configPath == "" {
		configPath = os.Getenv("GSBWIFI_CONFIG")
	}
	return config.ResolvePaths(configPath)
}
