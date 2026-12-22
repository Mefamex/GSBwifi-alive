package fsutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dirNames(t *testing.T, dir string) []string {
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

// The temporary file is created next to the target, so a missing parent
// directory is reported and nothing is created.
func TestWriteFileAtomicMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "state.json")
	err := WriteFileAtomic(path, []byte("x"), 0o600)
	if err == nil {
		t.Fatal("expected an error for a missing directory")
	}
	if !strings.Contains(err.Error(), "create temporary file") {
		t.Fatalf("error = %v, want a create temporary file error", err)
	}
	if _, statErr := os.Stat(filepath.Dir(path)); !os.IsNotExist(statErr) {
		t.Fatalf("WriteFileAtomic must not create parent directories: %v", statErr)
	}
}

// When the final replace fails (the target is a non-empty directory), the
// error is wrapped, the target is untouched and no temporary file remains.
func TestWriteFileAtomicFailedReplaceLeavesTargetAndNoTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(keep, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := WriteFileAtomic(target, []byte("new"), 0o600)
	if err == nil {
		t.Fatal("expected an error when the target is a non-empty directory")
	}
	if !strings.Contains(err.Error(), "replace target file") {
		t.Fatalf("error = %v, want a replace target file error", err)
	}
	if data, readErr := os.ReadFile(keep); readErr != nil || string(data) != "old" {
		t.Fatalf("existing target content changed: %q, %v", data, readErr)
	}
	if names := dirNames(t, dir); len(names) != 1 || names[0] != "target" {
		t.Fatalf("temporary file left behind: %v", names)
	}
}

func TestWriteFileAtomicEmptyAndRepeatedWrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	for _, content := range []string{"first", "", "third and longer"} {
		if err := WriteFileAtomic(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != content {
			t.Fatalf("content = %q, want %q", data, content)
		}
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Fatalf("unexpected files: %v", names)
	}
}
