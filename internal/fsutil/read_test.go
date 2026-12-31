package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileBoundedRejectsOversizeAndMatchesRegular(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "small.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFileBounded(path, 5)
	if err != nil || string(got) != "hello" {
		t.Fatalf("got %q err=%v", got, err)
	}
	if _, err := ReadFileBounded(path, 4); err == nil {
		t.Fatal("expected size-limit error")
	}
	if _, err := ReadFileBounded(dir, 1024); err == nil {
		t.Fatal("expected non-regular file error for directory")
	}
}
