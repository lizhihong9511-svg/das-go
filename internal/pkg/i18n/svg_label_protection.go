package i18n

import (
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var errSVGLabelProtection = errors.New("SVG label engineering text protection failed")

type svgProtectedModelItem struct {
	source string
	svg    bool
	tokens map[string]string
}

// prepareSVGModelBatch preserves the full label as one model input. If any SVG
// input needs protected spans, every item in this one batch is safely HTML
// escaped, including items with no spans. Non-SVG-only batches stay unchanged.
func prepareSVGModelBatch(keys []string, rows map[string]Translation, texts []string) ([]string, []svgProtectedModelItem, bool, error) {
	items := make([]svgProtectedModelItem, len(texts))
	htmlMode := false
	for index, key := range keys {
		items[index] = svgProtectedModelItem{source: texts[index], svg: svgLabelTranslation(rows[key])}
		if items[index].svg && len(svgLabelFragments(texts[index])) > 0 {
			htmlMode = true
		}
	}
	if !htmlMode {
		return texts, items, false, nil
	}
	prepared := make([]string, len(texts))
	for index := range items {
		item := &items[index]
		var fragments []svgLabelFragment
		if item.svg {
			fragments = svgLabelFragments(item.source)
		}
		item.tokens = make(map[string]string, len(fragments))
		var encoded strings.Builder
		offset := 0
		for n, fragment := range fragments {
			encoded.WriteString(stdhtml.EscapeString(item.source[offset:fragment.start]))
			token := "i" + strconv.Itoa(index) + "p" + strconv.Itoa(n)
			original := item.source[fragment.start:fragment.end]
			item.tokens[token] = original
			encoded.WriteString(`<span translate="no" data-das-token="` + token + `">`)
			encoded.WriteString(stdhtml.EscapeString(original))
			encoded.WriteString(`</span>`)
			offset = fragment.end
			if encoded.Len() > TextBatchMaxTextBytes {
				return nil, nil, false, fmt.Errorf("%w: protected input exceeds size limit", errSVGLabelProtection)
			}
		}
		encoded.WriteString(stdhtml.EscapeString(item.source[offset:]))
		if encoded.Len() > TextBatchMaxTextBytes {
			return nil, nil, false, fmt.Errorf("%w: escaped input exceeds size limit", errSVGLabelProtection)
		}
		prepared[index] = encoded.String()
	}
	return prepared, items, true, nil
}

func restoreSVGModelBatch(translated []string, items []svgProtectedModelItem, htmlMode bool) ([]string, error) {
	if len(translated) != len(items) {
		return nil, fmt.Errorf("%w: result count changed", errSVGLabelProtection)
	}
	result := make([]string, len(translated))
	for index, item := range items {
		text := translated[index]
		if htmlMode {
			var err error
			text, err = restoreSVGModelHTML(text, item)
			if err != nil {
				return nil, err
			}
		}
		if item.svg && !validSVGLabelInvariants(item.source, text) {
			return nil, fmt.Errorf("%w: engineering fragment changed", errSVGLabelProtection)
		}
		result[index] = text
	}
	return result, nil
}

// restoreSVGModelHTML accepts only plain text and the exact spans created for
// this item. It never forwards or persists model-provided HTML.
func restoreSVGModelHTML(text string, item svgProtectedModelItem) (string, error) {
	if !utf8.ValidString(text) || len(text) > TextBatchMaxTextBytes {
		return "", fmt.Errorf("%w: invalid HTML result", errSVGLabelProtection)
	}
	if !validSVGModelHTMLStructure(text) {
		return "", fmt.Errorf("%w: unexpected HTML structure", errSVGLabelProtection)
	}
	context := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(text), context)
	if err != nil {
		return "", fmt.Errorf("%w: malformed HTML result", errSVGLabelProtection)
	}
	seen := make(map[string]bool, len(item.tokens))
	var restored strings.Builder
	for _, node := range nodes {
		if node.Type == html.TextNode {
			appendSVGModelText(&restored, node.Data)
			continue
		}
		if node.Type != html.ElementNode || node.Namespace != "" || node.Data != "span" || len(node.Attr) != 2 {
			return "", fmt.Errorf("%w: unexpected HTML node", errSVGLabelProtection)
		}
		attributes := make(map[string]string, 2)
		for _, attribute := range node.Attr {
			if attribute.Namespace != "" {
				return "", fmt.Errorf("%w: unexpected span namespace", errSVGLabelProtection)
			}
			if _, repeated := attributes[attribute.Key]; repeated {
				return "", fmt.Errorf("%w: duplicate span attribute", errSVGLabelProtection)
			}
			attributes[attribute.Key] = attribute.Val
		}
		token := attributes["data-das-token"]
		original, exists := item.tokens[token]
		if !exists || seen[token] || attributes["translate"] != "no" {
			return "", fmt.Errorf("%w: unknown, repeated or changed span", errSVGLabelProtection)
		}
		var content strings.Builder
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != html.TextNode {
				return "", fmt.Errorf("%w: nested span content", errSVGLabelProtection)
			}
			content.WriteString(child.Data)
		}
		if content.String() != original {
			return "", fmt.Errorf("%w: protected content changed", errSVGLabelProtection)
		}
		seen[token] = true
		appendSVGModelText(&restored, original)
	}
	if len(seen) != len(item.tokens) || restored.Len() > TextBatchMaxTextBytes {
		return "", fmt.Errorf("%w: missing span or oversized text", errSVGLabelProtection)
	}
	return restored.String(), nil
}

