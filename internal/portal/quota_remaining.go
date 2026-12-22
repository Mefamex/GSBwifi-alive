package portal

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

// ErrQuotaPageUnrecognized marks a quota page (or a value on it) that the
// parser does not understand. It carries no page content; ReasonOf maps it to
// the stable reason quota_page_unrecognized.
var ErrQuotaPageUnrecognized = errors.New("quota page not recognized")

// parseQuotaReport parses the portal quota page; every failure wraps
// ErrQuotaPageUnrecognized so callers can tell it from a protocol fault.
func parseQuotaReport(page string) (plugin.QuotaReport, error) {
	report, err := parseQuotaPackages(page)
	if err != nil {
		return plugin.QuotaReport{}, fmt.Errorf("%w: %v", ErrQuotaPageUnrecognized, err)
	}
	return report, nil
}

// usedUpMarkers are folded sentences the portal shows instead of a number
// when a package is used up. "expired" was seen live ("Your quota is
// expired."); the Turkish wording has not been seen, so these are plausible
// guesses, matched narrowly on purpose.
var usedUpMarkers = []string{
	"quota is expired", "quota has expired", "quota expired",
	"quota is used up", "quota has been used up", "quota used up",
	"quota is exhausted", "quota exhausted", "quota is depleted",
	"no quota left", "no remaining quota",
	"kotaniz bitti", "kota bitti", "kotaniz doldu", "kota doldu",
	"kotaniz tukendi", "kota tukendi", "kotaniz sona erdi", "kota sona erdi",
	"kotanizin suresi doldu", "kota suresi doldu", "kalan kota yok",
}

// unlimitedMarkers are folded words for an unlimited package. Such text is
// never a number, so it is refused instead of read as 0 MB.
var unlimitedMarkers = []string{"unlimited", "sinirsiz", "limitsiz"}

// parseRemainingQuota reads a remaining-quota cell: a number, or one of the
// known "used up" sentences (0 MB). Any other text is an error.
func parseRemainingQuota(raw string) (float64, error) {
	if !strings.ContainsAny(raw, "0123456789") && !hasMarker(raw, unlimitedMarkers) && hasMarker(raw, usedUpMarkers) {
		return 0, nil
	}
	return parseQuotaNumber(raw)
}

func hasMarker(text string, markers []string) bool {
	for _, marker := range markers {
		if containsFolded(text, marker) {
			return true
		}
	}
	return false
}
