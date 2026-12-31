package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

const envPrefix = "GSBWIFI_"

// readDotEnv parses a dotenv file. A missing file is not an error.
func readDotEnv(path string) (map[string]string, error) {
	data, err := fsutil.ReadFileBounded(path, maxConfigBytes)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf(".env dosyası okunamadı (%s): %w. Düzeltmek için: gsbwifi-alive settings set", path, err)
	}
	return ParseDotEnv(string(data)), nil
}

func environMap(environ []string) map[string]string {
	values := make(map[string]string, len(environ))
	for _, entry := range environ {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		values[key] = value
	}
	return values
}

// KnownEnvKeys lists every GSBWIFI_* environment variable that Load applies.
// plugin.yaml must use exactly these names so NerveDispatch writes settings the
// program actually reads.
func KnownEnvKeys() []string {
	return []string{
		"GSBWIFI_TC_KIMLIK",
		"GSBWIFI_SIFRE",
		"GSBWIFI_TARGET_SSID",
		"GSBWIFI_CHECK_INTERVAL",
		"GSBWIFI_LOGIN_URL",
		"GSBWIFI_LOGOUT_URL",
		"GSBWIFI_TEST_URL",
		"GSBWIFI_TEST_URLS",
		"GSBWIFI_USERNAME_FIELD",
		"GSBWIFI_PASSWORD_FIELD",
		"GSBWIFI_SUCCESS_TEXT",
		"GSBWIFI_LOG_LEVEL",
		"GSBWIFI_UPDATE_CHECK",
		"GSBWIFI_AUTO_UPDATE",
		"GSBWIFI_CONFIG",
	}
}

// applyKey applies one GSBWIFI_* setting to cfg.
func applyKey(cfg *Config, key, value string) error {
	if !strings.HasPrefix(key, envPrefix) {
		return nil
	}
	switch key {
	case "GSBWIFI_TC_KIMLIK":
		cfg.Credentials.TCKimlik = logx.Secret(value)
	case "GSBWIFI_SIFRE":
		cfg.Credentials.Sifre = logx.Secret(value)
	case "GSBWIFI_TARGET_SSID":
		cfg.TargetSSID = value
	case "GSBWIFI_CHECK_INTERVAL":
		seconds, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || seconds < int(MinCheckInterval/time.Second) || seconds > int(MaxCheckInterval/time.Second) {
			return fmt.Errorf("%s %d ile %d arasında tam sayı saniye olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set check_interval 60",
				key, int(MinCheckInterval/time.Second), int(MaxCheckInterval/time.Second), value)
		}
		cfg.CheckInterval = time.Duration(seconds) * time.Second
	case "GSBWIFI_LOGIN_URL":
		cfg.Portal.LoginURL = value
	case "GSBWIFI_LOGOUT_URL":
		cfg.Portal.LogoutURL = value
	case "GSBWIFI_TEST_URL":
		cfg.Portal.TestURL = value
	case "GSBWIFI_TEST_URLS":
		cfg.Portal.TestURLs = parseCommaList(value)
	case "GSBWIFI_USERNAME_FIELD":
		cfg.Portal.UsernameField = value
	case "GSBWIFI_PASSWORD_FIELD":
		cfg.Portal.PasswordField = value
	case "GSBWIFI_SUCCESS_TEXT":
		cfg.Portal.SuccessText = value
	case "GSBWIFI_LOG_LEVEL":
		cfg.LogLevel = value
	case "GSBWIFI_UPDATE_CHECK", "GSBWIFI_AUTO_UPDATE":
		enabled, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			setting := "update_check"
			if key == "GSBWIFI_AUTO_UPDATE" {
				setting = "auto_update"
			}
			return fmt.Errorf("%s true veya false olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set %s true", key, value, setting)
		}
		if key == "GSBWIFI_AUTO_UPDATE" {
			cfg.AutoUpdate = enabled
		} else {
			cfg.UpdateCheck = enabled
		}
	case "GSBWIFI_CONFIG":
		// Handled while resolving paths.
	default:
		// Unknown GSBWIFI_* variables are ignored so that future versions can
		// add settings without breaking older binaries.
	}
	return nil
}

func parseCommaList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// filePermissionWarnings reports world/group readable secret files. It is a
// no-op on Windows, where ACLs are managed separately (see README).
func filePermissionWarnings(paths ...string) []string {
	if runtime.GOOS == "windows" {
		return nil
	}
	var warnings []string
	for _, path := range paths {
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		if info.Mode().Perm()&0o077 != 0 {
			warnings = append(warnings, fmt.Sprintf("%s is readable by other users (mode %04o); run chmod 600", path, info.Mode().Perm()))
		}
	}
	return warnings
}
