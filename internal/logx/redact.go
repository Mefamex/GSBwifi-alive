package logx

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Redaction levels.
const (
	RedactStandard = "standard"
	RedactStrict   = "strict"
)

var (
	macRe        = regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}:){5}[0-9a-f]{2}\b`)
	ipv4Re       = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	ipv6Re       = regexp.MustCompile(`(?:[0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}`)
	emailRe      = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	unixUserPath = regexp.MustCompile(`(/(?:home|Users)/)([^/\s"'\\]+)`)
	// ssidFieldRe matches current_ssid=..., previous_ssid="..." and the JSON form.
	ssidFieldRe = regexp.MustCompile(`((?:current|previous|target)_ssid(?:=|"\s*:\s*))("(?:\\.|[^"\\])*"|[^\s",}]+)`)
	winUserPath = regexp.MustCompile(`(?i)([A-Za-z]:(?:\\+|/)Users(?:\\+|/))([^\\/\s"']+)`)
)

// Literal is a known sensitive value (username, hostname, SSID, ...) that is
// replaced consistently inside one export.
type Literal struct {
	Kind  string
	Value string
}

// Redactor anonymises text. In standard mode, values are replaced with a
// short hash salted with a per-export random salt, so that correlations inside
// one support bundle are preserved but cannot be matched across exports. In
// strict mode everything is replaced with ***.
type Redactor struct {
	level    string
	salt     []byte
	secrets  []string
	literals []Literal
}

// NewRedactor creates a redactor with a fresh random salt.
func NewRedactor(level string, secrets []string) (*Redactor, error) {
	switch level {
	case "", RedactStandard:
		level = RedactStandard
	case RedactStrict:
	default:
		return nil, fmt.Errorf("unknown redact level %q (use %q or %q)", level, RedactStandard, RedactStrict)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generate redaction salt: %w", err)
	}
	filtered := make([]string, 0, len(secrets))
	for _, secret := range secrets {
		if len(secret) >= 3 {
			filtered = append(filtered, secret)
		}
	}
	// Longest first so that overlapping literals are redacted as a whole.
	sort.SliceStable(filtered, func(i, j int) bool { return len(filtered[i]) > len(filtered[j]) })
	return &Redactor{level: level, salt: salt, secrets: filtered}, nil
}

// AddLiteral registers a known sensitive value.
func (r *Redactor) AddLiteral(kind, value string) {
	value = strings.TrimSpace(value)
	if len(value) < 2 {
		return
	}
	r.literals = append(r.literals, Literal{Kind: kind, Value: value})
	sort.SliceStable(r.literals, func(i, j int) bool {
		return len(r.literals[i].Value) > len(r.literals[j].Value)
	})
}

func (r *Redactor) token(kind, value string) string {
	if r.level == RedactStrict {
		return "***"
	}
	h := sha256.New()
	h.Write(r.salt)
	h.Write([]byte{0})
	h.Write([]byte(kind))
	h.Write([]byte{0})
	h.Write([]byte(value))
	sum := h.Sum(nil)
	return "[redacted:" + hex.EncodeToString(sum[:2]) + "]"
}

// Redact returns s with credentials, known literals, MAC addresses, IP
// addresses, e-mail addresses and T.C. Kimlik numbers anonymised.
func (r *Redactor) Redact(s string) string {
	s = StripANSI(s)
	for _, secret := range r.secrets {
		s = strings.ReplaceAll(s, secret, "***")
	}
	// Before the literals, which know only the current and the target network.
	s = ssidFieldRe.ReplaceAllStringFunc(s, r.redactSSIDField)
	for _, literal := range r.literals {
		s = strings.ReplaceAll(s, literal.Value, r.token(literal.Kind, literal.Value))
	}
	s = unixUserPath.ReplaceAllStringFunc(s, func(match string) string {
		parts := unixUserPath.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		return parts[1] + r.token("user", parts[2])
	})
	s = winUserPath.ReplaceAllStringFunc(s, func(match string) string {
		parts := winUserPath.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		return parts[1] + r.token("user", parts[2])
	})
	s = macRe.ReplaceAllStringFunc(s, func(match string) string {
		return r.token("mac", strings.ToLower(match))
	})
	s = ipv4Re.ReplaceAllStringFunc(s, func(match string) string {
		if ip := net.ParseIP(match); ip == nil || ip.To4() == nil {
			return match
		}
		return r.token("ip", match)
	})
	s = ipv6Re.ReplaceAllStringFunc(s, func(match string) string {
		if net.ParseIP(match) == nil {
			return match
		}
		return r.token("ip", match)
	})
	s = emailRe.ReplaceAllStringFunc(s, func(match string) string {
		return r.token("email", strings.ToLower(match))
	})
	return MaskTC(s)
}

// redactSSIDField replaces the value of one SSID field. Log lines hold the same
// name with different quoting, so quotes are removed before hashing.
func (r *Redactor) redactSSIDField(match string) string {
	parts := ssidFieldRe.FindStringSubmatch(match)
	name := parts[2]
	for range 2 {
		if unquoted, err := strconv.Unquote(name); err == nil {
			name = unquoted
		}
	}
	if name == "" {
		return match
	}
	return parts[1] + `"` + r.token("ssid", name) + `"`
}
