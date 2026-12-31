package logx

import (
	"strings"
	"testing"
)

func TestStripANSIRemovesC1ControlAndBidi(t *testing.T) {
	in := "ok\u009b31mRED\r\b\u202eEVIL\u2066TEST\u2069"
	got := StripANSI(in)
	if strings.ContainsAny(got, "\u009b\r\b\u202e\u2066\u2069") {
		t.Fatalf("StripANSI leaked unsafe rune: %q", got)
	}
	if !strings.Contains(got, "okRED") || !strings.Contains(got, "EVILTEST") {
		t.Fatalf("unexpected stripped string: %q", got)
	}
}
