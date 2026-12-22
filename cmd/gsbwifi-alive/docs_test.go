package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const templateLink = "<!-- Template: https://github.com/Mefamex/mfmx-project-conventions"

// repoMarkdown returns every Markdown file in the repository, relative to
// root, except the archive (historical copies are not kept in step) and
// nested checkouts (.claude/worktrees and any sub-directory with its own
// .git), whose old copies of the docs are not this repository's docs. Paths
// are judged relative to root, so a checkout that itself lives under
// .claude/worktrees is still walked.
func repoMarkdown(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch rel {
			case ".git", "dist", "docs/archive", ".claude/worktrees":
				return filepath.SkipDir
			}
			if rel != "." {
				if _, statErr := os.Lstat(filepath.Join(path, ".git")); statErr == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		private := strings.Contains(rel, ".local.") && !strings.Contains(rel, ".example.")
		if strings.HasSuffix(rel, ".md") && !private {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestDocsHaveNoLongDashAndValidRelativeLinks(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	for _, rel := range repoMarkdown(t, root) {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.Contains(text, "—") {
			t.Errorf("%s contains a long dash; use '-'", rel)
		}
		dir := filepath.Dir(filepath.Join(root, filepath.FromSlash(rel)))
		for _, match := range markdownLinkPattern.FindAllStringSubmatch(text, -1) {
			target := strings.TrimSpace(match[1])
			if strings.Contains(target, " ") {
				target = strings.Fields(target)[0]
			}
			target = strings.Split(strings.Split(target, "#")[0], "?")[0]
			if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if !strings.HasPrefix(target, ".") && !strings.Contains(target, "/") && !strings.Contains(target, ".") {
				continue
			}
			if strings.HasPrefix(target, "/") {
				t.Errorf("%s: absolute link %q", rel, match[1])
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(target))); err != nil {
				t.Errorf("%s: relative link %q does not exist", rel, match[1])
			}
		}
	}
}

func TestCoreDocsCarryTemplateLink(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	for _, rel := range []string{
		"CHANGELOG.md", "docs/ASK.md", "docs/NOTES.md", "docs/STRUCTURE.md",
		"docs/TODO.md", "docs/TODO.DONE.md", "docs/NOTES.local.example.md",
		"docs/ASKED/_TEMPLATE.md", "docs/features/README.md", "docs/features/_TEMPLATE.md",
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), templateLink) {
			t.Errorf("%s lacks the template link comment", rel)
		}
	}
}

var featureRowPattern = regexp.MustCompile(`(?m)^\| \[[^\]]+\]\(\./([a-z0-9-]+\.md)\) \|`)

func TestFeatureIndexListsEveryFeatureDoc(t *testing.T) {
	dir := filepath.Clean(filepath.Join("..", "..", "docs", "features"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".md") && name != "README.md" && name != "_TEMPLATE.md" && !strings.HasSuffix(name, ".local.md") {
			files = append(files, name)
		}
	}
	index, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, m := range featureRowPattern.FindAllStringSubmatch(string(index), -1) {
		rows = append(rows, m[1])
	}
	slices.Sort(files)
	slices.Sort(rows)
	if !slices.Equal(files, rows) {
		t.Fatalf("feature files %v, index rows %v", files, rows)
	}
}

func TestDecidedGateLinksEveryASKEDRecord(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	entries, err := os.ReadDir(filepath.Join(root, "docs", "ASKED"))
	if err != nil {
		t.Fatal(err)
	}
	ask, err := os.ReadFile(filepath.Join(root, "docs", "ASK.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if name == "_TEMPLATE.md" || !strings.HasSuffix(name, ".md") {
			continue
		}
		if !strings.Contains(string(ask), "(./ASKED/"+name+")") {
			t.Errorf("docs/ASK.md Decided Gate does not link ASKED/%s", name)
		}
	}
}
