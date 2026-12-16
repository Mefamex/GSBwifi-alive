package logx

import (
	"strings"
	"testing"
)

// An exported log covers networks used days ago, not only the current one.
func TestRedactHidesEverySSIDField(t *testing.T) {
	r, err := NewRedactor(RedactStandard, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.AddLiteral("ssid", "Home")
	in := strings.Join([]string{
		`msg="network changed" previous_ssid="\"Home\"" current_ssid="\"Old Phone\"" phase=ssid`,
		`current_ssid="Old Phone" target_ssid="" state=connected`,
		`current_ssid=Cafe state=connected`,
		`current_ssid=Home-5G state=connected`,
		`"current_ssid": "Old Phone", "state": "connected"`,
	}, "\n")
	out := r.Redact(in)
	for _, name := range []string{"Old", "Phone", "Cafe", "Home", "5G"} {
		if strings.Contains(out, name) {
			t.Fatalf("SSID part %q leaked:\n%s", name, out)
		}
	}
	if got := strings.Count(out, r.token("ssid", "Old Phone")); got != 3 {
		t.Fatalf("the same network must keep one token, got %d of 3:\n%s", got, out)
	}
	for _, kept := range []string{`target_ssid=""`, "phase=ssid", "state=connected", `"state": "connected"`} {
		if !strings.Contains(out, kept) {
			t.Fatalf("lost %q:\n%s", kept, out)
		}
	}
}
