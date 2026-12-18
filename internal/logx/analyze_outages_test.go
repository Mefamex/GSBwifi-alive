package logx

import (
	"encoding/json"
	"strings"
	"testing"
)

func runLine(clock, rest string) string {
	return "time=2026-12-16T" + clock + "+03:00 component=run " + rest + "\n"
}

func TestAnalyzeGroupsOutageAndIgnoresStop(t *testing.T) {
	cycle := func(clock, id, state, code string) string {
		level := "WARN"
		if state == "connected" {
			level = "INFO"
		}
		line := `level=` + level + ` msg="connectivity cycle" phase=cycle_finished cycle_id=` + id + ` state=` + state
		if code != "" {
			line += " error_code=" + code
		}
		return runLine(clock, line)
	}
	failed := func(clock, id, reason string) string {
		return runLine(clock, `level=WARN msg="connectivity check failed" phase=portal_check cycle_id=`+id+` error_code=network_error reason=`+reason)
	}
	log := cycle("12:00:00", "cycle-1", "connected", "") +
		failed("12:01:00", "cycle-2", "dns") + cycle("12:01:00", "cycle-2", "disconnected", "network_error") +
		runLine("12:01:00", `level=INFO msg="next cycle scheduled" phase=next_cycle cycle_id=cycle-2 state=disconnected error_code=network_error`) +
		failed("12:01:10", "cycle-3", "dns") + cycle("12:01:10", "cycle-3", "disconnected", "network_error") +
		cycle("12:01:20", "cycle-4", "connected", "") +
		failed("12:02:00", "cycle-5", "context_cancelled") + cycle("12:02:00", "cycle-5", "disconnected", "network_error") +
		runLine("12:02:00", `level=INFO msg="daemon stopped" reason=context_cancelled state=disconnected`)

	report := Analyze(log, 10)
	want := Outage{Start: "2026-12-16T12:01:00+03:00", End: "2026-12-16T12:01:20+03:00", OfflineSeconds: 20, FailedChecks: 2, ErrorCode: "network_error"}
	if len(report.Outages) != 1 || report.Outages[0] != want {
		t.Fatalf("outages = %+v, want %+v", report.Outages, want)
	}
	if len(report.Findings) != 2 {
		t.Fatalf("want one finding per failed check: %+v", report.Findings)
	}
	if f := report.Findings[0]; f.Lines != 3 || f.Reason != "dns" || f.State != "disconnected" {
		t.Fatalf("finding lost detail: %+v", f)
	}
	if out := RenderAnalysis(report); !strings.Contains(out, "toplam: 1 kesinti, 20s") {
		t.Fatalf("outage missing in the report:\n%s", out)
	}
}

func TestAnalyzeOutageWithoutEnd(t *testing.T) {
	line := `level=WARN msg="connectivity cycle" cycle_id=cycle-1 state=disconnected error_code=timeout`
	log := runLine("12:00:00", line) + runLine("12:00:05", `level=INFO msg="daemon stopped" state=disconnected`) +
		runLine("13:00:00", `level=INFO msg="connectivity cycle" cycle_id=cycle-1 state=connected`)
	report := Analyze(log, 10)
	if len(report.Outages) != 1 || report.Outages[0].End != "" || report.Outages[0].OfflineSeconds != 0 {
		t.Fatalf("the time after a stop is unknown: %+v", report.Outages)
	}
}

func TestAnalyzeHidesNetworkNamesAndUserFolders(t *testing.T) {
	report := Analyze(runLine("12:00:00", `level=WARN msg="network changed" error_code=x previous_ssid="\"Home Net\"" current_ssid="Cafe Net" ip=192.168.1.20 state_path=/`+"home/someone/state"), 10)
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"Home Net", "Cafe Net", "someone", "192.168.1.20"} {
		if strings.Contains(string(encoded), private) {
			t.Fatalf("report leaks %q: %s", private, encoded)
		}
	}
}
