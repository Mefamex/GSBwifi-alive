package portal

import (
	"errors"
	"strings"
	"testing"
)

func TestUsedUpQuotaWordingIsZero(t *testing.T) {
	for _, value := range []string{
		"Your quota is expired.",
		"Your quota has been used up",
		"Quota exhausted",
		"Kotanız bitti.",
		"KOTANIZ DOLDU",
		"Kota tükendi",
		"Kotanızın süresi doldu.",
	} {
		report, err := parseQuotaReport(quotaPage(value))
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if got := report.Packages[0].RemainingQuotaMB; got != 0 {
			t.Fatalf("%q read as %v MB, want 0", value, got)
		}
	}
}

func TestUnlimitedQuotaWordingIsNotZero(t *testing.T) {
	for _, value := range []string{"Unlimited quota", "Sınırsız kota", "SINIRSIZ KOTA", "Kota sınırsız", "Quota is unlimited"} {
		_, err := parseQuotaReport(quotaPage(value))
		if err == nil {
			t.Fatalf("%q must not be read as a number", value)
		}
		if !errors.Is(err, ErrQuotaPageUnrecognized) {
			t.Fatalf("%q: error %v is not ErrQuotaPageUnrecognized", value, err)
		}
	}
}

func TestOtherQuotaSentencesAreNotZero(t *testing.T) {
	for _, value := range []string{
		"Quota information", "Kota bilgisi", "Quota unavailable", "Kota yenilendi",
		"Kotanız dolduruldu", "Kota bittiğinde yenilenir", "Kotanız dolduğunda haber verilir",
		"Kota sona erdiğinde yenilenir", "Kota bitti değil", "No quota expired",
		"No remaining quota limit", "Once your quota is used up, speed drops",
		"If quota is exhausted, buy more",
	} {
		if _, err := parseQuotaReport(quotaPage(value)); !errors.Is(err, ErrQuotaPageUnrecognized) {
			t.Fatalf("%q: want ErrQuotaPageUnrecognized, got %v", value, err)
		}
	}
}

func TestParseFailuresAreQuotaPageUnrecognized(t *testing.T) {
	pages := map[string]string{
		"no table":       "<html><body>Maintenance</body></html>",
		"missing totals": "<table><tr><td>Package Type:</td><td>Total</td></tr></table>",
		"bad number":     quotaPage("12x"),
	}
	for name, page := range pages {
		_, err := parseQuotaReport(page)
		if !errors.Is(err, ErrQuotaPageUnrecognized) {
			t.Fatalf("%s: want ErrQuotaPageUnrecognized, got %v", name, err)
		}
	}
}

func TestReasonOfQuotaPageUnrecognized(t *testing.T) {
	_, parseErr := parseQuotaReport("<html>secret page body</html>")
	err := &Error{Code: CodeHTTPError, Err: parseErr}
	if got := ReasonOf(err); got != "quota_page_unrecognized" {
		t.Fatalf("ReasonOf() = %q", got)
	}
	if CodeOf(err) != CodeHTTPError {
		t.Fatalf("error code must stay http_error, got %q", CodeOf(err))
	}
	if strings.Contains(ReasonOf(err), "secret") {
		t.Fatal("reason leaks page content")
	}
	if got := HTTPStatusOf(err); got != 0 {
		t.Fatalf("status = %d", got)
	}
}
