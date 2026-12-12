package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"gopkg.in/yaml.v3"
)

// KeySpec describes one non-secret configuration key stored in config.yaml.
type KeySpec struct {
	Key         string `json:"key"`
	Type        string `json:"type"`
	Default     string `json:"default"`
	EnvVar      string `json:"env_var"`
	Description string `json:"description"`
}

// EditableKeys lists every non-secret setting supported by `settings set <key> <value>`.
func EditableKeys() []KeySpec {
	return []KeySpec{
		{Key: "check_interval", Type: "int", Default: "60", EnvVar: "GSBWIFI_CHECK_INTERVAL", Description: "kontrol aralığı (saniye, en az 5)"},
		{Key: "target_ssid", Type: "string", Default: "", EnvVar: "GSBWIFI_TARGET_SSID", Description: "hedef Wi-Fi adı (boşsa filtre kapalı)"},
		{Key: "log_level", Type: "string", Default: "info", EnvVar: "GSBWIFI_LOG_LEVEL", Description: "log seviyesi: debug, info, warn, error"},
		{Key: "update_check", Type: "bool", Default: "true", EnvVar: "GSBWIFI_UPDATE_CHECK", Description: "günlük yeni sürüm kontrolü (yalnızca bildirir)"},
		{Key: "portal.login_url", Type: "https-url", Default: DefaultLoginURL, EnvVar: "GSBWIFI_LOGIN_URL", Description: "portal giriş adresi (yalnızca HTTPS)"},
		{Key: "portal.logout_url", Type: "url", Default: DefaultLogoutURL, EnvVar: "GSBWIFI_LOGOUT_URL", Description: "portal çıkış adresi"},
		{Key: "portal.test_url", Type: "url", Default: DefaultTestURL, EnvVar: "GSBWIFI_TEST_URL", Description: "bağlantı kontrol adresi"},
		{Key: "portal.username_field", Type: "string", Default: DefaultUsernameField, EnvVar: "GSBWIFI_USERNAME_FIELD", Description: "portal kullanıcı adı form alanı"},
		{Key: "portal.password_field", Type: "string", Default: DefaultPasswordField, EnvVar: "GSBWIFI_PASSWORD_FIELD", Description: "portal şifre form alanı"},
		{Key: "portal.success_text", Type: "string", Default: DefaultSuccessText, EnvVar: "GSBWIFI_SUCCESS_TEXT", Description: "başarılı giriş yanıt metni"},
	}
}

// IsSecretKey reports whether a key name refers to credentials that belong only in .env.
func IsSecretKey(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "tc", "tc_kimlik", "tc-kimlik", "kimlik", "gsbwifi_tc_kimlik",
		"sifre", "password", "gsbwifi_sifre":
		return true
	}
	return false
}

// SetConfigKey validates and atomically updates one non-secret key in config.yaml.
// On validation error the file is left untouched.
func SetConfigKey(path, key, value string) (string, error) {
	key = strings.ToLower(strings.TrimSpace(key))
	if IsSecretKey(key) {
		return "", errors.New("kimlik bilgileri config.yaml içine yazılmaz; ayarlamak için: gsbwifi-alive settings set")
	}

	fc, err := loadOrDefaultFileConfig(path)
	if err != nil {
		return "", err
	}

	normalized, err := applyEditableKey(&fc, key, value)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("config dizini oluşturulamadı: %w", err)
	}
	out, err := yaml.Marshal(&fc)
	if err != nil {
		return "", fmt.Errorf("config.yaml oluşturulamadı: %w", err)
	}
	if err := fsutil.WriteFileAtomic(path, out, 0o600); err != nil {
		return "", fmt.Errorf("config.yaml yazılamadı: %w", err)
	}
	return normalized, nil
}

func loadOrDefaultFileConfig(path string) (fileConfig, error) {
	def := Defaults()
	updateCheck := def.UpdateCheck
	fc := fileConfig{
		TargetSSID:    def.TargetSSID,
		CheckInterval: int(def.CheckInterval / time.Second),
		UpdateCheck:   &updateCheck,
		LogLevel:      def.LogLevel,
		Portal: &filePortal{
			LoginURL:      def.Portal.LoginURL,
			LogoutURL:     def.Portal.LogoutURL,
			TestURL:       def.Portal.TestURL,
			UsernameField: def.Portal.UsernameField,
			PasswordField: def.Portal.PasswordField,
			SuccessText:   def.Portal.SuccessText,
		},
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fc, nil
		}
		return fc, fmt.Errorf("config.yaml okunamadı: %w", err)
	}

	var existing fileConfig
	if err := yaml.Unmarshal(data, &existing); err != nil {
		return fc, fmt.Errorf("config.yaml ayrıştırılamadı: %w", err)
	}
	mergeFileConfig(&fc, existing)
	return fc, nil
}

