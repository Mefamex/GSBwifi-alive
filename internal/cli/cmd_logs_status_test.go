package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func TestTailLogLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	if err := os.WriteFile(path, []byte("a\nb\nc\nd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		count int
		want  string
	}{
		{2, "c|d"},
		{4, "a|b|c|d"},
		{100, "a|b|c|d"},
		{0, "a|b|c|d"},  // non-positive falls back to 20
		{-3, "a|b|c|d"}, // non-positive falls back to 20
	}
	for _, c := range cases {
		lines, err := tailLogLines(path, c.count)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(lines, "|"); got != c.want {
			t.Errorf("count %d: got %q, want %q", c.count, got, c.want)
		}
	}
	if _, err := tailLogLines(filepath.Join(t.TempDir(), "none"), 5); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file error = %v, want ErrNotExist", err)
	}
}

func TestLogsCommandTailAndMissingFile(t *testing.T) {
	isolateEnvironment(t)
	paths, err := resolvePaths("")
	if err != nil {
		t.Fatal(err)
	}

	code, out, errOut := runCLI("logs")
	if code != exitOK || errOut != "" || !strings.Contains(out, "(henüz log dosyası yok)") {
		t.Fatalf("no log: exit=%d out=%q err=%q", code, out, errOut)
	}

	if err := os.MkdirAll(paths.LogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(paths.LogDir, logx.LogFileName)
	if err := os.WriteFile(logFile, []byte("one\ntwo\nthree\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLI("logs", "--tail", "2")
	if code != exitOK {
		t.Fatalf("exit=%d", code)
	}
	if !strings.Contains(out, "log_dir: "+paths.LogDir) || strings.Contains(out, "one") || !strings.Contains(out, "two\nthree\n") {
		t.Fatalf("tail output wrong:\n%s", out)
	}
}

func TestLogsExportNeedsConfirmationWhenNotInteractive(t *testing.T) {
	isolateEnvironment(t)
	if stdinIsTerminal() {
		t.Skip("stdin is a terminal")
	}
	code, out, errOut := runCLI("logs", "--export")
	if code != exitError || out != "" || !strings.Contains(errOut, "--yes gerekir") {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusNeverRanAndJSON(t *testing.T) {
	isolateEnvironment(t)
	code, out, _ := runCLI("status")
	if code != exitOK || !strings.Contains(out, "Henüz hiç çalıştırılmadı") {
		t.Fatalf("exit=%d out=%q", code, out)
	}
	code, out, _ = runCLI("status", "--json")
	if code != exitOK || !strings.Contains(out, `"state": "disconnected"`) || !strings.Contains(out, `"quota_packages": []`) {
		t.Fatalf("json exit=%d out=%q", code, out)
	}
}

func TestStatusReportsSavedState(t *testing.T) {
	isolateEnvironment(t)
	paths, err := resolvePaths("")
	if err != nil {
		t.Fatal(err)
	}
	st := plugin.NewStatus("test")
	st.State = plugin.StateLoginFailed
	st.LastError = "invalid_credentials"
	st.LastCheckAt = time.Now().UTC().Format(time.RFC3339)
	st.Details.PID = os.Getpid()
	if err := plugin.WriteStatus(paths.StateDir, st); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("status")
	if code != exitOK || errOut != "" {
		t.Fatalf("exit=%d err=%q", code, errOut)
	}
	for _, want := range []string{"durum          login_failed", "son hata       invalid_credentials", "settings set"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestStatusFailsOnCorruptStateFile(t *testing.T) {
	isolateEnvironment(t)
	paths, err := resolvePaths("")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.StateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plugin.StatusPath(paths.StateDir), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("status")
	if code != exitError || out != "" || !strings.Contains(errOut, "parse status") {
		t.Fatalf("exit=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusExitCode(t *testing.T) {
	cases := map[string]int{
		plugin.StateConnected:       exitOK,
		plugin.StateLoginFailed:     exitLoginFail,
		plugin.StateCaptchaRequired: exitLoginFail,
		plugin.StateDisconnected:    exitDisconnect,
		"something_else":            exitDisconnect,
	}
	for state, want := range cases {
		if got := statusExitCode(plugin.Status{State: state}); got != want {
			t.Errorf("%s: got %d, want %d", state, got, want)
		}
	}
}
