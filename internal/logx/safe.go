package logx

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const maxSafeSSIDBytes = 32

var ansiEscapeRe = regexp.MustCompile(`\x1b(?:\[[0-9;?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[@-Z\\-_])`)

// SafeSSID formats an untrusted Wi-Fi SSID for structured logs: empty stays
// empty, non-empty values are truncated to 32 UTF-8 bytes, control characters
// and invalid UTF-8 bytes are escaped as \xNN, and the result is quoted.
func SafeSSID(raw string) string {
	if raw == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(raw) + 2)
	b.WriteByte('"')
	used := 0
	for i := 0; i < len(raw); {
		r, width := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && width == 1 {
			if used+1 > maxSafeSSIDBytes {
				break
			}
			fmt.Fprintf(&b, `\x%02x`, raw[i])
			used++
			i++
			continue
		}
		if used+width > maxSafeSSIDBytes {
			break
		}
		if r < 0x20 || r == 0x7f {
			fmt.Fprintf(&b, `\x%02x`, r)
		} else if r == '"' || r == '\\' {
			b.WriteByte('\\')
			b.WriteRune(r)
		} else {
			b.WriteRune(r)
		}
		used += width
		i += width
	}
	b.WriteByte('"')
	return b.String()
}

// StripANSI removes ANSI escape sequences from log lines before export.
func StripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}
