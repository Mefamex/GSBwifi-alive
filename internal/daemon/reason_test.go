package daemon

import "testing"

func TestURLPathStripsQueryFragmentAndSecrets(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "  ", want: ""},
		{name: "drops query and fragment", raw: "https://user:pass@wifi.gsb.gov.tr/portal/index.html?token=secret#frag", want: "/portal/index.html"},
		{name: "drops matrix jsessionid", raw: "https://wifi.gsb.gov.tr/index.html;jsessionid=SECRET?foo=bar", want: "/index.html"},
		{name: "root", raw: "https://wifi.gsb.gov.tr/", want: "/"},
		{name: "no path", raw: "https://wifi.gsb.gov.tr", want: ""},
		{name: "invalid", raw: "http://[::1", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := urlPath(tc.raw); got != tc.want {
				t.Fatalf("urlPath(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
	if got := sanitizeLoggedPath("/login/ok?jsessionid=SECRET#part"); got != "/login/ok" {
		t.Fatalf("sanitizeLoggedPath leaked query/fragment: %q", got)
	}
	if got := sanitizeLoggedPath("/index.html;jsessionid=SECRET"); got != "/index.html" {
		t.Fatalf("sanitizeLoggedPath leaked matrix param: %q", got)
	}
}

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