func appendSVGModelText(target *strings.Builder, text string) {
	if target.Len() > 0 && text != "" {
		last, _ := utf8.DecodeLastRuneInString(target.String())
		first, _ := utf8.DecodeRuneInString(text)
		if last < utf8.RuneSelf && first < utf8.RuneSelf &&
			(unicode.IsLetter(last) || unicode.IsDigit(last)) &&
			(unicode.IsLetter(first) || unicode.IsDigit(first)) {
			target.WriteByte(' ')
		}
	}
	target.WriteString(text)
}

func validSVGModelHTMLStructure(text string) bool {
	tokenizer := html.NewTokenizer(strings.NewReader(text))
	depth := 0
	for {
		switch tokenizer.Next() {
		case html.TextToken:
		case html.StartTagToken:
			name, _ := tokenizer.TagName()
			if string(name) != "span" || depth != 0 {
				return false
			}
			depth++
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			if string(name) != "span" || depth != 1 {
				return false
			}
			depth--
		case html.ErrorToken:
			return tokenizer.Err() == io.EOF && depth == 0
		default:
			// Fragment parsing can otherwise silently discard html/body/doctype
			// tokens or repair malformed markup before the tree is inspected.
			return false
		}
	}
}

type svgLabelFragment struct {
	start int
	end   int
}

var (
	svgEngineeringToken = regexp.MustCompile(`[#＋+\-−]?(?:[A-Za-z\p{Nd}]+(?:[._:/+#%~\-－—～×*][A-Za-z\p{Nd}]+)*[#%]?|℃|°[CF]|%)`)
	svgNumericAtom      = regexp.MustCompile(`[+\-−]?(?:\p{Nd}{1,3}(?:,\p{Nd}{3})+|\p{Nd}+)(?:\.\p{Nd}+)?(?:[eE][+\-]?\p{Nd}+)?`)
	svgUnitWord         = regexp.MustCompile(`[A-Za-z]+|℃|°[CF]|%`)
)

func svgLabelTranslation(row Translation) bool {
	return row.ResourceCode == "svg_diagram" && row.FieldCode == "label" && row.SourceLang == "zh-CN" && row.TargetLang == "en"
}

func svgLabelUnit(word string) bool {
	switch word {
	case "kV", "KV", "kv", "V", "mV", "MV", "kVA", "KVA", "kva", "MVA", "VA",
		"kW", "KW", "kw", "MW", "W", "kWh", "MWh", "Wh", "kvar", "kVar", "Mvar", "MVAr",
		"A", "mA", "kA", "Hz", "kHz", "MHz", "%", "℃", "°C", "°F":
		return true
	}
	return false
}

func svgContainsDigit(text string) bool {
	return strings.IndexFunc(text, unicode.IsDigit) >= 0
}

func svgUnitContext(text string, start, end int) bool {
	word := text[start:end]
	if !svgLabelUnit(word) {
		return false
	}
	if len(word) > 1 || strings.TrimSpace(text) == word {
		return true
	}
	// A/V/W can be ordinary English words or labels. Treat these as units only
	// beside a numeric quantity or inside an explicit pair of unit parentheses.
	left := strings.TrimRightFunc(text[:start], unicode.IsSpace)
	if left != "" {
		r, _ := utf8.DecodeLastRuneInString(left)
		if unicode.IsDigit(r) {
			return true
		}
	}
	if start > 0 && end < len(text) {
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		return before == '(' && after == ')' || before == '（' && after == '）'
	}
	return false
}

func svgEngineeringGap(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	for _, r := range text {
		if !unicode.IsSpace(r) && !strings.ContainsRune("._:/+#%~\u002d－—～×*", r) {
			return false
		}
	}
	return true
}

func svgWrapFragment(text string, fragment svgLabelFragment) svgLabelFragment {
	for fragment.start > 0 && fragment.end < len(text) {
		before, beforeSize := utf8.DecodeLastRuneInString(text[:fragment.start])
		after, afterSize := utf8.DecodeRuneInString(text[fragment.end:])
		if before != '(' || after != ')' {
			if before != '（' || after != '）' {
				break
			}
		}
		fragment.start -= beforeSize
		fragment.end += afterSize
	}
	return fragment
}

