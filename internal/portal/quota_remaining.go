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

// usedUpSentences are the whole folded cell texts (without a leading "your",
// whitespace collapsed, end punctuation trimmed) the portal shows instead of a
// number when a package is used up. "quota is expired" was seen live; the
// rest are plausible guesses. Whole-cell comparison on purpose: a sentence that
// merely contains these words ("Kota bittiğinde yenilenir") is not a used-up
// notice.
var usedUpSentences = map[string]bool{
	"quota is expired": true, "quota has expired": true, "quota expired": true,
	"quota is used up": true, "quota has been used up": true, "quota used up": true,
	"quota is exhausted": true, "quota exhausted": true, "quota is depleted": true,
	"no quota left": true, "no remaining quota": true,
	"kotaniz bitti": true, "kota bitti": true, "kotaniz doldu": true, "kota doldu": true,
	"kotaniz tukendi": true, "kota tukendi": true, "kotaniz sona erdi": true, "kota sona erdi": true,
	"kotanizin suresi doldu": true, "kota suresi doldu": true, "kalan kota yok": true,
}

func isUsedUpSentence(raw string) bool {
	s := strings.Join(strings.Fields(fold(raw)), " ")
	s = strings.Trim(s, " .!")
	s = strings.TrimPrefix(s, "your ")
	return usedUpSentences[s]
}

// parseRemainingQuota reads a remaining-quota cell: a number, or one of the
// known "used up" sentences (0 MB). Any other text is an error.
func parseRemainingQuota(raw string) (float64, error) {
	if isUsedUpSentence(raw) {
		return 0, nil
	}
	return parseQuotaNumber(raw)
}
