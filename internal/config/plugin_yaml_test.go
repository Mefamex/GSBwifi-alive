package config

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestPluginYAMLMatchesProgramContract(t *testing.T) {
	data, err := os.ReadFile("../../plugin.yaml")
	if err != nil {
		t.Fatalf("read plugin.yaml: %v", err)
	}
	var doc struct {
		Platforms    []string `yaml:"platforms"`
		ConfigSchema map[string]struct {
			Type string `yaml:"type"`
		} `yaml:"config_schema"`
		Actions []struct {
			ID  string   `yaml:"id"`
			Cmd []string `yaml:"cmd"`
		} `yaml:"actions"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse plugin.yaml: %v", err)
	}

	if len(doc.Platforms) != 1 || doc.Platforms[0] != "linux" {
		t.Fatalf("platforms must be [linux] until real-device tests exist, got %v", doc.Platforms)
	}

	known := map[string]bool{}
	for _, key := range KnownEnvKeys() {
		known[key] = true
	}
	for key := range doc.ConfigSchema {
		if !known[key] {
			t.Errorf("config_schema key %q is not read by config.Load", key)
		}
	}

	for _, action := range doc.Actions {
		if action.ID != "export-logs" {
			continue
		}
		hasYes := false
		for _, arg := range action.Cmd {
			if arg == "--yes" {
				hasYes = true
			}
		}
		if !hasYes {
			t.Error("export-logs action must pass --yes for non-interactive runs")
		}
	}
}

// plugin.yaml must announce the newest release recorded in CHANGELOG.md so
// NerveDispatch shows the same version the binary reports.
func TestPluginYAMLVersionMatchesChangelog(t *testing.T) {
	data, err := os.ReadFile("../../plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version string `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if release := newestRelease(t); doc.Version != release {
		t.Fatalf("plugin.yaml version %q != newest CHANGELOG release %q", doc.Version, release)
	}
}

// The Windows executable's version resource must announce the same release.
func TestVersionInfoMatchesChangelog(t *testing.T) {
	data, err := os.ReadFile("../../cmd/gsbwifi-alive/versioninfo.json")
	if err != nil {
		t.Fatal(err)
	}
	type number struct{ Major, Minor, Patch, Build int }
	var doc struct {
		FixedFileInfo  struct{ FileVersion, ProductVersion number }
		StringFileInfo struct{ FileVersion, ProductVersion string }
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	release := newestRelease(t)
	format := func(n number) string { return fmt.Sprintf("%d.%d.%d", n.Major, n.Minor, n.Patch) }
	for field, got := range map[string]string{
		"FixedFileInfo.FileVersion":     format(doc.FixedFileInfo.FileVersion),
		"FixedFileInfo.ProductVersion":  format(doc.FixedFileInfo.ProductVersion),
		"StringFileInfo.FileVersion":    doc.StringFileInfo.FileVersion,
		"StringFileInfo.ProductVersion": doc.StringFileInfo.ProductVersion,
	} {
		if got != release {
			t.Errorf("versioninfo.json %s %q != newest CHANGELOG release %q", field, got, release)
		}
	}
}

// newestRelease returns the newest released version in CHANGELOG.md; an
// Unreleased heading above it does not count.
func newestRelease(t *testing.T) string {
	t.Helper()
	changelog, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?m)^## \d{4}-\d{2}-\d{2} \| v(\d+\.\d+\.\d+) \|`).FindSubmatch(changelog)
	if match == nil {
		t.Fatal("CHANGELOG.md has no released version heading")
	}
	return string(match[1])
}
