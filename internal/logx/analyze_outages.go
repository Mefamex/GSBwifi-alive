package logx

import (
	"fmt"
	"strings"
	"time"
)

// maxCheckGap matches the daemon: a longer gap between two checks means the
// computer slept and is not offline time.
const maxCheckGap = 20 * time.Minute

// Outage is a run of checks without internet, rebuilt from the cycle lines of
// `run`. It also works for logs written before "connection restored" existed.
type Outage struct {
	Start string `json:"start"`
	// End is empty when the program stopped, or the log ends, before the
	// internet came back.
	End            string `json:"end,omitempty"`
	OfflineSeconds int    `json:"offline_seconds"`
	FailedChecks   int    `json:"failed_checks"`
	ErrorCode      string `json:"error_code,omitempty"`
}

func outages(records []LogRecord) []Outage {
	var out []Outage
	var last time.Time
	open := false
	for _, rec := range records {
		if rec.Component != "run" && rec.Component != "daemon" {
			continue
		}
		if rec.Message == "daemon started" || rec.Message == "daemon stopped" {
			open = false
			continue
		}
		if rec.Message != "connectivity cycle" {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.Time)
		if err != nil {
			continue
		}
		if open {
			if gap := at.Sub(last); gap > 0 && gap <= maxCheckGap {
				out[len(out)-1].OfflineSeconds += int(gap / time.Second)
			}
		}
		last = at
		online := rec.State == "connected"
		switch {
		case online && open:
			out[len(out)-1].End = rec.Time
			open = false
		case online:
		case rec.Attrs["on_target_network"] == "false":
			open = false
		default:
			if !open {
				out = append(out, Outage{Start: rec.Time, ErrorCode: rec.ErrorCode})
				open = true
			}
			out[len(out)-1].FailedChecks++
		}
	}
	return out
}

// withoutInterrupted drops the failed lines of a check that was cut off because
// the program was stopping. Such a check says nothing about the network.
func withoutInterrupted(records []LogRecord) []LogRecord {
	out := make([]LogRecord, 0, len(records))
	cut := map[string]string{} // component -> cycle_id being dropped
	for _, rec := range records {
		if rec.Reason == "context_cancelled" && rec.CycleID != "" {
			cut[rec.Component] = rec.CycleID
			continue
		}
		if id := cut[rec.Component]; id != "" {
			if rec.CycleID == id {
				continue
			}
			delete(cut, rec.Component)
		}
		out = append(out, rec)
	}
	return out
}

func renderOutages(b *strings.Builder, list []Outage) {
	b.WriteString("\n=== Kesintiler (run) ===\n")
	if len(list) == 0 {
		b.WriteString("Kesinti bulunamadı.\n")
		return
	}
	total := 0
	for _, o := range list {
		total += o.OfflineSeconds
	}
	fmt.Fprintf(b, "toplam: %d kesinti, %s\n", len(list), time.Duration(total)*time.Second)
	if len(list) > 10 {
		fmt.Fprintf(b, "son 10 tanesi:\n")
		list = list[len(list)-10:]
	}
	for _, o := range list {
		end := o.End
		if end == "" {
			end = "(program durdu veya log bitti)"
		}
		fmt.Fprintf(b, "- %s -> %s  süre=%s başarısız_kontrol=%d error_code=%s\n",
			o.Start, end, time.Duration(o.OfflineSeconds)*time.Second, o.FailedChecks, orDash(o.ErrorCode))
	}
}
