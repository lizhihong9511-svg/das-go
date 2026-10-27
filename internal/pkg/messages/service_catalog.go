package messages

import (
	"bytes"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync/atomic"
	"text/template"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
)

// ParamType declares the value accepted by a fixed business message template.
type ParamType string

const (
	StringParam ParamType = "string"
	IntParam    ParamType = "int"
	NumberParam ParamType = "number"
)

// Definition identifies a service-owned error. HTTPStatus is explicit metadata;
// registering a code does not change an existing response wrapper's HTTP policy.
type Definition struct {
	Code       int
	Owner      string
	HTTPStatus int
	Params     map[string]ParamType
}

// ServiceResources is loaded from fixed resources during startup, before any
// consumers or requests. JSON keys are decimal codes, values are message text.
type ServiceResources struct {
	Owner       string
	Definitions []Definition
	Chinese     []byte
	English     []byte
}

type serviceMessage struct {
	definition Definition
	chinese    *template.Template
	english    *template.Template
}

// Registry is an immutable, independently testable catalog. A zero Registry is
// empty. It never changes the existing public-code or legacy message catalogs.
type Registry struct {
	entries map[int]serviceMessage
}

var serviceRegistry atomic.Pointer[Registry]

var (
	parameterName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	placeholder   = regexp.MustCompile(`^\{\{\s*\.([A-Za-z_][A-Za-z0-9_]*)\s*\}\}$`)
)

// CompileServices validates all bundles without publishing them. Definitions,
// parameters and resources are copied, so callers cannot mutate a compiled set.
func CompileServices(bundles ...ServiceResources) (*Registry, error) {
	registry := &Registry{entries: make(map[int]serviceMessage)}
	public := make(map[int]bool)
	for _, definition := range code.Definitions() {
		public[definition.C] = true
	}
	public[code.ErrBusinessCode] = true
	for _, bundle := range bundles {
		segment, ok := ownerSegment(bundle.Owner)
		if !ok {
			return nil, fmt.Errorf("unrecognized service owner %q", bundle.Owner)
		}
		chinese, err := decode(bundle.Chinese)
		if err != nil {
			return nil, fmt.Errorf("%s Chinese resources: %w", bundle.Owner, err)
		}
		english, err := decode(bundle.English)
		if err != nil {
			return nil, fmt.Errorf("%s English resources: %w", bundle.Owner, err)
		}
		if len(chinese) != len(bundle.Definitions) || len(english) != len(bundle.Definitions) {
			return nil, fmt.Errorf("%s resources and definitions differ", bundle.Owner)
		}
		for _, input := range bundle.Definitions {
			definition := copyDefinition(input)
			if definition.Owner == "" {
				definition.Owner = bundle.Owner
			}
			if definition.Owner != bundle.Owner {
				return nil, fmt.Errorf("owner mismatch for code %d", definition.Code)
			}
			if public[definition.Code] {
				return nil, fmt.Errorf("code %d is reserved by public compatibility", definition.Code)
			}
			if definition.Code < 200000 || definition.Code > 259999 || definition.Code/10000 != segment {
				return nil, fmt.Errorf("code %d does not belong to %s", definition.Code, definition.Owner)
			}
			if _, duplicate := registry.entries[definition.Code]; duplicate {
				return nil, fmt.Errorf("duplicate service code %d", definition.Code)
			}
			if definition.HTTPStatus < 200 || definition.HTTPStatus > 599 ||
				definition.HTTPStatus == http.StatusNoContent || definition.HTTPStatus == http.StatusResetContent || definition.HTTPStatus == http.StatusNotModified {
				// These errors require a final response with a JSON message. 1xx,
				// 204, 205 and 304 cannot carry that error response body.
				return nil, fmt.Errorf("HTTP status cannot carry an error JSON body for code %d", definition.Code)
			}
			for name, kind := range definition.Params {
				if !parameterName.MatchString(name) {
					return nil, fmt.Errorf("invalid parameter name for code %d", definition.Code)
				}
				if kind != StringParam && kind != IntParam && kind != NumberParam {
					return nil, fmt.Errorf("invalid parameter type for code %d", definition.Code)
				}
			}
			zh, hasChinese := chinese[definition.Code]
			en, hasEnglish := english[definition.Code]
			if !hasChinese || !hasEnglish {
				return nil, fmt.Errorf("missing message for code %d", definition.Code)
			}
			zhTemplate, err := compileServiceTemplate(zh, definition)
			if err != nil {
				return nil, fmt.Errorf("code %d Chinese template: %w", definition.Code, err)
			}
			enTemplate, err := compileServiceTemplate(en, definition)
			if err != nil {
				return nil, fmt.Errorf("code %d English template: %w", definition.Code, err)
			}
			registry.entries[definition.Code] = serviceMessage{definition, zhTemplate, enTemplate}
		}
	}
	return registry, nil
}

// InstallServices publishes exactly once; a validation failure leaves the
// process catalog unchanged. Subsequent installation is not a hot reload API.
func InstallServices(bundles ...ServiceResources) error {
	registry, err := CompileServices(bundles...)
	if err != nil {
		return err
	}
	if !serviceRegistry.CompareAndSwap(nil, registry) {
		return fmt.Errorf("service error resources are already installed")
	}
	return nil
}

func MustInstallServices(bundles ...ServiceResources) {
	if err := InstallServices(bundles...); err != nil {
		panic(err)
	}
}

