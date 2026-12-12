package daemon

import "testing"

func TestURLHostStripsControlChars(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "  ", want: ""},
		{name: "normal", raw: "https://wifi.gsb.gov.tr:8443/login.html", want: "wifi.gsb.gov.tr"},
		{name: "percent-encoded-ascii-crlf-rejected", raw: "http://evil%0a%0d.example/portal", want: ""},
		{name: "percent-encoded-c1-control", raw: "http://evil%c2%85%c2%9f.example/portal", want: "evil.example"},
		{name: "capped-64-chars", raw: "https://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.example/", want: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := urlHost(tc.raw); got != tc.want {
				t.Fatalf("urlHost(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}
