package open

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Open starts the platform file manager, which a test must never do. The
// launcher binary is replaced by a recorder placed first on PATH, so the test
// proves which program is started and with which argument, without opening
// anything on the real desktop.
func TestOpenStartsPlatformLauncherWithPath(t *testing.T) {
	var name string
	switch runtime.GOOS {
	case "linux":
		name = "xdg-open"
	case "darwin":
		name = "open"
	default:
		t.Skip("launcher is not replaceable by a PATH stub on " + runtime.GOOS)
	}

	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args.txt")
	script := "#!/bin/sh\nprintf '%s' \"$1\" > \"" + log + "\"\n"
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	target := filepath.Join(t.TempDir(), "dir with spaces")
	if err := Open(target); err != nil {
		t.Fatalf("Open: %v", err)
	}
	// Start does not wait for the child; poll for the recorded argument.
	waitForFile(t, log, target)
}

// With no launcher on PATH, Open reports an error instead of panicking.
func TestOpenReportsMissingLauncher(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("PATH lookup behaviour differs on " + runtime.GOOS)
	}
	t.Setenv("PATH", t.TempDir())
	if err := Open(t.TempDir()); err == nil {
		t.Fatal("expected an error when the launcher is not installed")
	}
}
