package portal

import "testing"

func quotaPage(remaining string) string {
	return `<table><tr><td>Package Type:</td><td>Total</td></tr>
<tr><td>Total Quota (MB):</td><td>32768.0</td></tr>
<tr><td>Total Remaining Quota (MB):</td><td>` + remaining + `</td></tr>
<tr><td>Expiration Date:</td><td>31.12.2026</td></tr></table>`
}

// Seen live on 2026-12-19: a used-up package shows a sentence, not a number.
func TestQuotaExpiredTextMeansZero(t *testing.T) {
	report, err := parseQuotaReport(quotaPage("Your quota is expired."))
	if err != nil {
		t.Fatal(err)
	}
	pkg := report.Packages[0]
	if pkg.RemainingQuotaMB != 0 || pkg.TotalQuotaMB != 32768 || pkg.EndDate != "31.12.2026" {
		t.Fatalf("unexpected package %+v", pkg)
	}
}

func TestUnknownRemainingTextStaysAnError(t *testing.T) {
	for _, value := range []string{"", "unavailable", "quota 12x"} {
		if _, err := parseQuotaReport(quotaPage(value)); err == nil {
			t.Fatalf("%q must not be read as a number", value)
		}
	}
}
