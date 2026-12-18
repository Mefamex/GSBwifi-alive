package logx

import (
	"fmt"
	"strings"
)

// RenderAnalysis returns a concise Turkish human diagnostic report.
func RenderAnalysis(report Analysis) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== Log teşhisi ===\n")
	fmt.Fprintf(&b, "satır: %d  parse: %d  atlanan: %d\n", report.Lines, report.Parsed, report.Skipped)
	if report.FirstTime != "" {
		fmt.Fprintf(&b, "zaman: %s -> %s\n", report.FirstTime, report.LastTime)
	}
	if len(report.Levels) > 0 {
		fmt.Fprintf(&b, "seviye: %s\n", joinCounts(report.Levels))
	}
	if len(report.Components) > 0 {
		fmt.Fprintf(&b, "component: %s\n", joinCounts(report.Components))
	}
	if len(report.States) > 0 {
		fmt.Fprintf(&b, "state: %s\n", joinCounts(report.States))
	}
	if len(report.ErrorCodes) > 0 {
		fmt.Fprintf(&b, "error_code: %s\n", joinCounts(report.ErrorCodes))
	}
	if len(report.Reasons) > 0 {
		fmt.Fprintf(&b, "reason: %s\n", joinCounts(report.Reasons))
	}

	renderOutages(&b, report.Outages)

	b.WriteString("\n=== Problem lokalizasyonu ===\n")
	if len(report.Findings) == 0 {
		b.WriteString("Sorun satırı bulunamadı.\n")
	}
	max := 20
	if len(report.Findings) < max {
		max = len(report.Findings)
	}
	for _, finding := range report.Findings[len(report.Findings)-max:] {
		fmt.Fprintf(&b, "- time=%s level=%s component=%s phase=%s cycle_id=%s state=%s error_code=%s reason=%s satır=%d msg=%q\n",
			orDash(finding.Time), orDash(finding.Level), orDash(finding.Component), orDash(finding.Phase), orDash(finding.CycleID), orDash(finding.State), orDash(finding.ErrorCode), orDash(finding.Reason), finding.Lines, finding.Message)
		if finding.Recommendation != "" {
			fmt.Fprintf(&b, "  → %s\n", finding.Recommendation)
		}
	}

	b.WriteString("\n=== Sık görülenler ===\n")
	// Render frequency from actionable maps for readability.
	freqs := frequencies(report.ErrorCodes, 8)
	if len(freqs) == 0 {
		freqs = frequencies(report.Messages, 8)
	}
	if len(freqs) == 0 {
		b.WriteString("- yok\n")
	}
	for _, item := range freqs {
		fmt.Fprintf(&b, "- %s: %d\n", item.Value, item.Count)
	}

	b.WriteString("\n=== Öneriler ===\n")
	if len(report.Recommendations) == 0 {
		b.WriteString("- Belirgin öneri yok.\n")
	}
	for _, rec := range report.Recommendations {
		fmt.Fprintf(&b, "- %s\n", rec)
	}
	return b.String()
}

func joinCounts(m map[string]int) string {
	freqs := frequencies(m, 10)
	parts := make([]string, 0, len(freqs))
	for _, item := range freqs {
		parts = append(parts, fmt.Sprintf("%s=%d", item.Value, item.Count))
	}
	return strings.Join(parts, ", ")
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func valueOr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
