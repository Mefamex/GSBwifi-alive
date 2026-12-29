package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestReadMasked(t *testing.T) {
	cases := []struct{ input, value, screen string }{
		{"abc\r", "abc", "***"},
		{"ab\x7fc\n", "ac", "**\b \b*"},
		{"\x08a\n", "a", "*"},
		{"şç\x7f\n", "ş", "**\b \b"},
		{"ab\x15cd\n", "cd", "**\b \b\b \b**"},
		{"a\x1b[Ab\x1b[3~\t\n", "ab", "**"},
		{"a\x1bbc\n", "abc", "***"},
	}
	for _, c := range cases {
		var screen bytes.Buffer
		value, err := readMasked(strings.NewReader(c.input), &screen)
		if err != nil || string(value) != c.value || screen.String() != c.screen {
			t.Fatalf("readMasked(%q) = %q, screen %q, err %v; want %q, %q", c.input, value, screen.String(), err, c.value, c.screen)
		}
	}
	for _, input := range []string{"", "\x04", "ab"} {
		if value, err := readMasked(strings.NewReader(input), io.Discard); err != io.EOF || value != nil {
			t.Fatalf("readMasked(%q) err = %v, want EOF", input, err)
		}
	}
}