// svgLabelFragments protects engineering fragments rather than splitting the
// Chinese sentence into separate translations. Ordinary commas are not protected.
func svgLabelFragments(text string) []svgLabelFragment {
	var result []svgLabelFragment
	for _, position := range svgEngineeringToken.FindAllStringIndex(text, -1) {
		value := text[position[0]:position[1]]
		hasDigit := svgContainsDigit(value)
		unit := svgUnitContext(text, position[0], position[1])
		if !hasDigit && !unit {
			continue
		}
		fragment := svgWrapFragment(text, svgLabelFragment{start: position[0], end: position[1]})
		if len(result) > 0 {
			prior := &result[len(result)-1]
			if prior.end >= fragment.start {
				if fragment.end > prior.end {
					prior.end = fragment.end
				}
				continue
			}
			gap := text[prior.end:fragment.start]
			if svgEngineeringGap(gap) || unit && strings.TrimSpace(gap) == "" && svgContainsDigit(text[prior.start:prior.end]) {
				prior.end = fragment.end
				continue
			}
		}
		result = append(result, fragment)
	}
	return result
}

func svgStringMultiset(values []string) map[string]int {
	result := make(map[string]int, len(values))
	for _, value := range values {
		result[value]++
	}
	return result
}

func svgEqualMultiset(left, right map[string]int) bool {
	if len(left) != len(right) {
		return false
	}
	for value, count := range left {
		if right[value] != count {
			return false
		}
	}
	return true
}

func svgUnitMultiset(text string) map[string]int {
	result := make(map[string]int)
	for _, position := range svgUnitWord.FindAllStringIndex(text, -1) {
		if svgUnitContext(text, position[0], position[1]) {
			result[text[position[0]:position[1]]]++
		}
	}
	return result
}

func svgFragmentBoundary(target, fragment string, start, end int) bool {
	code := strings.IndexFunc(fragment, unicode.IsLetter) >= 0
	if start > 0 {
		before, _ := utf8.DecodeLastRuneInString(target[:start])
		first, _ := utf8.DecodeRuneInString(fragment)
		if unicode.IsDigit(before) && unicode.IsDigit(first) || code && first < utf8.RuneSelf && unicode.IsLetter(first) && (before == '_' || before < utf8.RuneSelf && unicode.IsLetter(before)) {
			return false
		}
	}
	if end < len(target) {
		after, _ := utf8.DecodeRuneInString(target[end:])
		last, _ := utf8.DecodeLastRuneInString(fragment)
		if unicode.IsDigit(after) && unicode.IsDigit(last) || code && (after == '_' || after < utf8.RuneSelf && unicode.IsLetter(after)) {
			return false
		}
	}
	return true
}

// validSVGLabelInvariants verifies persisted rows too. There is deliberately no
// protection-version column or new cache identity: old READY rows must satisfy
// the same numeric, unit and complete engineering-fragment invariants.
func validSVGLabelInvariants(source, target string) bool {
	if !utf8.ValidString(source) || !utf8.ValidString(target) || len(source) > TextBatchMaxTextBytes || len(target) > TextBatchMaxTextBytes {
		return false
	}
	sourceNumbers := svgStringMultiset(svgNumericAtom.FindAllString(source, -1))
	targetNumbers := svgStringMultiset(svgNumericAtom.FindAllString(target, -1))
	for value, count := range sourceNumbers {
		if targetNumbers[value] != count {
			return false
		}
	}
	// Preserve every engineering number already present in the source, but do
	// not ban new numeric forms from legitimate language conversion: 第二 may
	// become "2nd". This is value protection, not a general semantic translator.
	if !svgEqualMultiset(svgUnitMultiset(source), svgUnitMultiset(target)) {
		return false
	}
	fragments := svgLabelFragments(source)
	// Consume longer fragments first so the 1 in "1#" cannot count for a
	// separate source fragment "1". Order changes in English remain allowed.
	sort.SliceStable(fragments, func(i, j int) bool { return fragments[i].end-fragments[i].start > fragments[j].end-fragments[j].start })
	consumed := make([]bool, len(target))
	for _, position := range fragments {
		fragment := source[position.start:position.end]
		matched := false
		for offset := 0; offset <= len(target)-len(fragment); {
			index := strings.Index(target[offset:], fragment)
			if index < 0 {
				break
			}
			start, end := offset+index, offset+index+len(fragment)
			offset = start + len(fragment)
			available := svgFragmentBoundary(target, fragment, start, end)
			for n := start; available && n < end; n++ {
				available = !consumed[n]
			}
			if !available {
				continue
			}
			for n := start; n < end; n++ {
				consumed[n] = true
			}
			matched = true
			break
		}
		if !matched {
			return false
		}
	}
	return true
}
