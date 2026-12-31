package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

const (
	invalidTC    = "10000000147"
	testPassword = "test-password"
)

// makeTC builds a checksum-valid 11-digit number at runtime so that no valid
// T.C. Kimlik No literal is ever committed to the repository.
func makeTC(first9 string) string {
	digits := make([]int, 0, 11)
	for _, r := range first9 {
		digits = append(digits, int(r-'0'))
	}
	odd, even := 0, 0
	for i := 0; i < 9; i++ {
		if i%2 == 0 {
			odd += digits[i]
		} else {
			even += digits[i]
		}
	}
	d10 := ((odd*7-even)%10 + 10) % 10
	digits = append(digits, d10)
	sum := 0
	for _, d := range digits {
		sum += d
	}
	digits = append(digits, sum%10)
	out := ""
	for _, d := range digits {
		out += string(rune('0' + d))
	}
	return out
}

var validTC = makeTC("100000001")

func TestResolvePathsLinux(t *testing.T) {
	env := map[string]string{"XDG_CONFIG_HOME": "/xdg/config", "XDG_STATE_HOME": "/xdg/state"}
	paths, err := resolvePaths("linux", func(k string) string { return env[k] }, func() (string, error) {
		return "/tmp/u/alice", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if paths.ConfigDir != filepath.Join("/xdg/config", "gsbwifi-alive") {
		t.Fatalf("unexpected config dir: %s", paths.ConfigDir)
	}
	if paths.StateDir != filepath.Join("/xdg/state", "gsbwifi-alive") {
		t.Fatalf("unexpected state dir: %s", paths.StateDir)
	}
	if paths.LogDir != filepath.Join("/xdg/state", "gsbwifi-alive", "logs") {
		t.Fatalf("unexpected log dir: %s", paths.LogDir)
	}
	if paths.ConfigFile != filepath.Join(paths.ConfigDir, "config.yaml") || paths.EnvFile != filepath.Join(paths.ConfigDir, ".env") {
		t.Fatalf("unexpected file paths: %+v", paths)
	}
}

func TestResolvePathsLinuxDefaults(t *testing.T) {
	paths, err := resolvePaths("linux", func(string) string { return "" }, func() (string, error) {
		return "/tmp/u/alice", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if paths.ConfigDir != filepath.FromSlash("/tmp/u/alice/.config/gsbwifi-alive") {
		t.Fatalf("unexpected config dir: %s", paths.ConfigDir)
	}
	if paths.StateDir != filepath.FromSlash("/tmp/u/alice/.local/state/gsbwifi-alive") {
		t.Fatalf("unexpected state dir: %s", paths.StateDir)
	}
}

func TestResolvePathsDarwin(t *testing.T) {
	paths, err := resolvePaths("darwin", func(string) string { return "" }, func() (string, error) {
		return "/tmp/u/alice", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if paths.ConfigDir != filepath.FromSlash("/tmp/u/alice/Library/Application Support/gsbwifi-alive") {
		t.Fatalf("unexpected config dir: %s", paths.ConfigDir)
	}
	if paths.LogDir != filepath.FromSlash("/tmp/u/alice/Library/Logs/gsbwifi-alive") {
		t.Fatalf("unexpected log dir: %s", paths.LogDir)
	}
}

func TestResolvePathsWindows(t *testing.T) {
	env := map[string]string{
		"APPDATA":      `C:\data\alice\AppData\Roaming`,
		"LOCALAPPDATA": `C:\data\alice\AppData\Local`,
	}
	paths, err := resolvePaths("windows", func(k string) string { return env[k] }, func() (string, error) {
		return "", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if paths.ConfigDir != filepath.Join(env["APPDATA"], "gsbwifi-alive") {
		t.Fatalf("unexpected config dir: %s", paths.ConfigDir)
	}
	if paths.LogDir != filepath.Join(env["LOCALAPPDATA"], "gsbwifi-alive", "logs") {
		t.Fatalf("unexpected log dir: %s", paths.LogDir)
	}
}

func TestLoadPriority(t *testing.T) {
	root := t.TempDir()
	paths := NewPathsFor(root)
	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		t.Fatal(err)
	}
	yamlBody := "portal:\n  login_url: https://yaml.example/login\ncheck_interval: 90\n"
	if err := os.WriteFile(paths.ConfigFile, []byte(yamlBody), 0o600); err != nil {
		t.Fatal(err)
	}
	dotEnvBody := strings.Join([]string{
		"GSBWIFI_LOGIN_URL=https://dotenv.example/login",
		"GSBWIFI_TC_KIMLIK=" + validTC,
		`GSBWIFI_SIFRE="` + testPassword + `"`,
	}, "\n")
	if err := os.WriteFile(paths.EnvFile, []byte(dotEnvBody), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(LoadOptions{Paths: &paths, Environ: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Portal.LoginURL != "https://dotenv.example/login" {
		t.Fatalf(".env should override yaml, got %s", cfg.Portal.LoginURL)
	}
	if cfg.Credentials.TCKimlik.Reveal() != validTC || cfg.Credentials.Sifre.Reveal() != testPassword {
		t.Fatalf("credentials not loaded from .env: %+v", cfg.Credentials)
	}
	if cfg.CheckInterval != 90*time.Second {
		t.Fatalf("yaml interval not loaded: %v", cfg.CheckInterval)
	}

	cfg, err = Load(LoadOptions{Paths: &paths, Environ: []string{
		"GSBWIFI_LOGIN_URL=https://env.example/login",
		"GSBWIFI_CHECK_INTERVAL=30",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Portal.LoginURL != "https://env.example/login" {
		t.Fatalf("process env should win, got %s", cfg.Portal.LoginURL)
	}
	if cfg.CheckInterval != 30*time.Second {
		t.Fatalf("env interval should win, got %v", cfg.CheckInterval)
	}
}

func TestLoadIgnoresWorkingDirectoryDotEnv(t *testing.T) {
	root := t.TempDir()
	paths := NewPathsFor(root)
	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		t.Fatal(err)
	}

	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, ".env"), []byte("GSBWIFI_TC_KIMLIK="+validTC+"\nGSBWIFI_SIFRE=leak\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)

	cfg, err := Load(LoadOptions{Paths: &paths, Environ: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Credentials.TCKimlik.Reveal() != "" || cfg.Credentials.Sifre.Reveal() != "" {
		t.Fatalf("CWD .env must be ignored, got %+v", cfg.Credentials)
	}
}

func TestLoadExplicitMissingConfigFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	if _, err := Load(LoadOptions{ConfigFile: missing, Environ: []string{}}); err == nil {
		t.Fatal("expected error for explicitly configured missing file")
	}
}

func TestLoadInvalidIntervalEnv(t *testing.T) {
	_, err := Load(LoadOptions{Environ: []string{"GSBWIFI_CHECK_INTERVAL=abc"}})
	if err == nil {
		t.Fatal("expected interval parse error")
	}
	for _, want := range []string{"GSBWIFI_CHECK_INTERVAL", "tam sayı saniye", "gsbwifi-alive settings set check_interval 60"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("interval error %q missing %q", err.Error(), want)
		}
	}
}

func TestValidate(t *testing.T) {
	base := func() *Config {
		cfg := Defaults()
		cfg.Credentials = Credentials{TCKimlik: logx.Secret(validTC), Sifre: logx.Secret(testPassword)}
		return cfg
	}

	if err := base().Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Config)
		want   string
	}{
		{"tc placeholder", func(c *Config) { c.Credentials.TCKimlik = "BURAYA_TC_YAZIN" }, "GSBWIFI_TC_KIMLIK ayarlı değil"},
		{"tc checksum", func(c *Config) { c.Credentials.TCKimlik = invalidTC }, "11 haneli geçerli"},
		{"password placeholder", func(c *Config) { c.Credentials.Sifre = "BURAYA_SIFRE_YAZIN" }, "GSBWIFI_SIFRE ayarlı değil"},
		{"interval", func(c *Config) { c.CheckInterval = 4 * time.Second }, "check_interval"},
		{"http login", func(c *Config) { c.Portal.LoginURL = "http://wifi.gsb.gov.tr/login" }, "https kullanmalı"},
		{"bad test url", func(c *Config) { c.Portal.TestURL = "not a url" }, "portal.test_url"},
		{"empty field", func(c *Config) { c.Portal.UsernameField = " " }, "username_field"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base()
			tc.mutate(cfg)
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q in error, got %v", tc.want, err)
			}
		})
	}
}

func TestSecretsAndWarnings(t *testing.T) {
	root := t.TempDir()
	paths := NewPathsFor(root)
	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.EnvFile, []byte("GSBWIFI_SIFRE=x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := Defaults()
	cfg.Paths = paths
	cfg.Credentials = Credentials{TCKimlik: logx.Secret(validTC), Sifre: logx.Secret(testPassword)}

	secrets := cfg.Secrets()
	if len(secrets) != 2 {
		t.Fatalf("expected two secrets, got %v", secrets)
	}
	if runtime.GOOS == "windows" {
		return // permission bits are not ACLs; Windows warnings live in internal/cli.
	}
	if warnings := cfg.Warnings(); len(warnings) != 1 || !strings.Contains(warnings[0], "readable by other users") {
		t.Fatalf("expected permission warning, got %v", warnings)
	}
}

func TestAutoUpdateSetting(t *testing.T) {
	paths := Paths{ConfigFile: filepath.Join(t.TempDir(), "config.yaml")}
	load := func(environ ...string) bool {
		t.Helper()
		cfg, err := Load(LoadOptions{Paths: &paths, Environ: append([]string{}, environ...)})
		if err != nil {
			t.Fatal(err)
		}
		return cfg.AutoUpdate
	}
	if !load() || load("GSBWIFI_AUTO_UPDATE=false") {
		t.Fatal("auto_update must be on by default and off with GSBWIFI_AUTO_UPDATE=false")
	}
	if _, err := SetConfigKey(paths.ConfigFile, "auto_update", "false"); err != nil {
		t.Fatal(err)
	}
	if load() || !load("GSBWIFI_AUTO_UPDATE=true") {
		t.Fatal("config.yaml must turn it off and the environment must win")
	}
	// Changing another key keeps it.
	if _, err := SetConfigKey(paths.ConfigFile, "check_interval", "30"); err != nil {
		t.Fatal(err)
	}
	if load() {
		t.Fatal("auto_update was lost by another edit")
	}
	if _, err := Load(LoadOptions{Paths: &paths, Environ: []string{"GSBWIFI_AUTO_UPDATE=belki"}}); err == nil {
		t.Fatal("expected an error for an invalid GSBWIFI_AUTO_UPDATE value")
	} else if !strings.Contains(err.Error(), "true veya false") || !strings.Contains(err.Error(), "gsbwifi-alive settings set auto_update true") {
		t.Fatalf("unexpected GSBWIFI_AUTO_UPDATE error: %v", err)
	}
}

func TestUpdateCheckSetting(t *testing.T) {
	root := t.TempDir()
	paths := NewPathsFor(root)
	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(LoadOptions{Paths: &paths, Environ: []string{"GSBWIFI_UPDATE_CHECK=false"}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UpdateCheck {
		t.Fatal("GSBWIFI_UPDATE_CHECK=false must disable update checks")
	}

	if !Defaults().UpdateCheck {
		t.Fatal("update checks must default to enabled")
	}

	if _, err := Load(LoadOptions{Paths: &paths, Environ: []string{"GSBWIFI_UPDATE_CHECK=belki"}}); err == nil {
		t.Fatal("expected an error for an invalid GSBWIFI_UPDATE_CHECK value")
	} else if !strings.Contains(err.Error(), "true veya false") || !strings.Contains(err.Error(), "gsbwifi-alive settings set update_check true") {
		t.Fatalf("unexpected GSBWIFI_UPDATE_CHECK error: %v", err)
	}
}

func TestParseDotEnvValue(t *testing.T) {
	cases := map[string]string{
		`"a b"`:           "a b",
		`'a b'`:           "a b",
		`"abc" # note`:    "abc",
		`'abc' # note`:    "abc",
		`"a\"b" # quoted`: `a"b`,
		`plain # yorum`:   "plain",
		`"line\nnext"`:    "line\nnext",
	}
	for input, want := range cases {
		if got := parseDotEnvValue(input); got != want {
			t.Errorf("parseDotEnvValue(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNewPathsFor(t *testing.T) {
	paths := NewPathsFor("/tmp/root")
	if paths.EnvFile != filepath.Join("/tmp/root", "config", ".env") {
		t.Fatalf("unexpected env file: %s", paths.EnvFile)
	}
	if paths.LogDir != filepath.Join("/tmp/root", "state", "logs") {
		t.Fatalf("unexpected log dir: %s", paths.LogDir)
	}
}

func TestCredentialsNeverFormatPlainValues(t *testing.T) {
	creds := Credentials{TCKimlik: logx.Secret(validTC), Sifre: logx.Secret(testPassword)}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		out := fmt.Sprintf(verb, creds)
		if strings.Contains(out, validTC) || strings.Contains(out, testPassword) {
			t.Fatalf("%s leaked credentials: %q", verb, out)
		}
	}
	if creds.TCKimlik.Reveal() != validTC || creds.Sifre.Reveal() != testPassword {
		t.Fatal("Reveal must return the original values")
	}
}
