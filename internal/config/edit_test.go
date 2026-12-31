package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSetConfigKeyUpdatesAndPreservesOtherFields(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	val, err := SetConfigKey(cfgPath, "check_interval", "30")
	if err != nil {
		t.Fatalf("SetConfigKey check_interval: %v", err)
	}
	if val != "30" {
		t.Fatalf("normalized = %q, want 30", val)
	}
	if _, err := SetConfigKey(cfgPath, "log_level", "DEBUG"); err != nil {
		t.Fatalf("SetConfigKey log_level: %v", err)
	}
	if _, err := SetConfigKey(cfgPath, "update_check", "false"); err != nil {
		t.Fatalf("SetConfigKey update_check: %v", err)
	}
	if _, err := SetConfigKey(cfgPath, "target_ssid", "GSBWIFI"); err != nil {
		t.Fatalf("SetConfigKey target_ssid: %v", err)
	}
	if _, err := SetConfigKey(cfgPath, "portal.test_urls", "http://connectivitycheck.gstatic.com/generate_204, http://detectportal.firefox.com/success.txt"); err != nil {
		t.Fatalf("SetConfigKey portal.test_urls: %v", err)
	}
	// Updating another key must preserve portal.test_urls.
	if _, err := SetConfigKey(cfgPath, "check_interval", "45"); err != nil {
		t.Fatalf("SetConfigKey check_interval preserve: %v", err)
	}

	loaded, err := Load(LoadOptions{ConfigFile: cfgPath, Environ: []string{}})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.CheckInterval != 45*time.Second {
		t.Fatalf("CheckInterval = %s, want 45s", loaded.CheckInterval)
	}
	if loaded.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q, want debug", loaded.LogLevel)
	}
	if loaded.UpdateCheck {
		t.Fatalf("UpdateCheck = true, want false")
	}
	if loaded.TargetSSID != "GSBWIFI" {
		t.Fatalf("TargetSSID = %q, want GSBWIFI", loaded.TargetSSID)
	}
	if len(loaded.Portal.TestURLs) != 2 {
		t.Fatalf("Portal.TestURLs = %v, want 2 entries preserved", loaded.Portal.TestURLs)
	}
}

func TestSetConfigKeyRejectsInvalidAndSecretKeysWithoutTouchingFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	initial := "check_interval: 45\nlog_level: info\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		key, val string
		wantErr  string
	}{
		{"check_interval", "2", "5 ile 86400 arasında"},
		{"check_interval", "abc", "5 ile 86400 arasında"},
		{"check_interval", "86401", "5 ile 86400 arasında"},
		{"log_level", "trace", "debug, info, warn veya error"},
		{"update_check", "maybe", "true veya false"},
		{"portal.login_url", "http://wifi.gsb.gov.tr/login", "https"},
		{"portal.test_url", "not-a-url", "http veya https"},
		{"portal.username_field", "   ", "boş olamaz"},
		{"unknown_key", "1", "bilinmeyen ayar anahtarı"},
		{"tc_kimlik", "10000000146", "settings set"},
		{"password", "secret", "settings set"},
		{"sifre", "secret", "settings set"},
	}
	for _, tc := range cases {
		if _, err := SetConfigKey(cfgPath, tc.key, tc.val); err == nil {
			t.Errorf("SetConfigKey(%q, %q) succeeded, want error", tc.key, tc.val)
		} else if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("SetConfigKey(%q, %q) error = %q, want substring %q", tc.key, tc.val, err.Error(), tc.wantErr)
		}
	}

	after, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != initial {
		t.Fatalf("invalid updates modified config.yaml:\ngot:\n%s\nwant:\n%s", string(after), initial)
	}
}

func TestSetConfigKeyPreservesCommentsAndOrder(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	initial := strings.Join([]string{
		"# Top comment about config",
		"log_level: info # inline log comment",
		"target_ssid: MyDorm",
		"# Interval comment",
		"check_interval: 60 # seconds",
		"portal:",
		"  # Portal comment",
		"  test_url: http://connectivitycheck.gstatic.com/generate_204 # probe",
		"# Footer comment",
		"",
	}, "\n")
	if err := os.WriteFile(cfgPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := SetConfigKey(cfgPath, "check_interval", "30"); err != nil {
		t.Fatalf("SetConfigKey check_interval: %v", err)
	}
	if _, err := SetConfigKey(cfgPath, "auto_update", "false"); err != nil {
		t.Fatalf("SetConfigKey auto_update: %v", err)
	}
	if _, err := SetConfigKey(cfgPath, "portal.test_urls", "http://a.example/204, http://b.example/204"); err != nil {
		t.Fatalf("SetConfigKey portal.test_urls: %v", err)
	}

	afterBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	after := string(afterBytes)
	for _, want := range []string{
		"# Top comment about config",
		"# inline log comment",
		"# Interval comment",
		"check_interval: 30 # seconds",
		"# Portal comment",
		"# probe",
		"# Footer comment",
		"auto_update: false",
	} {
		if !strings.Contains(after, want) {
			t.Errorf("updated config missing %q:\n%s", want, after)
		}
	}
	logIdx := strings.Index(after, "log_level: info")
	ssidIdx := strings.Index(after, "target_ssid: MyDorm")
	intIdx := strings.Index(after, "check_interval: 30")
	portalIdx := strings.Index(after, "portal:")
	if !(logIdx >= 0 && logIdx < ssidIdx && ssidIdx < intIdx && intIdx < portalIdx) {
		t.Fatalf("key order changed:\n%s", after)
	}
	loaded, err := Load(LoadOptions{ConfigFile: cfgPath, Environ: []string{}})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.CheckInterval != 30*time.Second || loaded.AutoUpdate || len(loaded.Portal.TestURLs) != 2 {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}
}

func TestEditableKeysNonEmpty(t *testing.T) {
	keys := EditableKeys()
	if len(keys) < 5 {
		t.Fatalf("EditableKeys returned %d keys, want >= 5", len(keys))
	}
	for _, k := range keys {
		if k.Key == "" || k.Type == "" || k.EnvVar == "" {
			t.Fatalf("incomplete KeySpec: %+v", k)
		}
	}
}
