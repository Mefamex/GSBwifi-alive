package logx

import (
	"strings"
	"testing"
)

func TestAnalyzeAdvisesOnUnrecognizedQuotaPage(t *testing.T) {
	input := `time=2026-12-22T10:00:00+03:00 level=WARN msg="quota refresh failed" component=daemon phase=quota error_code=http_error reason=quota_page_unrecognized http_status=0`
	report := Analyze(input, 5)
	joined := strings.Join(report.Recommendations, "\n")
	if !strings.Contains(joined, "kota sayfası tanınmadı") {
		t.Fatalf("missing quota page advice: %#v", report.Recommendations)
	}
	if strings.Contains(joined, "HTTP sorunu") {
		t.Fatalf("generic HTTP advice must not replace it: %#v", report.Recommendations)
	}
}
