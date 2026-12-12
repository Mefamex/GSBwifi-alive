package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mefamex/GSBwifi-alive/internal/logx"
)

func TestLogsExportSubcommandAndLevelAlias(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("APPDATA", tmp)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("XDG_STATE_HOME", tmp)

	paths, err := resolvePaths("")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.LogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.LogDir, logx.LogFileName), []byte("time=2026-12-12T10:00:00Z level=INFO msg=ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	outZip := filepath.Join(tmp, "bundle.zip")
	var out, errOut bytes.Buffer
	code := Main("test", []string{"logs", "export", "--level", "strict", "--yes", "--out", outZip}, &out, &errOut)
	if code != exitOK {
		t.Fatalf("logs export exited %d: %s", code, errOut.String())
	}
	if _, err := os.Stat(outZip); err != nil {
		t.Fatalf("expected export zip at %s: %v", outZip, err)
	}
	if !strings.Contains(out.String(), "paket oluşturuldu") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestDoctorAliasHelpAndInvocation(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Main("test", []string{"help", "doctor"}, &out, &errOut); code != exitOK {
		t.Fatalf("help doctor exited %d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "gsbwifi-alive check") {
		t.Fatalf("help doctor output unexpected: %s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Main("test", []string{"doctor", "--help"}, &out, &errOut); code != exitOK {
		t.Fatalf("doctor --help exited %d: %s", code, errOut.String())
	}
}
