package logx

import (
	"regexp"
	"strconv"
	"strings"
)

var sensitiveKVRe = regexp.MustCompile(`(?i)([A-Za-z0-9_.-]*(?:password|passwd|sifre|şifre|secret|token|authorization|auth|cookie|jsessionid|sessionid|api[_-]?key|apikey|private[_-]?key|tc[_-]?kimlik|tckimlik|kimlik)[A-Za-z0-9_.-]*)\s*[:=]\s*("[^"]*"|'[^']*'|[^\s]+)`)

var authorizationHeaderRe = regexp.MustCompile(`(?i)\bauthorization\s*:\s*(?:bearer|basic)\s+[A-Za-z0-9._~+/=-]+`)

// Sanitize removes known secrets, checksum-valid T.C. Kimlik No values and
// obvious key=value secrets. It is safe to run on already masked logs.
func Sanitize(s string) string {
	s = authorizationHeaderRe.ReplaceAllString(s, "authorization: ***")
	s = sensitiveKVRe.ReplaceAllStringFunc(s, func(match string) string {
		parts := sensitiveKVRe.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}
		sep := "="
		if idx := strings.IndexAny(match, "=:"); idx >= 0 {
			sep = match[idx : idx+1]
		}
		return parts[1] + sep + "***"
	})
	return MaskTC(s)
}

// reportRedactor hides network names, user folders and addresses in a report:
// `logs inspect --json` is what people are asked to send. Equal names keep the
// same token within one report.
func reportRedactor() *Redactor {
	redactor, err := NewRedactor(RedactStandard, nil)
	if err != nil {
		return &Redactor{level: RedactStrict}
	}
	return redactor
}

func (r *Redactor) redactRecord(rec *LogRecord) {
	rec.Line = r.Redact(rec.Line)
	attrs := make(map[string]string, len(rec.Attrs))
	for key, value := range rec.Attrs {
		if strings.HasSuffix(key, "_ssid") && value != "" {
			// As a field, so it gets the same token as in Line.
			value = strings.Trim(strings.TrimPrefix(r.Redact("current_ssid="+strconv.Quote(value)), "current_ssid="), `"`)
		}
		attrs[key] = r.Redact(value)
	}
	rec.Attrs = attrs
}

func clean(s string) string { return strings.TrimSpace(Sanitize(s)) }
