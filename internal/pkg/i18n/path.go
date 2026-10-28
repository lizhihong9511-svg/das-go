package i18n

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
)

var categoryCode = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func identity(t Translation) string {
	return hash(t.ResourceCode + "\x00" + t.FieldCode + "\x00" + t.SourceLang + "\x00" + t.SourceHash + "\x00" + t.TargetLang)
}
func cacheKey(t Translation) string { return "das:i18n:trans:v2:" + identity(t) }
func location(r Rule) string {
	return r.ServiceCode + "\x00" + r.HTTPMethod + "\x00" + r.RoutePattern + "\x00" + r.FieldPath
}
func routeKey(service, method, route string) string {
	return service + "\x00" + method + "\x00" + route
}

func validatePath(path string) error {
	return fieldpath.Validate(path)
}

// Visit only configured leaves; dynamic map keys, scripts and recursive descent are unsupported.
func visit(node any, parts []string, fn func(map[string]any, string, string)) {
	if len(parts) == 0 {
		return
	}
	obj, ok := node.(map[string]any)
	if !ok {
		return
	}
	part := parts[0]
	array := strings.HasSuffix(part, "[*]")
	name := strings.TrimSuffix(part, "[*]")
	value, exists := obj[name]
	if !exists {
		return
	}
	if array {
		if items, ok := value.([]any); ok {
			for _, item := range items {
				visit(item, parts[1:], fn)
			}
		}
		return
	}
	if len(parts) == 1 {
		if s, ok := value.(string); ok {
			fn(obj, name, s)
		}
		return
	}
	visit(value, parts[1:], fn)
}

func hasChinese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) })
}

func language(header string) string {
	best, bestQ := "zh-CN", -1.0
	for _, entry := range strings.Split(header, ",") {
		pieces := strings.Split(strings.TrimSpace(entry), ";")
		tag := strings.ToLower(strings.TrimSpace(pieces[0]))
		q := 1.0
		for _, p := range pieces[1:] {
			p = strings.TrimSpace(p)
			if strings.HasPrefix(p, "q=") {
				if _, err := fmt.Sscanf(p, "q=%f", &q); err != nil {
					q = 0
				}
			}
		}
		lang := ""
		if tag == "en" || strings.HasPrefix(tag, "en-") {
			lang = "en"
		}
		if tag == "zh" || strings.HasPrefix(tag, "zh-") {
			lang = "zh-CN"
		}
		if lang != "" && q > 0 && q <= 1 && q > bestQ {
			best, bestQ = lang, q
		}
	}
	return best
}
