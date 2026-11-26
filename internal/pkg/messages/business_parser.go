package messages

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	i18ntemplate "github.com/nicksnyder/go-i18n/v2/i18n/template"
)

// Parsed during compilation, then read-only. go-i18n requests these same parsed
// templates through its Parser interface; no second parse occurs on requests.
type businessParser map[string]*businessParsedTemplate

func (businessParser) Cacheable() bool { return true }
func (parser businessParser) Parse(source, left, right string) (i18ntemplate.ParsedTemplate, error) {
	if (left != "" && left != "{{") || (right != "" && right != "}}") {
		return nil, fmt.Errorf("custom business template delimiters are not supported")
	}
	parsed := parser[source]
	if parsed == nil {
		return nil, fmt.Errorf("business template was not compiled")
	}
	return parsed, nil
}

type businessParsedTemplate struct {
	template *template.Template
	names    []string
}

func parseBusinessTemplate(source string) (*businessParsedTemplate, error) {
	names := make(map[string]bool)
	remaining := source
	for {
		start := strings.Index(remaining, "{{")
		if start < 0 {
			break
		}
		remaining = remaining[start:]
		end := strings.Index(remaining, "}}")
		if end < 0 {
			return nil, fmt.Errorf("unclosed named placeholder")
		}
		match := placeholder.FindStringSubmatch(remaining[:end+2])
		if match == nil {
			return nil, fmt.Errorf("only text and named placeholders are supported")
		}
		names[match[1]] = true
		remaining = remaining[end+2:]
	}
	tmpl, err := template.New("business").Option("missingkey=error").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("invalid named-placeholder template")
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	slices.Sort(ordered)
	return &businessParsedTemplate{template: tmpl, names: ordered}, nil
}

func (parsed *businessParsedTemplate) Execute(data any) (string, error) {
	input, ok := data.(map[string]any)
	if !ok {
		return "", fmt.Errorf("business parameters must be a named map")
	}
	values := make(map[string]any, len(parsed.names))
	for _, name := range parsed.names {
		value, exists := input[name]
		if !exists {
			return "", fmt.Errorf("missing business parameter %s", name)
		}
		normalized, valid := businessPrimitive(value)
		if !valid {
			return "", fmt.Errorf("business parameter %s must be a primitive value", name)
		}
		values[name] = normalized
	}
	var buffer bytes.Buffer
	if err := parsed.template.Execute(&buffer, values); err != nil {
		return "", fmt.Errorf("business template execution failed")
	}
	return buffer.String(), nil
}

// No per-message type schema. Convert named primitives to avoid application
// Stringer methods; ignore unused inputs and preserve integer/float32 precision.
func businessPrimitive(input any) (any, bool) {
	if input == nil {
		return nil, false
	}
	value := reflect.ValueOf(input)
	switch value.Kind() {
	case reflect.String:
		return value.String(), true
	case reflect.Bool:
		return value.Bool(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint(), true
	case reflect.Float32, reflect.Float64:
		number := value.Float()
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, false
		}
		if value.Kind() == reflect.Float32 {
			return float32(number), true
		}
		return number, true
	default:
		return nil, false
	}
}

var businessDecimalCount = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func businessPluralCount(input any) (any, bool) {
	value, valid := businessPrimitive(input)
	if !valid {
		return nil, false
	}
	switch value := value.(type) {
	case int64:
		return strconv.FormatInt(value, 10), true
	case uint64:
		return strconv.FormatUint(value, 10), true
	case string:
		return value, businessDecimalCount.MatchString(value)
	default:
		return nil, false // Format fractional quantities explicitly as decimal strings.
	}
}
