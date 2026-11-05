package i18n

import (
	"regexp"
	"strings"
)

// TextSceneGraphSVGLabel identifies display labels extracted from an SVG. It
// does not grant permission to translate SVG attributes or business identifiers.
const TextSceneGraphSVGLabel = "graph_svg_label"

type textScene struct {
	resourceCode string
	fieldCode    string
	sourceLang   string
}

func registeredTextScene(code string) (textScene, bool) {
	if code != TextSceneGraphSVGLabel {
		return textScene{}, false
	}
	return textScene{resourceCode: "svg_diagram", fieldCode: "label", sourceLang: "zh-CN"}, true
}

// Keep numeric display values intact, including their original precision and
// leading zeroes. This grammar excludes units, identifiers, NaN and infinity.
var textBatchNumber = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func skipTextBatchTranslation(text string) bool {
	trimmed := strings.TrimSpace(text)
	return trimmed == "" || textBatchNumber.MatchString(trimmed)
}
