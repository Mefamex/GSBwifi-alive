package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

// Secrets returns the literal secret values that must never reach logs or
// support bundles.
func (c *Config) Secrets() []string {
	var secrets []string
	if c.Credentials.TCKimlik.Reveal() != "" {
		secrets = append(secrets, c.Credentials.TCKimlik.Reveal())
	}
	if c.Credentials.Sifre.Reveal() != "" {
		secrets = append(secrets, c.Credentials.Sifre.Reveal())
	}
	return secrets
}

// Warnings returns non-fatal configuration warnings, such as secrets readable
// by other local users.
func (c *Config) Warnings() []string {
	return filePermissionWarnings(c.Paths.EnvFile, c.Paths.ConfigFile)
}

// Validate checks the configuration invariants required for network access.
func (c *Config) Validate() error {
	var problems []string

	if !logx.ValidTC(c.Credentials.TCKimlik.Reveal()) {
		if isPlaceholder(c.Credentials.TCKimlik.Reveal()) {
			problems = append(problems, "GSBWIFI_TC_KIMLIK ayarlı değil. Ayarlamak için: gsbwifi-alive settings set")
		} else {
			problems = append(problems, "GSBWIFI_TC_KIMLIK 11 haneli geçerli bir T.C. Kimlik No olmalı. Düzeltmek için: gsbwifi-alive settings set")
		}
	}
	if isPlaceholder(c.Credentials.Sifre.Reveal()) {
		problems = append(problems, "GSBWIFI_SIFRE ayarlı değil. Ayarlamak için: gsbwifi-alive settings set")
	}
	if c.CheckInterval < MinCheckInterval || c.CheckInterval > MaxCheckInterval {
		problems = append(problems, fmt.Sprintf("check_interval %d ile %d saniye arasında olmalı. Düzeltmek için: gsbwifi-alive settings set check_interval 60",
			int(MinCheckInterval/time.Second), int(MaxCheckInterval/time.Second)))
	}
	if err := validateURL("portal.login_url", c.Portal.LoginURL, true); err != nil {
		problems = append(problems, err.Error())
	}
	if err := validateURL("portal.logout_url", c.Portal.LogoutURL, false); err != nil {
		problems = append(problems, err.Error())
	}
	if err := validateURL("portal.test_url", c.Portal.TestURL, false); err != nil {
		problems = append(problems, err.Error())
	}
	for _, raw := range c.Portal.TestURLs {
		if err := validateURL("portal.test_urls", raw, false); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if strings.TrimSpace(c.Portal.UsernameField) == "" {
		problems = append(problems, "portal.username_field boş olmamalı. Düzeltmek için: gsbwifi-alive settings set portal.username_field j_username")
	}
	if strings.TrimSpace(c.Portal.PasswordField) == "" {
		problems = append(problems, "portal.password_field boş olmamalı. Düzeltmek için: gsbwifi-alive settings set portal.password_field j_password")
	}
	if strings.TrimSpace(c.Portal.SuccessText) == "" {
		problems = append(problems, "portal.success_text boş olmamalı. Düzeltmek için: gsbwifi-alive settings set portal.success_text \"Giriş başarılı\"")
	}
	switch strings.ToLower(strings.TrimSpace(c.LogLevel)) {
	case "", "debug", "info", "warn", "warning", "error":
		// ok
	default:
		problems = append(problems, fmt.Sprintf("log_level debug, info, warn veya error olmalı (gelen: %q). Düzeltmek için: gsbwifi-alive settings set log_level info", c.LogLevel))
	}

	if len(problems) > 0 {
		return fmt.Errorf("yapılandırma geçersiz:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

func validateURL(name, raw string, requireHTTPS bool) error {
	fix := "gsbwifi-alive settings set " + name + " <url>"
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%s boş olmamalı. Düzeltmek için: %s", name, fix)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s geçerli bir URL değil: %w. Düzeltmek için: %s", name, err, fix)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s http veya https kullanmalı. Düzeltmek için: %s", name, fix)
	}
	if parsed.Host == "" {
		return fmt.Errorf("%s bir sunucu adı içermeli. Düzeltmek için: %s", name, fix)
	}
	if requireHTTPS && parsed.Scheme != "https" {
		return fmt.Errorf("%s https kullanmalı: kimlik bilgileri düz metin gönderilmez. Düzeltmek için: %s", name, fix)
	}
	return nil
}

// IsPlaceholderSecret reports whether a value looks like an unset template
// secret. Exported for CLI helpers.
func IsPlaceholderSecret(value string) bool { return isPlaceholder(value) }

func isPlaceholder(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "<") && strings.HasSuffix(trimmed, ">") {
		return true
	}
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "BURAYA_") {
		return true
	}
	for _, marker := range []string{"CHANGE_ME", "YOUR_", "PLACEHOLDER"} {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	if len(upper) >= 3 && strings.Trim(upper, "X") == "" {
		return true
	}
	return false
}
