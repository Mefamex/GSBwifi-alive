package logx

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsoleIsCompactAndFileKeepsFullRecord(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer
	logger, closeLog, err := Setup(SetupOptions{Dir: dir, Version: "1.2.3", Component: "run", Stderr: &console})
	if err != nil {
		t.Fatal(err)
	}
	logger.Warn("connectivity check failed", "cycle_id", "cycle-4", "duration_ms", 0,
		"reason", "connection_refused", "http_status", 0, "error", "a\nb\x1b[2J", "raw", "x\x9b")
	logger.Warn("connectivity cycle", "state", "disconnected")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}

	got := console.String()
	_, body, _ := strings.Cut(got, "  ")
	want := "UYARI  connectivity check failed\n" +
		"    reason  connection_refused\n" +
		"    error   \"a\\nb\\x1b[2J\"\n" +
		"    raw     \"x\\x9b\"\n"
	if body != want {
		t.Fatalf("console = %q, want time plus %q", got, want)
	}

	file := readFile(t, dir)
	for _, field := range []string{"level=WARN", "version=1.2.3", "cycle_id=cycle-4", "msg=\"connectivity cycle\""} {
		if !strings.Contains(file, field) {
			t.Fatalf("log file lost %q: %s", field, file)
		}
	}
}

func TestVerboseConsoleKeepsSummary(t *testing.T) {
	var console bytes.Buffer
	logger, _, err := Setup(SetupOptions{Verbose: true, Level: slog.LevelDebug, Stderr: &console})
	if err != nil {
		t.Fatal(err)
	}
	logger.WithGroup("g").Info("connectivity cycle", "state", "connected")
	if got := console.String(); !strings.Contains(got, "BİLGİ  connectivity cycle\n") || !strings.Contains(got, "    g.state  connected\n") || !strings.Contains(got, "    os       ") {
		t.Fatalf("console = %q", got)
	}
}

func readFile(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, LogFileName))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
