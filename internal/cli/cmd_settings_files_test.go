package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestSettingsInitCreatesKeepsAndForceOverwrites(t *testing.T) {
	isolateEnvironment(t)
	cfg := filepath.Join(t.TempDir(), "conf", "config.yaml")

	code, out, errOut := runCLI("settings", "init", "--config", cfg)
	if code != exitOK || !strings.Contains(out, "oluşturuldu") {
		t.Fatalf("init exit=%d out=%q err=%q", code, out, errOut)
	}
	data, err := os.ReadFile(cfg)
	if err != nil || string(data) != defaultConfigYAML() {
		t.Fatalf("config.yaml not written from the template: %v", err)
	}

	if err := os.WriteFile(cfg, []byte("check_interval: 99\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLI("settings", "init", "--config", cfg)
	if code != exitOK || !strings.Contains(out, "zaten var") {
		t.Fatalf("second init exit=%d out=%q", code, out)
	}
	if data, _ := os.ReadFile(cfg); string(data) != "check_interval: 99\n" {
		t.Fatalf("init without --force overwrote the file: %q", data)
	}

	code, _, errOut = runCLI("settings", "init", "--config", cfg, "--force")
	if code != exitOK {
		t.Fatalf("init --force exit=%d err=%q", code, errOut)
	}
	if data, _ := os.ReadFile(cfg); string(data) != defaultConfigYAML() {
		t.Fatalf("init --force did not restore the template: %q", data)
	}
	for _, e := range mustReadDir(t, filepath.Dir(cfg)) {
		if strings.HasPrefix(e, ".tmp-") {
			t.Fatalf("temporary file left behind: %s", e)
		}
	}
}

func TestSettingsInitFailsWhenConfigDirIsAFile(t *testing.T) {
	isolateEnvironment(t)
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("settings", "init", "--config", filepath.Join(blocker, "config.yaml"))
	if code != exitError {
		t.Fatalf("exit=%d, want %d (out=%q)", code, exitError, out)
	}
	if !strings.Contains(errOut, "config dizini oluşturulamadı") {
		t.Fatalf("stderr = %q", errOut)
	}
}

func TestSettingsPathPrintsThreeLocations(t *testing.T) {
	isolateEnvironment(t)
	cfg := filepath.Join(t.TempDir(), "x", "config.yaml")
	code, out, errOut := runCLI("settings", "path", "--config", cfg)
	if code != exitOK || errOut != "" {
		t.Fatalf("exit=%d err=%q", code, errOut)
	}
	for _, want := range []string{"config_file  " + cfg, "env_file     " + filepath.Join(filepath.Dir(cfg), ".env"), "config_dir   " + filepath.Dir(cfg)} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestSettingsHelpAndUnknownSubcommand(t *testing.T) {
	isolateEnvironment(t)
	code, out, _ := runCLI("settings", "help")
	if code != exitOK || !strings.Contains(out, "Alt komutlar:") {
		t.Fatalf("help exit=%d out=%q", code, out)
	}
	code, out, errOut := runCLI("settings", "bogus")
	if code != exitError || out != "" {
		t.Fatalf("unknown exit=%d out=%q", code, out)
	}
	if !strings.Contains(errOut, "bilinmeyen config alt komutu: bogus") || !strings.Contains(errOut, "Alt komutlar:") {
		t.Fatalf("stderr = %q", errOut)
	}
}

func TestPathsHumanAndJSON(t *testing.T) {
	isolateEnvironment(t)
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfg, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := runCLI("paths", "--config", cfg)
	if code != exitOK || errOut != "" {
		t.Fatalf("exit=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "config.yaml  var") || !strings.Contains(out, ".env         yok") {
		t.Fatalf("existence labels wrong:\n%s", out)
	}

	code, out, errOut = runCLI("paths", "--json", "--config", cfg)
	if code != exitOK {
		t.Fatalf("json exit=%d err=%q", code, errOut)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if doc["config_file"] != cfg {
		t.Fatalf("config_file = %v, want %s", doc["config_file"], cfg)
	}
}

func TestExistsLabel(t *testing.T) {
	dir := t.TempDir()
	if got := existsLabel(""); got != "(yok)" {
		t.Fatalf("empty path = %q", got)
	}
	if got := existsLabel(filepath.Join(dir, "none")); got != "yok" {
		t.Fatalf("missing path = %q", got)
	}
	if got := existsLabel(dir); got != "var" {
		t.Fatalf("existing path = %q", got)
	}
}

func mustReadDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
