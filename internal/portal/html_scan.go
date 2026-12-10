package portal

import (
	stdhtml "html"
	"regexp"
	"strings"
)

var (
	scriptBlockRE = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	styleBlockRE  = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	tagRE         = regexp.MustCompile(`(?is)<[^>]+>`)
	cellRE        = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
	inputTagRE    = regexp.MustCompile(`(?is)<input\b[^>]*>`)
	formTagRE     = regexp.MustCompile(`(?is)<form\b[^>]*>`)
	buttonRE      = regexp.MustCompile(`(?is)<button\b[^>]*>.*?</button>`)
	attrRE        = regexp.MustCompile(`(?i)([:\w-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
)

func htmlAttrs(tag string) map[string]string {
	attrs := make(map[string]string)
	for _, match := range attrRE.FindAllStringSubmatch(tag, -1) {
		if len(match) < 5 {
			continue
		}
		key := strings.ToLower(match[1])
		value := match[2]
		if value == "" {
			value = match[3]
		}
		if value == "" {
			value = match[4]
		}
		attrs[key] = stdhtml.UnescapeString(value)
	}
	return attrs
}
