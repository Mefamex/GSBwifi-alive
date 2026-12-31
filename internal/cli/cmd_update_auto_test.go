package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
	"github.com/Mefamex/GSBwifi-alive/internal/supervisor"
	"github.com/Mefamex/GSBwifi-alive/internal/update"
)

func TestGuardUpdateTranslatesInternalCodes(t *testing.T) {
	isolateEnvironment(t)
	var stdout, stderr bytes.Buffer
	for internal, public := range map[int]int{
		exitOK: exitOK, exitError: exitError, supervisor.ExitAlreadyRunning: exitError, supervisor.ExitConfig: exitError,
	} {
		if got := guardUpdate("", func() int { return internal }, &stdout, &stderr); got != public {
			t.Errorf("code %d became %d, want %d", internal, got, public)
		}
	}
	t.Setenv("GSBWIFI_SUPERVISED", "1")
	if got := guardUpdate("", func() int { return supervisor.ExitAlreadyRunning }, &stdout, &stderr); got != supervisor.ExitAlreadyRunning {
		t.Errorf("a supervised run must pass its code to the supervisor, got %d", got)
	}
}

func TestInvalidSettingsNeverCountAgainstUpdate(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	withVersion(t, "v0.9.2")
	pending := filepath.Join(stateDir, "update-pending.json")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pending, []byte(`{"from_version":"v0.9.1","to_version":"v0.9.2","binary":"x","backup":"x.old-0.9.1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("check_interval: soon\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	for range 4 {
		if code := cmdRun([]string{"--config", configPath}, &stdout, &stderr); code != exitError {
			t.Fatalf("exit %d", code)
		}
	}
	if p, ok := update.LoadPending(stateDir); !ok || p.Starts != 0 {
		t.Fatalf("invalid settings counted as failed starts: %+v %v", p, ok)
	}
	t.Setenv("GSBWIFI_SUPERVISED", "1")
	if code := cmdRun([]string{"--config", configPath}, &stdout, &stderr); code != supervisor.ExitConfig {
		t.Fatalf("supervised run: exit %d", code)
	}
}

func TestMistypedFlagNeverCountsAgainstUpdate(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	withVersion(t, "v0.9.2")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	record := `{"from_version":"v0.9.1","to_version":"v0.9.2","binary":"x","backup":"x.old-0.9.1"}`
	if err := os.WriteFile(filepath.Join(stateDir, "update-pending.json"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	for _, args := range [][]string{{"--log-level", "inof"}, {"--log-levle", "info"}, {"--log-level", "inof"}} {
		if code := cmdRun(append(args, "--config", configPath), &stdout, &stderr); code != exitError {
			t.Fatalf("%v: exit %d", args, code)
		}
	}
	if p, ok := update.LoadPending(stateDir); !ok || p.Starts != 0 {
		t.Fatalf("typing errors counted as failed starts: %+v %v", p, ok)
	}
}

// The rollback record, the undo and its log line must work with --config, also
// when the default config.yaml is broken.
func TestRollbackWithOtherConfigFile(t *testing.T) {
	defaultConfig, _ := setupRunEnvironment(t, "")
	withVersion(t, "v0.9.2")
	dir := t.TempDir()
	other := filepath.Join(dir, "other.yaml")
	program := filepath.Join(dir, "program")
	text, err := os.ReadFile(defaultConfig)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := resolvePaths(other)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.StateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(update.Pending{From: "v0.9.1", To: "v0.9.2", Binary: program, Backup: program + ".old-0.9.1", Starts: 2})
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string]string{
		other: string(text), defaultConfig: "check_interval: soon\n", program: "new", program + ".old-0.9.1": "old",
		filepath.Join(paths.StateDir, "update-pending.json"): string(record),
	} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := cmdRun([]string{"--config", other}, &stdout, &stderr); code != exitError || !strings.Contains(stderr.String(), "v0.9.1 sürümüne dönüldü") {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if got, _ := os.ReadFile(program); string(got) != "old" {
		t.Fatalf("program is %q", got)
	}
	log, err := os.ReadFile(filepath.Join(paths.LogDir, "gsbwifi-alive.log"))
	if err != nil || !strings.Contains(string(log), "update_rolled_back") {
		t.Fatalf("rollback is not in the log: %v %s", err, log)
	}
}

func TestSelfTestSettings(t *testing.T) {
	configPath, _ := setupRunEnvironment(t, "")
	var stdout, stderr bytes.Buffer
	args := []string{"self-test", "--json", "--settings", "--config", configPath}
	if code := run(args, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), `"settings"`) {
		t.Fatalf("exit %d: %s%s", code, stdout.String(), stderr.String())
	}
	if err := os.WriteFile(configPath, []byte("check_interval: soon\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run(args, &stdout, &stderr); code != exitError {
		t.Fatalf("invalid settings accepted: exit %d", code)
	}
}

func TestRestartNeedsValidSettings(t *testing.T) {
	configPath, _ := setupRunEnvironment(t, "")
	if err := os.WriteFile(configPath, []byte("check_interval: soon\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if waitForRestart(ctx, configPath, func() bool { return true }) || ctx.Err() == nil {
		t.Fatal("must keep waiting while the settings are invalid")
	}
}

func TestSecondRunStillExits1(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	first := startRun("--config", configPath)
	meta := waitForInstance(t, stateDir, "")
	second := startRun("--config", configPath)
	if code := second.wait(t); code != exitError || !strings.Contains(second.stderr.String(), "zaten çalışıyor") {
		t.Fatalf("second run: exit %d, stderr %s", code, second.stderr.String())
	}
	requestStop(t, stateDir, meta.InstanceID)
	first.wait(t)
}

// While an update restarts the program nobody holds the lock for a moment.
// `stop` must end the next version instead of answering "not running".
func TestStopDuringUpdateRestart(t *testing.T) {
	configPath, stateDir := setupRunEnvironment(t, "")
	first := startRun("--config", configPath)
	requestStop(t, stateDir, waitForInstance(t, stateDir, "").InstanceID)
	first.wait(t)

	plugin.BeginRestart(stateDir)
	next := make(chan *runResult, 1)
	go func() {
		time.Sleep(300 * time.Millisecond)
		next <- startRun("--config", configPath)
	}()
	var stdout, stderr bytes.Buffer
	if code := cmdStop(nil, &stdout, &stderr); code != exitOK {
		t.Fatalf("stop: exit %d, %s%s", code, stdout.String(), stderr.String())
	}
	if code := (<-next).wait(t); code != exitOK {
		t.Fatalf("next version: exit %d", code)
	}
	if plugin.Restarting(stateDir) {
		t.Fatal("restart mark must be gone once the next version holds the lock")
	}
}

func TestLogUpdateErrorDoesNotLeakRawError(t *testing.T) {
	rawPath := "/opt/gsbwifi-test/bin/gsbwifi-alive"
	rawURL := "https://example.invalid/token=supersecret"
	cases := []struct {
		name       string
		err        error
		wantCode   string
		wantReason string
	}{
		{"rejected checksum", fmt.Errorf("%w: sha256 mismatch for %s", update.ErrRejected, rawPath), "update_rejected", "checksum_mismatch"},
		{"rejected generic", fmt.Errorf("%w: bad manifest at %s", update.ErrRejected, rawURL), "update_rejected", "rejected"},
		{"http", fmt.Errorf("GET %s: status 503", rawURL), "update_failed", "http_error"},
		{"fallback", errors.New("raw system error at " + rawPath + " " + rawURL), "update_failed", "update_error"},
	}
	for _, tc := range cases {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		logUpdateError(logger, "v0.9.9", tc.err)
		line := buf.String()
		if !strings.Contains(line, "error_code="+tc.wantCode) || !strings.Contains(line, "reason="+tc.wantReason) {
			t.Errorf("%s: unexpected log line %q", tc.name, line)
		}
		if strings.Contains(line, "detail=") || strings.Contains(line, rawPath) || strings.Contains(line, rawURL) {
			t.Errorf("%s: raw error leaked in log line %q", tc.name, line)
		}
	}
}

func TestSelfTestCommand(t *testing.T) {
	isolateEnvironment(t)
	withVersion(t, "v1.2.3")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"self-test", "--json"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	var report struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || !report.OK || report.Version != "v1.2.3" {
		t.Fatalf("report %s: %v", stdout.String(), err)
	}
}
