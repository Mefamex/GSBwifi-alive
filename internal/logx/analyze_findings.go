package logx

import (
	"sort"
	"strings"
	"time"
)

func inc(m map[string]int, key string) {
	if key == "" {
		return
	}
	m[key]++
}

func timeLess(a, b string) bool {
	ta, errA := time.Parse(time.RFC3339, a)
	tb, errB := time.Parse(time.RFC3339, b)
	if errA != nil || errB != nil {
		return a < b
	}
	return ta.Before(tb)
}

func isProblemRecord(rec LogRecord) bool {
	// Stopping the program is not a problem; its line repeats the last state.
	if rec.Message == "daemon stopped" {
		return false
	}
	if rec.Level == "ERROR" || rec.Level == "WARN" || rec.Level == "WARNING" {
		return true
	}
	// Away from GSBWIFI every quota refresh is skipped; that is expected.
	if strings.HasPrefix(rec.Message, "quota refresh skipped") {
		return false
	}
	if rec.ErrorCode != "" {
		return true
	}
	if rec.State == "disconnected" || rec.State == "login_failed" || rec.State == "captcha_required" || rec.State == "portal_login_needed" {
		return true
	}
	return strings.Contains(rec.Message, "failed") || strings.Contains(rec.Message, "could not")
}

func findings(records []LogRecord) []Finding {
	var out []Finding
	for _, rec := range records {
		if !isProblemRecord(rec) {
			continue
		}
		if len(out) > 0 && sameProblem(out[len(out)-1], rec) {
			last := &out[len(out)-1]
			last.Lines++
			last.State = valueOr(last.State, rec.State)
			last.Reason = valueOr(last.Reason, rec.Reason)
			continue
		}
		out = append(out, Finding{
			Time:           rec.Time,
			Level:          rec.Level,
			Component:      valueOr(rec.Component, "unknown"),
			Phase:          inferPhase(rec),
			CycleID:        rec.CycleID,
			ErrorCode:      rec.ErrorCode,
			Reason:         rec.Reason,
			State:          rec.State,
			Message:        rec.Message,
			Lines:          1,
			Recommendation: recommendationFor(rec.ErrorCode, rec.Reason, inferPhase(rec), rec.Message),
		})
	}
	return out
}

// sameProblem reports whether rec repeats last: the detail line of a check is
// followed by its summary, the next schedule and the command result.
func sameProblem(last Finding, rec LogRecord) bool {
	if last.Component != valueOr(rec.Component, "unknown") || last.ErrorCode != rec.ErrorCode {
		return false
	}
	if rec.CycleID != "" {
		return rec.CycleID == last.CycleID && rec.ErrorCode != ""
	}
	return rec.ErrorCode != "" && strings.HasSuffix(rec.Message, "command completed")
}

func inferPhase(rec LogRecord) string {
	if rec.Phase != "" {
		return rec.Phase
	}
	msg := strings.ToLower(rec.Message)
	switch {
	case strings.Contains(msg, "ssid"):
		return "ssid"
	case strings.Contains(msg, "connectivity check"):
		return "portal_check"
	case strings.Contains(msg, "portal login could not be verified"):
		return "verify"
	case strings.Contains(msg, "portal login failed") || strings.Contains(msg, "portal login") || strings.Contains(msg, "login"):
		return "login"
	case strings.Contains(msg, "write status"):
		return "status_write"
	case strings.Contains(msg, "captive portal detected"):
		return "portal_check"
	default:
		return "unknown"
	}
}

func topFrequencies(maps ...map[string]int) []Frequency {
	totals := map[string]int{}
	for _, m := range maps {
		for key, count := range m {
			totals[key] += count
		}
	}
	return frequencies(totals, 12)
}

func frequencies(m map[string]int, limit int) []Frequency {
	var out []Frequency
	for key, count := range m {
		out = append(out, Frequency{Value: key, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Value < out[j].Value
		}
		return out[i].Count > out[j].Count
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
