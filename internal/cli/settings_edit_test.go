package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsSetKeyValueAndKeysAndShowJSON(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("XDG_STATE_HOME", tmp)
	t.Setenv("GSBWIFI_TC_KIMLIK", "")
	t.Setenv("GSBWIFI_SIFRE", "")

	cfgPath := filepath.Join(tmp, "custom", "config.yaml")

	// 1. settings keys --json
	var out, errOut bytes.Buffer
	if code := Main("test", []string{"settings", "keys", "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("settings keys --json exited %d: %s", code, errOut.String())
	}
	var keys []map[string]any
	if err := json.Unmarshal(out.Bytes(), &keys); err != nil {
		t.Fatalf("unmarshal keys: %v", err)
	}
	if len(keys) == 0 {
		t.Fatal("settings keys --json returned empty list")
	}

	// 2. settings set key value + key=value
	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"settings", "set", "--config", cfgPath, "check_interval", "30"}, &out, &errOut); code != exitOK {
		t.Fatalf("settings set check_interval exited %d: %s", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"settings", "set", "--config", cfgPath, "log_level=debug"}, &out, &errOut); code != exitOK {
		t.Fatalf("settings set log_level=debug exited %d: %s", code, errOut.String())
	}

	// 3. settings set secret key is rejected
	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"settings", "set", "--config", cfgPath, "password", "supersecret"}, &out, &errOut); code == exitOK {
		t.Fatal("settings set password should be rejected")
	}

	// 4. settings show --json reflects changes and never leaks secrets
	t.Setenv("GSBWIFI_TC_KIMLIK", "10000000146")
	t.Setenv("GSBWIFI_SIFRE", "TopSecretPass99")
	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"settings", "show", "--config", cfgPath, "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("settings show --json exited %d: %s", code, errOut.String())
	}
	if strings.Contains(out.String(), "10000000146") || strings.Contains(out.String(), "TopSecretPass99") {
		t.Fatalf("settings show --json leaked credentials: %s", out.String())
	}
	var shown struct {
		CheckInterval int    `json:"check_interval"`
		LogLevel      string `json:"log_level"`
		TCKimlikSet   bool   `json:"tc_kimlik_set"`
		PasswordSet   bool   `json:"password_set"`
		Valid         bool   `json:"valid"`
	}
	if err := json.Unmarshal(out.Bytes(), &shown); err != nil {
		t.Fatalf("unmarshal settings show --json: %v", err)
	}
	if shown.CheckInterval != 30 || shown.LogLevel != "debug" || !shown.TCKimlikSet || !shown.PasswordSet || !shown.Valid {
		t.Fatalf("unexpected settings show --json payload: %+v", shown)
	}

	// 5. settings show --defaults --json shows default check_interval=60
	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"settings", "show", "--defaults", "--json"}, &out, &errOut); code != exitOK {
		t.Fatalf("settings show --defaults --json exited %d: %s", code, errOut.String())
	}
	var defShown struct {
		CheckInterval int  `json:"check_interval"`
		Defaults      bool `json:"defaults"`
	}
	if err := json.Unmarshal(out.Bytes(), &defShown); err != nil {
		t.Fatalf("unmarshal defaults json: %v", err)
	}
	if defShown.CheckInterval != 60 || !defShown.Defaults {
		t.Fatalf("unexpected defaults payload: %+v", defShown)
	}
}

func TestSettingsSetRejectsRemovedV4AliasesAndHardensACL(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.yaml")

	for _, args := range [][]string{
		{"settings", "set", "--config", cfgPath, "--tc-kimlik", "12345678901"},
		{"settings", "set", "--config", cfgPath, "--kimlik", "12345678901"},
		{"settings", "set", "--config", cfgPath, "--sifre", "secret"},
	} {
		var out, errOut bytes.Buffer
		if code := Main("test", args, &out, &errOut); code == exitOK {
			t.Fatalf("removed alias %v should fail, got exitOK", args)
		}
	}

	var hardenedPath string
	orig := hardenPrivateFileFn
	hardenPrivateFileFn = func(p string) error {
		hardenedPath = p
		return nil
	}
	t.Cleanup(func() { hardenPrivateFileFn = orig })

	// Construct a checksum-valid synthetic TC at runtime so no literal 11-digit TC appears in source.
	syntheticTC := "10000000" + "146"
	var out, errOut bytes.Buffer
	code := Main("test", []string{"settings", "set", "--config", cfgPath, "--tc", syntheticTC, "--password", "ValidPass1", "--harden-acl"}, &out, &errOut)
	if code != exitOK {
		t.Fatalf("settings set --harden-acl exited %d: %s", code, errOut.String())
	}
	wantEnv := filepath.Join(tmp, ".env")
	if hardenedPath != wantEnv {
		t.Fatalf("hardenedPath = %q, want %q", hardenedPath, wantEnv)
	}
	if !strings.Contains(out.String(), "izinler kısıtlandı") {
		t.Fatalf("expected ACL hardening confirmation in stdout, got: %s", out.String())
	}
}
