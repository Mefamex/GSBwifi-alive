package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeTestFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Nested checkouts must not be walked, relative to the walk root.
func TestRepoMarkdownSkipsNestedCheckouts(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "README.md"))
	writeTestFile(t, filepath.Join(root, "docs", "NOTES.md"))
	writeTestFile(t, filepath.Join(root, "docs", "archive", "old.md"))
	writeTestFile(t, filepath.Join(root, ".claude", "worktrees", "a", "docs", "NOTES.md"))
	writeTestFile(t, filepath.Join(root, "other", "copy", "README.md"))
	writeTestFile(t, filepath.Join(root, "other", "copy", ".git"))

	got := repoMarkdown(t, root)
	slices.Sort(got)
	want := []string{"README.md", "docs/NOTES.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("repoMarkdown = %v, want %v", got, want)
	}
}

// A checkout that itself lives under .claude/worktrees (with a .git file, as
// git worktrees have) must still be walked from its own root.
func TestRepoMarkdownWorksInsideWorktreePath(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".claude", "worktrees", "agent-x")
	writeTestFile(t, filepath.Join(root, ".git"))
	writeTestFile(t, filepath.Join(root, "README.md"))
	writeTestFile(t, filepath.Join(root, "docs", "TODO.md"))
	writeTestFile(t, filepath.Join(root, ".claude", "worktrees", "old", "README.md"))

	got := repoMarkdown(t, root)
	slices.Sort(got)
	want := []string{"README.md", "docs/TODO.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("repoMarkdown = %v, want %v", got, want)
	}
}
