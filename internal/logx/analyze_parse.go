package logx

import (
	"strconv"
	"strings"
)

func recordFromAttrs(attrs map[string]string, rawLine string) LogRecord {
	rec := LogRecord{
		Time:      clean(attrs["time"]),
		Level:     strings.ToUpper(clean(attrs["level"])),
		Message:   Sanitize(clean(attrs["msg"])),
		Component: clean(attrs["component"]),
		Phase:     clean(attrs["phase"]),
		ErrorCode: clean(attrs["error_code"]),
		Reason:    clean(attrs["reason"]),
		State:     clean(attrs["state"]),
		CycleID:   clean(attrs["cycle_id"]),
		Attrs:     map[string]string{},
		Line:      Sanitize(rawLine),
	}
	for key, value := range attrs {
		if isSensitiveKey(key) {
			rec.Attrs[key] = "***"
		} else {
			rec.Attrs[key] = Sanitize(value)
		}
	}
	return rec
}

func parseSlogLine(line string) (map[string]string, bool) {
	attrs := map[string]string{}
	i := 0
	for i < len(line) {
		for i < len(line) && line[i] == ' ' {
			i++
		}
		if i >= len(line) {
			break
		}
		start := i
		for i < len(line) && line[i] != '=' && line[i] != ' ' {
			i++
		}
		if i >= len(line) || line[i] != '=' {
			// Skip non key=value token.
			for i < len(line) && line[i] != ' ' {
				i++
			}
			continue
		}
		key := line[start:i]
		i++
		if key == "" {
			continue
		}
		var value string
		if i < len(line) && line[i] == '"' {
			valueStart := i
			i++
			for i < len(line) {
				if line[i] == '\\' && i+1 < len(line) {
					i += 2
					continue
				}
				if line[i] == '"' {
					i++
					break
				}
				i++
			}
			raw := line[valueStart:i]
			if unquoted, err := strconv.Unquote(raw); err == nil {
				value = unquoted
			} else {
				value = strings.Trim(raw, "\"")
			}
		} else {
			valueStart := i
			for i < len(line) && line[i] != ' ' {
				i++
			}
			value = line[valueStart:i]
		}
		attrs[key] = value
	}
	if attrs["time"] == "" || attrs["level"] == "" || attrs["msg"] == "" {
		return nil, false
	}
	return attrs, true
}
