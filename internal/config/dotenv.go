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
	if len(value) >= 2 {
		switch {
		case strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`):
			unquoted := value[1 : len(value)-1]
			replacer := strings.NewReplacer(`\n`, "\n", `\r`, "\r", `\t`, "\t", `\"`, `"`, `\\`, `\`)
			return replacer.Replace(unquoted)
		case strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'"):
			return value[1 : len(value)-1]
		}
	}
	if idx := strings.Index(value, " #"); idx >= 0 {
		value = value[:idx]
	}
	return strings.TrimSpace(value)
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