// RegisterServices installs additional service owners during package startup.
// Shared DTO/util dependencies may link more than one service into a process.
// Each published registry is immutable; an existing owner cannot be replaced.
// InstallServices retains its original one-shot contract for callers needing it.
func RegisterServices(bundles ...ServiceResources) error {
	addition, err := CompileServices(bundles...)
	if err != nil {
		return err
	}
	for {
		current := serviceRegistry.Load()
		merged := &Registry{entries: make(map[int]serviceMessage)}
		owners := make(map[string]bool)
		if current != nil {
			for value, entry := range current.entries {
				merged.entries[value] = entry
				owners[entry.definition.Owner] = true
			}
		}
		for value, entry := range addition.entries {
			if owners[entry.definition.Owner] {
				return fmt.Errorf("service error owner is already installed: %s", entry.definition.Owner)
			}
			if _, exists := merged.entries[value]; exists {
				return fmt.Errorf("duplicate service error code: %d", value)
			}
			merged.entries[value] = entry
		}
		if serviceRegistry.CompareAndSwap(current, merged) {
			return nil
		}
	}
}

func MustRegisterServices(bundles ...ServiceResources) {
	if err := RegisterServices(bundles...); err != nil {
		panic(err)
	}
}

func LookupService(value int) (Definition, bool) {
	return serviceRegistry.Load().Lookup(value)
}

func RenderService(value int, lang string, params map[string]any) (string, bool, error) {
	return serviceRegistry.Load().Render(value, lang, params)
}

// Lookup returns a copy, including its parameter declarations.
func (registry *Registry) Lookup(value int) (Definition, bool) {
	if registry == nil {
		return Definition{}, false
	}
	entry, ok := registry.entries[value]
	if !ok {
		return Definition{}, false
	}
	return copyDefinition(entry.definition), true
}

// Render validates parameters before rendering. A known code with malformed
// parameters returns found=true and an error, never a partial template or cause.
// Unknown languages use Chinese, as in the existing fixed resource catalog.
func (registry *Registry) Render(value int, lang string, params map[string]any) (string, bool, error) {
	if registry == nil {
		return "", false, nil
	}
	entry, found := registry.entries[value]
	if !found {
		return "", false, nil
	}
	if len(params) != len(entry.definition.Params) {
		return "", true, fmt.Errorf("parameter set does not match code %d", value)
	}
	values := make(map[string]any, len(params))
	for name, kind := range entry.definition.Params {
		input, present := params[name]
		if !present {
			return "", true, fmt.Errorf("missing parameter %s for code %d", name, value)
		}
		input, valid := primitiveParameter(input, kind)
		if !valid {
			return "", true, fmt.Errorf("invalid parameter type %s for code %d", name, value)
		}
		values[name] = input
	}
	selected := entry.chinese
	if lang == locale.English {
		selected = entry.english
	}
	var output bytes.Buffer
	if err := selected.Execute(&output, values); err != nil {
		// Do not expose values or template internals in runtime diagnostics.
		return "", true, fmt.Errorf("cannot render template for code %d", value)
	}
	return output.String(), true, nil
}

func ownerSegment(owner string) (int, bool) {
	switch owner {
	case "das-config-server":
		return 20, true
	case "das-graph-server":
		return 21, true
	case "das-fault-server":
		return 22, true
	case "das-dispatch-server":
		return 23, true
	case "das-basic-server":
		return 24, true
	case "das-forecast-server":
		return 25, true
	default:
		return 0, false
	}
}

func copyDefinition(input Definition) Definition {
	result := input
	if input.Params != nil {
		result.Params = make(map[string]ParamType, len(input.Params))
		for name, kind := range input.Params {
			result.Params[name] = kind
		}
	}
	return result
}

func compileServiceTemplate(message string, definition Definition) (*template.Template, error) {
	seen := make(map[string]bool)
	remainder := message
	for {
		start := strings.Index(remainder, "{{")
		if start < 0 {
			break
		}
		remainder = remainder[start:]
		end := strings.Index(remainder, "}}")
		if end < 0 {
			return nil, fmt.Errorf("unclosed placeholder")
		}
		match := placeholder.FindStringSubmatch(remainder[:end+2])
		if match == nil {
			return nil, fmt.Errorf("only plain text and named placeholders are allowed")
		}
		if _, declared := definition.Params[match[1]]; !declared {
			return nil, fmt.Errorf("undeclared placeholder %s", match[1])
		}
		seen[match[1]] = true
		remainder = remainder[end+2:]
	}
	if len(seen) != len(definition.Params) {
		return nil, fmt.Errorf("template does not use every declared parameter")
	}
	compiled, err := template.New("message").Option("missingkey=error").Parse(message)
	if err != nil {
		return nil, fmt.Errorf("invalid named-placeholder template")
	}
	return compiled, nil
}

// Convert named primitive types to built-ins before template execution. This
// avoids calling application String methods and keeps request data unmodified.
func primitiveParameter(input any, expected ParamType) (any, bool) {
	if input == nil {
		return nil, false
	}
	value := reflect.ValueOf(input)
	kind := value.Kind()
	if expected == StringParam {
		if kind == reflect.String {
			return value.String(), true
		}
		return nil, false
	}
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint(), true
	case reflect.Float32, reflect.Float64:
		if expected != NumberParam {
			return nil, false
		}
		valueFloat := value.Float()
		if math.IsNaN(valueFloat) || math.IsInf(valueFloat, 0) {
			return nil, false
		}
		if kind == reflect.Float32 {
			return float32(valueFloat), true
		}
		return valueFloat, true
	default:
		return nil, false
	}
}