func mergeFileConfig(dst *fileConfig, src fileConfig) {
	if src.TargetSSID != "" {
		dst.TargetSSID = src.TargetSSID
	}
	if src.CheckInterval != 0 {
		dst.CheckInterval = src.CheckInterval
	}
	if src.UpdateCheck != nil {
		val := *src.UpdateCheck
		dst.UpdateCheck = &val
	}
	if strings.TrimSpace(src.LogLevel) != "" {
		dst.LogLevel = strings.TrimSpace(src.LogLevel)
	}
	mergePortal(dst.Portal, filePortal{
		LoginURL:      src.LoginURL,
		LogoutURL:     src.LogoutURL,
		TestURL:       src.TestURL,
		UsernameField: src.UsernameField,
		PasswordField: src.PasswordField,
		SuccessText:   src.SuccessText,
	})
	if src.Portal != nil {
		mergePortal(dst.Portal, *src.Portal)
	}
}

func mergePortal(dst *filePortal, src filePortal) {
	if src.LoginURL != "" {
		dst.LoginURL = src.LoginURL
	}
	if src.LogoutURL != "" {
		dst.LogoutURL = src.LogoutURL
	}
	if src.TestURL != "" {
		dst.TestURL = src.TestURL
	}
	if src.UsernameField != "" {
		dst.UsernameField = src.UsernameField
	}
	if src.PasswordField != "" {
		dst.PasswordField = src.PasswordField
	}
	if src.SuccessText != "" {
		dst.SuccessText = src.SuccessText
	}
}

func applyEditableKey(fc *fileConfig, key, value string) (string, error) {
	if fc.Portal == nil {
		fc.Portal = &filePortal{}
	}
	trimmed := strings.TrimSpace(value)
	switch key {
	case "check_interval":
		sec, err := strconv.Atoi(trimmed)
		if err != nil || sec < int(MinCheckInterval/time.Second) {
			return "", fmt.Errorf("check_interval en az %d tam sayı saniye olmalı (gelen: %q). Anahtarları görmek için: gsbwifi-alive settings keys", int(MinCheckInterval/time.Second), value)
		}
		fc.CheckInterval = sec
		return strconv.Itoa(sec), nil
	case "target_ssid":
		fc.TargetSSID = trimmed
		return trimmed, nil
	case "log_level":
		lvl := strings.ToLower(trimmed)
		switch lvl {
		case "debug", "info", "warn", "error":
			fc.LogLevel = lvl
			return lvl, nil
		default:
			return "", fmt.Errorf("log_level debug, info, warn veya error olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set log_level info", value)
		}
	case "update_check":
		b, err := strconv.ParseBool(trimmed)
		if err != nil {
			return "", fmt.Errorf("update_check true veya false olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set update_check true", value)
		}
		fc.UpdateCheck = &b
		return strconv.FormatBool(b), nil
	case "portal.login_url":
		if err := validateURL("portal.login_url", trimmed, true); err != nil {
			return "", err
		}
		fc.Portal.LoginURL = trimmed
		return trimmed, nil
	case "portal.logout_url":
		if err := validateURL("portal.logout_url", trimmed, false); err != nil {
			return "", err
		}
		fc.Portal.LogoutURL = trimmed
		return trimmed, nil
	case "portal.test_url":
		if err := validateURL("portal.test_url", trimmed, false); err != nil {
			return "", err
		}
		fc.Portal.TestURL = trimmed
		return trimmed, nil
	case "portal.username_field":
		if trimmed == "" {
			return "", errors.New("portal.username_field boş olamaz. Anahtarları görmek için: gsbwifi-alive settings keys")
		}
		fc.Portal.UsernameField = trimmed
		return trimmed, nil
	case "portal.password_field":
		if trimmed == "" {
			return "", errors.New("portal.password_field boş olamaz. Anahtarları görmek için: gsbwifi-alive settings keys")
		}
		fc.Portal.PasswordField = trimmed
		return trimmed, nil
	case "portal.success_text":
		if trimmed == "" {
			return "", errors.New("portal.success_text boş olamaz. Anahtarları görmek için: gsbwifi-alive settings keys")
		}
		fc.Portal.SuccessText = trimmed
		return trimmed, nil
	default:
		return "", fmt.Errorf("bilinmeyen ayar anahtarı: %q. Geçerli anahtarlar için: gsbwifi-alive settings keys", key)
	}
}
