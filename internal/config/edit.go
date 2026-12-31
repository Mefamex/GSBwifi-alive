package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/fsutil"
	"go.yaml.in/yaml/v3"
)

// SetConfigKey validates and atomically updates one non-secret key in config.yaml.
// On validation error the file is left untouched.
func SetConfigKey(path, key, value string) (string, error) {
	key = strings.ToLower(strings.TrimSpace(key))
	if IsSecretKey(key) {
		return "", errors.New("kimlik bilgileri config.yaml içine yazılmaz; ayarlamak için: gsbwifi-alive settings set")
	}

	data, readErr := os.ReadFile(path)
	fileExists := readErr == nil
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return "", fmt.Errorf("config.yaml okunamadı: %w", readErr)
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
	var out []byte
	if fileExists {
		out, err = updateYAMLNode(data, key, normalized, fc)
	} else {
		out, err = yaml.Marshal(&fc)
	}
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
	updateCheck, autoUpdate := def.UpdateCheck, def.AutoUpdate
	fc := fileConfig{
		TargetSSID:    def.TargetSSID,
		CheckInterval: int(def.CheckInterval / time.Second),
		UpdateCheck:   &updateCheck,
		AutoUpdate:    &autoUpdate,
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
	if src.AutoUpdate != nil {
		val := *src.AutoUpdate
		dst.AutoUpdate = &val
	}
	if strings.TrimSpace(src.LogLevel) != "" {
		dst.LogLevel = strings.TrimSpace(src.LogLevel)
	}
	mergePortal(dst.Portal, filePortal{
		LoginURL:      src.LoginURL,
		LogoutURL:     src.LogoutURL,
		TestURL:       src.TestURL,
		TestURLs:      src.TestURLs,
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
	if len(src.TestURLs) > 0 {
		dst.TestURLs = append([]string(nil), src.TestURLs...)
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
