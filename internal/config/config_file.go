package config

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"go.yaml.in/yaml/v3"
)

type fileConfig struct {
	TargetSSID    string      `yaml:"target_ssid"`
	CheckInterval int         `yaml:"check_interval"`
	UpdateCheck   *bool       `yaml:"update_check,omitempty"`
	AutoUpdate    *bool       `yaml:"auto_update,omitempty"`
	LogLevel      string      `yaml:"log_level"`
	LoginURL      string      `yaml:"login_url,omitempty"`
	LogoutURL     string      `yaml:"logout_url,omitempty"`
	TestURL       string      `yaml:"test_url,omitempty"`
	TestURLs      []string    `yaml:"test_urls,omitempty"`
	UsernameField string      `yaml:"username_field,omitempty"`
	PasswordField string      `yaml:"password_field,omitempty"`
	SuccessText   string      `yaml:"success_text,omitempty"`
	Portal        *filePortal `yaml:"portal,omitempty"`
}

type filePortal struct {
	LoginURL      string   `yaml:"login_url,omitempty"`
	LogoutURL     string   `yaml:"logout_url,omitempty"`
	TestURL       string   `yaml:"test_url,omitempty"`
	TestURLs      []string `yaml:"test_urls,omitempty"`
	UsernameField string   `yaml:"username_field,omitempty"`
	PasswordField string   `yaml:"password_field,omitempty"`
	SuccessText   string   `yaml:"success_text,omitempty"`
}

func applyConfigFile(cfg *Config, path string, required bool) error {
	data, err := fsutil.ReadFileBounded(path, maxConfigBytes)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !required {
			return nil
		}
		return fmt.Errorf("ayar dosyası okunamadı (%s): %w. Düzeltmek için: gsbwifi-alive settings path", path, err)
	}

	var fc fileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("ayar dosyası ayrıştırılamadı (%s): %w. Düzeltmek için: gsbwifi-alive settings init --force", path, err)
	}

	if fc.TargetSSID != "" {
		cfg.TargetSSID = fc.TargetSSID
	}
	if fc.CheckInterval != 0 {
		cfg.CheckInterval = time.Duration(fc.CheckInterval) * time.Second
	}
	if fc.UpdateCheck != nil {
		cfg.UpdateCheck = *fc.UpdateCheck
	}
	if fc.AutoUpdate != nil {
		cfg.AutoUpdate = *fc.AutoUpdate
	}
	if strings.TrimSpace(fc.LogLevel) != "" {
		cfg.LogLevel = strings.TrimSpace(fc.LogLevel)
	}
	applyPortalFile(cfg, filePortal{
		LoginURL:      fc.LoginURL,
		LogoutURL:     fc.LogoutURL,
		TestURL:       fc.TestURL,
		TestURLs:      fc.TestURLs,
		UsernameField: fc.UsernameField,
		PasswordField: fc.PasswordField,
		SuccessText:   fc.SuccessText,
	})
	if fc.Portal != nil {
		applyPortalFile(cfg, *fc.Portal)
	}
	return nil
}

func applyPortalFile(cfg *Config, fp filePortal) {
	if fp.LoginURL != "" {
		cfg.Portal.LoginURL = fp.LoginURL
	}
	if fp.LogoutURL != "" {
		cfg.Portal.LogoutURL = fp.LogoutURL
	}
	if fp.TestURL != "" {
		cfg.Portal.TestURL = fp.TestURL
	}
	if len(fp.TestURLs) > 0 {
		cfg.Portal.TestURLs = append([]string(nil), fp.TestURLs...)
	}
	if fp.UsernameField != "" {
		cfg.Portal.UsernameField = fp.UsernameField
	}
	if fp.PasswordField != "" {
		cfg.Portal.PasswordField = fp.PasswordField
	}
	if fp.SuccessText != "" {
		cfg.Portal.SuccessText = fp.SuccessText
	}
}
