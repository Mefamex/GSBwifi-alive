//go:build linux

package netinfo

import "testing"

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
