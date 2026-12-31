package update

import (
	"strings"
	"testing"
)

func TestCheckDownloadURLHostPinningAndUserInfo(t *testing.T) {
	allowed := []string{
		"https://api.github.com/repos/Mefamex/GSBwifi-alive/releases/latest",
		"https://github.com/Mefamex/GSBwifi-alive/releases/download/v0.1.15/checksums.txt",
		"https://objects.githubusercontent.com/some/path",
		"https://release-assets.githubusercontent.com/some/path",
	}
	for _, u := range allowed {
		if err := checkDownloadURL(u, false); err != nil {
			t.Errorf("expected allowed URL %q, got %v", u, err)
		}
	}
	rejected := []string{
		"https://evil.example/payload.tar.gz",
		"https://user:pass@github.com/Mefamex/GSBwifi-alive/releases/latest",
		"https://github.com:8443/Mefamex/GSBwifi-alive/releases/latest",
		"http://github.com/Mefamex/GSBwifi-alive/releases/latest",
	}
	for _, u := range rejected {
		if err := checkDownloadURL(u, false); err == nil {
			t.Errorf("expected rejected URL %q", u)
		}
	}
}

func TestParseChecksumRejectsDuplicates(t *testing.T) {
	sum := strings.Repeat("a", 64)
	dup := sum + "  app.tar.gz\n" + sum + "  app.tar.gz\n"
	if _, err := parseChecksum(dup, "app.tar.gz"); err == nil {
		t.Fatal("expected error for duplicate checksum entry")
	}
}

func TestNewerRejectsDirtyAndMetaLatest(t *testing.T) {
	if Newer("v0.1.0", "v0.1.1-dirty") {
		t.Fatal("must reject -dirty release")
	}
	if Newer("v0.1.0", "v0.1.1+meta") {
		t.Fatal("must reject +meta release")
	}
}

func TestSanitizeReleaseURL(t *testing.T) {
	if got := sanitizeReleaseURL("https://evil.example/x", "v0.2.0"); got != "https://github.com/Mefamex/GSBwifi-alive/releases/tag/v0.2.0" {
		t.Fatalf("unexpected fallback URL: %q", got)
	}
	if got := sanitizeReleaseURL("https://github.com/Mefamex/GSBwifi-alive/releases/tag/v0.2.0\r\n", "v0.2.0"); got != "https://github.com/Mefamex/GSBwifi-alive/releases/tag/v0.2.0" {
		t.Fatalf("unexpected cleaned URL: %q", got)
	}
}
