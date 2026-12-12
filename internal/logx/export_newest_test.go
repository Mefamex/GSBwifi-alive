package logx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestReadLogFilesPrefersNewestWhenBudgetExceeded(t *testing.T) {
	dir := t.TempDir()
	// Create an old rotation (100 bytes) and a newer active log (40 bytes).
	oldData := strings.Repeat("O", 100) + "\n"
	newData := "ACTIVE_LATEST_ERROR_LINE\n"
	if err := os.WriteFile(filepath.Join(dir, LogFileName+".2"), []byte(oldData), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, LogFileName), []byte(newData), 0o600); err != nil {
		t.Fatal(err)
	}

	// Budget of 50 bytes must keep the full active log and only the tail of .2,
	// returned in chronological order (.2 first, active log last).
	files, err := readLogFiles(dir, 50)
	if err != nil {
		t.Fatalf("readLogFiles: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("len(files) = %d, want 2", len(files))
	}
	if files[0].Name != LogFileName+".2" || files[1].Name != LogFileName {
		t.Fatalf("order = [%s, %s], want [%s.2, %s]", files[0].Name, files[1].Name, LogFileName, LogFileName)
	}
	if string(files[1].Content) != newData {
		t.Fatalf("active log content = %q, want %q", string(files[1].Content), newData)
	}
}

func TestTruncateUTF8PreservesValidRunes(t *testing.T) {
	// 'ş' is 2 bytes in UTF-8; cutting at an odd byte boundary must not split it.
	s := strings.Repeat("ş", 10) // 20 bytes
	got := truncateUTF8(s, 5)
	if !utf8.ValidString(got) {
		t.Fatalf("truncateUTF8 produced invalid UTF-8: %q", got)
	}
	if len(got) > 5 || got != "şş" {
		t.Fatalf("truncateUTF8(%q, 5) = %q (len %d), want %q", s, got, len(got), "şş")
	}
}
