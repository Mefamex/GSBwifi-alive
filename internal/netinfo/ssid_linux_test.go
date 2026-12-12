//go:build linux

package netinfo

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestParseNMCLIActiveSSID(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"active standard", "no:OtherNet\nyes:GSBWIFI\n", "GSBWIFI"},
		{"escaped colon", "yes:Cafe\\:5G\n", "Cafe:5G"},
		{"hidden placeholder", "yes:--\n", ""},
		{"no active network", "no:GSBWIFI\nno:Guest\n", ""},
		{"crlf endings", "no:A\r\nyes:GSBWIFI\r\n", "GSBWIFI"},
	}
	for _, tc := range cases {
		if got := parseNMCLIActiveSSID(tc.in); got != tc.want {
			t.Errorf("%s: parseNMCLIActiveSSID = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestParseIWLinkSSID(t *testing.T) {
	out := "Connected to aa:bb:cc:dd:ee:ff (on wlan0)\n\tSSID: GSBWIFI\n\tfreq: 5180\n"
	if got := parseIWLinkSSID(out); got != "GSBWIFI" {
		t.Fatalf("parseIWLinkSSID = %q, want GSBWIFI", got)
	}
	if got := parseIWLinkSSID("Not connected.\n"); got != "" {
		t.Fatalf("parseIWLinkSSID(disconnected) = %q, want empty", got)
	}
}

func TestPlatformCurrentSSIDWithFakeTools(t *testing.T) {
	binDir := t.TempDir()
	// Fake nmcli checks LC_ALL=C and returns active SSID.
	nmcliScript := "#!/bin/sh\nif [ \"$LC_ALL\" != \"C\" ]; then exit 2; fi\nprintf 'no:Other\\nyes:GSBWIFI\\n'\n"
	if err := os.WriteFile(filepath.Join(binDir, "nmcli"), []byte(nmcliScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	got, err := platformCurrentSSID(context.Background())
	if err != nil {
		t.Fatalf("platformCurrentSSID(nmcli): %v", err)
	}
	if got != "GSBWIFI" {
		t.Fatalf("got %q, want GSBWIFI", got)
	}

	// If nmcli returns nothing, iwgetid fallback is used with LC_ALL=C.
	if err := os.WriteFile(filepath.Join(binDir, "nmcli"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	iwgetidScript := "#!/bin/sh\nif [ \"$LC_ALL\" != \"C\" ]; then exit 2; fi\nprintf 'GSBWIFI-FALLBACK\\n'\n"
	if err := os.WriteFile(filepath.Join(binDir, "iwgetid"), []byte(iwgetidScript), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err = platformCurrentSSID(context.Background())
	if err != nil {
		t.Fatalf("platformCurrentSSID(iwgetid): %v", err)
	}
	if got != "GSBWIFI-FALLBACK" {
		t.Fatalf("got %q, want GSBWIFI-FALLBACK", got)
	}
}
