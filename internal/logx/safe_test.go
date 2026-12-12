package logx

import "testing"

func TestSafeSSID(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"normal", "GSBWIFI", `"GSBWIFI"`},
		{"control_chars", "GSB\n\r\tWIFI", `"GSB\x0a\x0d\x09WIFI"`},
		{"invalid_utf8", "GSB\xffWIFI", `"GSB\xffWIFI"`},
		{"quotes_escaped", `a"b\c`, `"a\"b\\c"`},
		{"truncated_32_bytes", "01234567890123456789012345678901EXTRA", `"01234567890123456789012345678901"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SafeSSID(tc.in); got != tc.want {
				t.Fatalf("SafeSSID(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestStripANSI(t *testing.T) {
	in := "\x1b[31mERROR\x1b[0m plain \x1b]0;title\x07ok"
	if got := StripANSI(in); got != "ERROR plain ok" {
		t.Fatalf("StripANSI = %q, want %q", got, "ERROR plain ok")
	}
}

func TestRedactStripsANSIAndPathUsernames(t *testing.T) {
	r, err := NewRedactor(RedactStandard, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := "\x1b[33m/" + "home/alice/.config /" + "Users/bob/app C:\\" + "Users\\carol\\AppData\x1b[0m"
	got := r.Redact(in)
	for _, forbidden := range []string{"\x1b", "alice", "bob", "carol"} {
		if contains := (len(got) > 0 && indexOf(got, forbidden) >= 0); contains {
			t.Fatalf("Redact leaked %q in %q", forbidden, got)
		}
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
