package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPortalTestURLsYAMLAndEnvAndValidate(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	yamlContent := `
portal:
  test_url: "http://connectivitycheck.gstatic.com/generate_204"
  test_urls:
    - "http://connectivitycheck.gstatic.com/generate_204"
    - "http://detectportal.firefox.com/success.txt"
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(LoadOptions{ConfigFile: cfgPath, Environ: []string{}})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []string{
		"http://connectivitycheck.gstatic.com/generate_204",
		"http://detectportal.firefox.com/success.txt",
	}
	if !slices.Equal(loaded.Portal.EffectiveTestURLs(), want) {
		t.Fatalf("EffectiveTestURLs = %v, want %v", loaded.Portal.EffectiveTestURLs(), want)
	}

	// Env override
	loadedEnv, err := Load(LoadOptions{
		ConfigFile: cfgPath,
		Environ:    []string{"GSBWIFI_TEST_URLS=http://example.invalid/generate_204, http://example.invalid/connecttest.txt"},
	})
	if err != nil {
		t.Fatalf("Load env: %v", err)
	}
	wantEnv := []string{"http://example.invalid/generate_204", "http://example.invalid/connecttest.txt"}
	if !slices.Equal(loadedEnv.Portal.EffectiveTestURLs(), wantEnv) {
		t.Fatalf("env EffectiveTestURLs = %v, want %v", loadedEnv.Portal.EffectiveTestURLs(), wantEnv)
	}

	// Invalid URL in test_urls fails Validate
	loadedEnv.Credentials.TCKimlik = "10000000146"
	loadedEnv.Credentials.Sifre = "ValidPass1"
	loadedEnv.Portal.TestURLs = []string{"ftp://bad.example/file"}
	if err := loadedEnv.Validate(); err == nil {
		t.Fatal("Validate should reject non-http(s) URL in portal.test_urls")
	}
}
