package config

import (
	"sort"
	"strings"
)

// ParseDotEnv parses dotenv content: BOM, CRLF, blank lines, "#" comments,
// optional "export " prefix, double/single quotes and " #" trailing comments.
func ParseDotEnv(content string) map[string]string {
	content = strings.TrimPrefix(content, "\uFEFF")
	values := make(map[string]string)
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		values[key] = parseDotEnvValue(strings.TrimSpace(value))
	}
	return values
}

func parseDotEnvValue(value string) string {
	if len(value) >= 1 && (value[0] == '"' || value[0] == '\'') {
		quote := value[0]
		if end, ok := findClosingQuote(value, quote); ok {
			rest := strings.TrimSpace(value[end+1:])
			if rest == "" || strings.HasPrefix(rest, "#") {
				unquoted := value[1:end]
				if quote == '"' {
					replacer := strings.NewReplacer(`\n`, "\n", `\r`, "\r", `\t`, "\t", `\"`, `"`, `\\`, `\`)
					return replacer.Replace(unquoted)
				}
				return unquoted
			}
		}
	}
	if idx := strings.Index(value, " #"); idx >= 0 {
		value = value[:idx]
	}
	return strings.TrimSpace(value)
}

func findClosingQuote(s string, quote byte) (int, bool) {
	escaped := false
	for i := 1; i < len(s); i++ {
		if quote == '"' && escaped {
			escaped = false
			continue
		}
		if quote == '"' && s[i] == '\\' {
			escaped = true
			continue
		}
		if s[i] == quote {
			return i, true
		}
	}
	return -1, false
}

// UpsertDotEnv returns original with the given keys replaced in place
// (comments and unrelated keys kept) and missing keys appended.
func UpsertDotEnv(original string, updates map[string]string) string {
	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	if strings.TrimSpace(original) == "" {
		var b strings.Builder
		b.WriteString("# GSBWIFI kimlik bilgileri (gsbwifi-alive tarafından yönetilir)\n")
		b.WriteString("# Bu dosya gizlidir; paylaşmayın. İzin: 0600\n\n")
		for _, key := range keys {
			b.WriteString(key + "=" + QuoteDotEnvValue(updates[key]) + "\n")
		}
		return b.String()
	}

	lines := strings.Split(strings.ReplaceAll(original, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	seen := map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		candidate := strings.TrimPrefix(trimmed, "export ")
		key, _, ok := strings.Cut(candidate, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if newValue, exists := updates[key]; exists {
			lines[i] = key + "=" + QuoteDotEnvValue(newValue)
			seen[key] = true
		}
	}
	for _, key := range keys {
		if seen[key] {
			continue
		}
		lines = append(lines, key+"="+QuoteDotEnvValue(updates[key]))
	}
	return strings.Join(lines, "\n") + "\n"
}

// QuoteDotEnvValue quotes v when ParseDotEnv would otherwise change it.
func QuoteDotEnvValue(v string) string {
	if v == "" {
		return ""
	}
	needsQuote := strings.ContainsAny(v, " #\t\r\n\"'\\")
	if strings.TrimSpace(v) != v {
		needsQuote = true
	}
	if !needsQuote {
		return v
	}
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return "\"" + replacer.Replace(v) + "\""
}
