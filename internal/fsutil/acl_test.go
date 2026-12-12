package fsutil

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestICACLSArgs(t *testing.T) {
	samplePath := filepath.Join("config", "gsbwifi-alive", ".env")
	args, err := ICACLSArgs(samplePath, "testuser")
	if err != nil {
		t.Fatalf("ICACLSArgs: %v", err)
	}
	want := []string{samplePath, "/inheritance:r", "/grant:r", "testuser:R,W"}
	if !slices.Equal(args, want) {
		t.Fatalf("args = %v, want %v", args, want)
	}
	if _, err := ICACLSArgs("", "testuser"); err == nil {
		t.Fatal("expected error for empty path")
	}
	if _, err := ICACLSArgs(samplePath, "   "); err == nil {
		t.Fatal("expected error for empty username")
	}
}

func TestHardenPrivateFileACLPOSIX(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX chmod check")
	}
	p := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(p, []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := HardenPrivateFileACL(p); err != nil {
		t.Fatalf("HardenPrivateFileACL: %v", err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %04o, want 0600", got)
	}
}
