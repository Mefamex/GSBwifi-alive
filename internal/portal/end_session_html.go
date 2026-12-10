package portal

import (
	"regexp"
	"strings"
)

var htmlCommentRE = regexp.MustCompile(`(?is)<!--.*?-->`)

func findServisUpdateForm(page string) (map[string]string, bool) {
	var byName map[string]string
	for _, tag := range formTagRE.FindAllString(page, -1) {
		attrs := htmlAttrs(tag)
		if attrs["id"] == servisFormID {
			return attrs, true
		}
		if attrs["name"] == servisFormID && byName == nil {
			byName = attrs
		}
	}
	if byName != nil {
		return byName, true
	}
	return nil, false
}

func findViewState(page string) string {
	for _, tag := range inputTagRE.FindAllString(page, -1) {
		attrs := htmlAttrs(tag)
		if attrs["name"] == "javax.faces.ViewState" || attrs["id"] == "javax.faces.ViewState" {
			return attrs["value"]
		}
		if strings.Contains(attrs["id"], "javax.faces.ViewState") || strings.Contains(attrs["name"], "javax.faces.ViewState") {
			return attrs["value"]
		}
	}
	return ""
}

func findEndSessionButton(page string) string {
	buttons := buttonRE.FindAllString(page, -1)
	// Prefer the known PrimeFaces source id over any similarly labelled button.
	for _, block := range buttons {
		attrs := buttonAttrs(block)
		if attrs["id"] == endSessionButtonID {
			return attrs["id"]
		}
		if attrs["name"] == endSessionButtonID {
			if attrs["id"] != "" {
				return attrs["id"]
			}
			return attrs["name"]
		}
	}

	for _, block := range buttons {
		attrs := buttonAttrs(block)
		label := buttonLabel(block)
		if strings.EqualFold(label, "Oturumu Sonlandır") || strings.EqualFold(label, "End Session") {
			if attrs["id"] != "" {
				return attrs["id"]
			}
			if attrs["name"] != "" {
				return attrs["name"]
			}
		}
	}
	return ""
}

func buttonAttrs(block string) map[string]string {
	openEnd := strings.Index(block, ">")
	if openEnd < 0 {
		return nil
	}
	return htmlAttrs(block[:openEnd+1])
}

func buttonLabel(block string) string {
	openEnd := strings.Index(block, ">")
	if openEnd < 0 {
		return ""
	}
	closeStart := len(block) - len("</button>")
	if closeStart < openEnd+1 {
		return ""
	}
	return cleanHTMLText(block[openEnd+1 : closeStart])
}
