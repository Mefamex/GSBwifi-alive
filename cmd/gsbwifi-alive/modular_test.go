package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainPackageOnlyContainsThinEntrypoint(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if name != "main.go" {
			t.Fatalf("cmd/gsbwifi-alive contains non-entrypoint Go file %s; move implementation into internal packages", name)
		}
	}
}

// maxProductionLines keeps every non-test Go file small enough to read and
// review in one sitting (docs/TODO.md M-12).
const maxProductionLines = 250

func oversizedGoFiles(root string, limit int) ([]string, error) {
	var oversized []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if lines := strings.Count(string(data), "\n"); lines > limit {
			oversized = append(oversized, fmt.Sprintf("%s (%d lines)", path, lines))
		}
		return nil
	})
	return oversized, err
}

func TestProductionFilesStayUnderLineLimit(t *testing.T) {
	for _, root := range []string{"../../internal", "."} {
		oversized, err := oversizedGoFiles(root, maxProductionLines)
		if err != nil {
			t.Fatal(err)
		}
		if len(oversized) > 0 {
			t.Fatalf("production Go files over %d lines; split them by concern: %v", maxProductionLines, oversized)
		}
	}
}

// The checker must really catch a violation, not silently pass.
func TestOversizedGoFilesDetectsViolation(t *testing.T) {
	dir := t.TempDir()
	big := "package x\n" + strings.Repeat("// line\n", maxProductionLines+5)
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "big_test.go"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	oversized, err := oversizedGoFiles(dir, maxProductionLines)
	if err != nil {
		t.Fatal(err)
	}
	if len(oversized) != 1 || !strings.Contains(oversized[0], "big.go") {
		t.Fatalf("expected only big.go to be reported, got %v", oversized)
	}
}
