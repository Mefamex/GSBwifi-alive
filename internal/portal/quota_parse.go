package portal

import (
	"errors"
	"fmt"
	stdhtml "html"
	"math"
	"strconv"
	"strings"

	"github.com/Mefamex/GSBwifi-alive/internal/plugin"
)

func parseQuotaReport(page string) (plugin.QuotaReport, error) {
	cells := extractCells(page)
	var packages []plugin.QuotaPackage
	var current *plugin.QuotaPackage
	numericSeen := make(map[int]map[string]bool)

	flush := func() error {
		if current == nil {
			return nil
		}
		i := len(packages)
		seen := numericSeen[i]
		if !seen["total"] || !seen["remaining"] {
			return fmt.Errorf("quota package %d is missing numeric totals", i+1)
		}
		packages = append(packages, *current)
		current = nil
		return nil
	}

	for i, cell := range cells {
		label := normalizeLabel(cell)
		value := nextCell(cells, i)
		switch label {
		case "paket tipi", "package type":
			if err := flush(); err != nil {
				return plugin.QuotaReport{}, err
			}
			current = &plugin.QuotaPackage{PackageType: strings.TrimSpace(value)}
			numericSeen[len(packages)] = make(map[string]bool)
		default:
			if current == nil {
				continue
			}
			pkgIndex := len(packages)
			if numericSeen[pkgIndex] == nil {
				numericSeen[pkgIndex] = make(map[string]bool)
			}
			switch label {
			case "toplam kota (mb)", "toplam kota", "total quota (mb)", "total quota":
				n, err := parseQuotaNumber(value)
				if err != nil {
					return plugin.QuotaReport{}, fmt.Errorf("total quota: %w", err)
				}
				current.TotalQuotaMB = n
				numericSeen[pkgIndex]["total"] = true
			case "toplam kalan kota (mb)", "toplam kalan kota", "kalan kota (mb)", "total remaining quota (mb)", "remaining quota (mb)", "total remaining quota":
				n, err := parseRemainingQuota(value)
				if err != nil {
					return plugin.QuotaReport{}, fmt.Errorf("remaining quota: %w", err)
				}
				current.RemainingQuotaMB = n
				numericSeen[pkgIndex]["remaining"] = true
			case "başlangıç tarihi", "start date":
				current.StartDate = strings.TrimSpace(value)
			case "sona erme tarihi", "son erme tarihi", "sona erme", "end date", "expiration date":
				current.EndDate = strings.TrimSpace(value)
			case "kalan kota zamanı", "remaining quota time", "remaining time":
				current.RemainingTime = strings.TrimSpace(value)
			}
		}
	}
	if err := flush(); err != nil {
		return plugin.QuotaReport{}, err
	}
	if len(packages) == 0 {
		return plugin.QuotaReport{}, errors.New("no quota packages found")
	}
	return plugin.QuotaReport{Packages: packages}, nil
}

func extractCells(page string) []string {
	page = htmlCommentRE.ReplaceAllString(page, " ")
	page = scriptBlockRE.ReplaceAllString(page, " ")
	page = styleBlockRE.ReplaceAllString(page, " ")
	matches := cellRE.FindAllStringSubmatch(page, -1)
	cells := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		if value := cleanHTMLText(match[1]); value != "" {
			cells = append(cells, value)
		}
	}
	return cells
}

func cleanHTMLText(value string) string {
	value = scriptBlockRE.ReplaceAllString(value, " ")
	value = styleBlockRE.ReplaceAllString(value, " ")
	value = tagRE.ReplaceAllString(value, " ")
	value = stdhtml.UnescapeString(value)
	value = strings.ReplaceAll(value, "\u00a0", " ")
	return strings.Join(strings.Fields(value), " ")
}

func normalizeLabel(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimSuffix(value, ":")
	return strings.TrimSpace(value)
}

func nextCell(cells []string, i int) string {
	if i+1 >= len(cells) {
		return ""
	}
	return cells[i+1]
}

// parseRemainingQuota also accepts the sentence the portal shows instead of a
// number when a package is used up ("Your quota is expired."). The Turkish text
// has not been seen yet, so any digit-free text naming the quota counts.
func parseRemainingQuota(raw string) (float64, error) {
	lower := strings.ToLower(raw)
	if !strings.ContainsAny(raw, "0123456789") && (strings.Contains(lower, "quota") || strings.Contains(lower, "kota")) {
		return 0, nil
	}
	return parseQuotaNumber(raw)
}

func parseQuotaNumber(raw string) (float64, error) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\u00a0", ""))
	s = strings.ReplaceAll(s, " ", "")
	if parts := strings.Fields(raw); len(parts) == 2 && strings.EqualFold(parts[1], "MB") {
		s = parts[0]
	} else if len(s) >= 2 && strings.EqualFold(s[len(s)-2:], "MB") {
		s = strings.TrimSpace(s[:len(s)-2])
	}
	if s == "" {
		return 0, errors.New("empty number")
	}

	if strings.Contains(s, ",") {
		lastComma := strings.LastIndex(s, ",")
		lastDot := strings.LastIndex(s, ".")
		if lastComma > lastDot {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	}
	value, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, errors.New("invalid number")
	}
	return value, nil
}
