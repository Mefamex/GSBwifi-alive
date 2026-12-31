package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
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
		{Key: "update_check", Type: "bool", Default: "true", EnvVar: "GSBWIFI_UPDATE_CHECK", Description: "günlük yeni sürüm kontrolü"},
		{Key: "auto_update", Type: "bool", Default: "true", EnvVar: "GSBWIFI_AUTO_UPDATE", Description: "yeni sürümü 72 saat sonra kendiliğinden kur (update_check kapalıysa etkisiz)"},
		{Key: "portal.login_url", Type: "https-url", Default: DefaultLoginURL, EnvVar: "GSBWIFI_LOGIN_URL", Description: "portal giriş adresi (yalnızca HTTPS)"},
		{Key: "portal.logout_url", Type: "url", Default: DefaultLogoutURL, EnvVar: "GSBWIFI_LOGOUT_URL", Description: "portal çıkış adresi"},
		{Key: "portal.test_url", Type: "url", Default: DefaultTestURL, EnvVar: "GSBWIFI_TEST_URL", Description: "bağlantı kontrol adresi"},
		{Key: "portal.test_urls", Type: "url-list", Default: "", EnvVar: "GSBWIFI_TEST_URLS", Description: "çoklu bağlantı kontrol adresleri (virgülle ayrılmış)"},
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

func applyEditableKey(fc *fileConfig, key, value string) (string, error) {
	if fc.Portal == nil {
		fc.Portal = &filePortal{}
	}
	trimmed := strings.TrimSpace(value)
	switch key {
	case "check_interval":
		sec, err := strconv.Atoi(trimmed)
		if err != nil || sec < int(MinCheckInterval/time.Second) || sec > int(MaxCheckInterval/time.Second) {
			return "", fmt.Errorf("check_interval %d ile %d arasında tam sayı saniye olmalı (gelen: %q). Anahtarları görmek için: gsbwifi-alive settings keys",
				int(MinCheckInterval/time.Second), int(MaxCheckInterval/time.Second), value)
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
	case "update_check", "auto_update":
		b, err := strconv.ParseBool(trimmed)
		if err != nil {
			return "", fmt.Errorf("%[1]s true veya false olmalı (gelen: %[2]q). Düzeltmek için: gsbwifi-alive settings set %[1]s true", key, value)
		}
		if key == "auto_update" {
			fc.AutoUpdate = &b
		} else {
			fc.UpdateCheck = &b
		}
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
	case "portal.test_urls":
		if trimmed == "" {
			fc.Portal.TestURLs = nil
			return "", nil
		}
		urls := parseCommaList(trimmed)
		for _, u := range urls {
			if err := validateURL("portal.test_urls", u, false); err != nil {
				return "", err
			}
		}
		fc.Portal.TestURLs = urls
		return strings.Join(urls, ", "), nil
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
