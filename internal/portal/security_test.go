package portal

import (
	"strings"
	"testing"
)

func TestCleanHTMLTextStripsControlChars(t *testing.T) {
	got := cleanHTMLText("<td>Toplam\x1b[31m\x07Kota\x7f</td>")
	if strings.ContainsAny(got, "\x1b\x07\x7f") {
		t.Fatalf("control characters leaked: %q", got)
	}
}

func TestSetLastLoginRedirectPathStripsMatrix(t *testing.T) {
	p := &Portal{}
	p.setLastLoginRedirectPath("/index.html;jsessionid=SECRET?a=b#c")
	if got := p.LastLoginRedirectPath(); got != "/index.html" {
		t.Fatalf("got %q, want /index.html", got)
	}
}
