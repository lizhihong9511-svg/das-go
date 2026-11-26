package messages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"text/template"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
)

// ParamType declares the value accepted by a fixed service-error template.
type ParamType string

const (
	StringParam ParamType = "string"
	IntParam    ParamType = "int"
	NumberParam ParamType = "number"
)

// Definition preserves the existing numeric code, response metadata and parameter contract.
type Definition struct {
	Code       int
	Owner      string
	HTTPStatus int
	Params     map[string]ParamType
}

// ServiceResources is an owner's complete language catalog. JSON keys are decimal
// codes, values are plain text with the existing named placeholders.
type ServiceResources struct {
	Owner       string
	Definitions []Definition
	Languages   map[string][]byte
}

type serviceMessage struct {
	definition Definition
	templates  map[string]*template.Template
}

// Registry is an immutable compiled catalog. sources retain copied manifests for
// startup-time external-language assembly; primaryOwners distinguish optional
// modules from a service's single primary registration.
type Registry struct {
	entries       map[int]serviceMessage
	sources       map[string]ServiceResources
	primaryOwners map[string]bool
}

var serviceRegistry atomic.Pointer[Registry]

var (
	parameterName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	placeholder   = regexp.MustCompile(`^\{\{\s*\.([A-Za-z_][A-Za-z0-9_]*)\s*\}\}$`)
)

// CompileServices validates all languages without publishing any resources.
func CompileServices(bundles ...ServiceResources) (*Registry, error) {
	registry := &Registry{entries: make(map[int]serviceMessage), sources: make(map[string]ServiceResources), primaryOwners: make(map[string]bool)}
	public := make(map[int]bool)
	for _, definition := range code.Definitions() {
		public[definition.C] = true
	}
	public[code.ErrBusinessCode] = true
	for _, inputBundle := range bundles {
		bundle := copyServiceBundle(inputBundle)
		segment, ok := ownerSegment(bundle.Owner)
		if !ok {
			return nil, fmt.Errorf("unrecognized service owner %q", bundle.Owner)
		}
		if _, duplicate := registry.sources[bundle.Owner]; duplicate {
			return nil, fmt.Errorf("duplicate service owner %s", bundle.Owner)
		}
		languages := make(map[string]map[int]string, len(bundle.Languages))
		normalized := make(map[string][]byte, len(bundle.Languages))
		for _, raw := range sortedServiceLanguageNames(bundle.Languages) {
			tag, err := businessLanguageTag(raw)
			if err != nil {
				return nil, fmt.Errorf("%s service resources: %w", bundle.Owner, err)
			}
			lang := tag.String()
			if _, duplicate := languages[lang]; duplicate {
				return nil, fmt.Errorf("duplicate service language %s for %s", lang, bundle.Owner)
			}
			entries, err := decode(bundle.Languages[raw])
			if err != nil {
				return nil, fmt.Errorf("%s %s service resources: %w", bundle.Owner, lang, err)
			}
			if len(entries) != len(bundle.Definitions) {
				return nil, fmt.Errorf("%s %s resources and definitions differ", bundle.Owner, lang)
			}
			languages[lang] = entries
			normalized[lang] = bundle.Languages[raw]
		}
		for _, required := range []string{locale.Chinese, locale.English} {
			if _, exists := languages[required]; !exists {
				return nil, fmt.Errorf("missing %s service resources for %s", required, bundle.Owner)
			}
		}
		bundle.Languages = normalized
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
			if definition.HTTPStatus < 200 || definition.HTTPStatus > 599 || definition.HTTPStatus == http.StatusNoContent || definition.HTTPStatus == http.StatusResetContent || definition.HTTPStatus == http.StatusNotModified {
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
			templates := make(map[string]*template.Template, len(languages))
			for _, lang := range sortedServiceLanguageNames(normalized) {
				message, exists := languages[lang][definition.Code]
				if !exists {
					return nil, fmt.Errorf("missing %s message for code %d", lang, definition.Code)
				}
				compiled, err := compileServiceTemplate(message, definition)
				if err != nil {
					return nil, fmt.Errorf("code %d %s template: %w", definition.Code, lang, err)
				}
				templates[lang] = compiled
			}
			registry.entries[definition.Code] = serviceMessage{definition: definition, templates: templates}
		}
		registry.sources[bundle.Owner] = bundle
		registry.primaryOwners[bundle.Owner] = true
	}
	return registry, nil
}

func sortedServiceLanguageNames(languages map[string][]byte) []string {
	result := make([]string, 0, len(languages))
	for lang := range languages {
		result = append(result, lang)
	}
	slices.Sort(result)
	return result
}

func copyServiceBundle(input ServiceResources) ServiceResources {
	result := ServiceResources{Owner: input.Owner, Definitions: make([]Definition, len(input.Definitions)), Languages: make(map[string][]byte, len(input.Languages))}
	for i, definition := range input.Definitions {
		result.Definitions[i] = copyDefinition(definition)
	}
	for lang, data := range input.Languages {
		result.Languages[lang] = append([]byte(nil), data...)
	}
	return result
}

// Languages returns the sorted intersection of complete owner languages.
func (registry *Registry) Languages() []string {
	if registry == nil || len(registry.sources) == 0 {
		return nil
	}
	counts := make(map[string]int)
	for _, bundle := range registry.sources {
		for lang := range bundle.Languages {
			counts[lang]++
		}
	}
	result := make([]string, 0, len(counts))
	for lang, count := range counts {
		if count == len(registry.sources) {
			result = append(result, lang)
		}
	}
	slices.Sort(result)
	return result
}

// InstallServices retains its original one-shot startup contract.
func InstallServices(bundles ...ServiceResources) error {
	startupCatalogMu.Lock()
	defer startupCatalogMu.Unlock()
	if catalogSealed() {
		return fmt.Errorf("message resources are sealed; restart to change resources")
	}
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

// RegisterServices registers each primary service once. Additional explicitly
// registered modules may share its owner but must never share numeric codes.
func RegisterServices(bundles ...ServiceResources) error {
	return registerServiceBundles(false, bundles...)
}

func MustRegisterServices(bundles ...ServiceResources) {
	if err := RegisterServices(bundles...); err != nil {
		panic(err)
	}
}

// RegisterServiceModule adds an independently declared module to an owner's
// startup catalog, whether the primary service registered before or after it.
func RegisterServiceModule(bundle ServiceResources) error {
	return registerServiceBundles(true, bundle)
}

func MustRegisterServiceModule(bundle ServiceResources) {
	if err := RegisterServiceModule(bundle); err != nil {
		panic(err)
	}
}

func registerServiceBundles(module bool, bundles ...ServiceResources) error {
	startupCatalogMu.Lock()
	defer startupCatalogMu.Unlock()
	addition, err := CompileServices(bundles...)
	if err != nil {
		return err
	}
	for {
		if catalogSealed() {
			return fmt.Errorf("message resources are sealed; restart to change resources")
		}
		current := serviceRegistry.Load()
		sources := make(map[string]ServiceResources)
		primary := make(map[string]bool)
		if current != nil {
			for owner, bundle := range current.sources {
				sources[owner] = copyServiceBundle(bundle)
			}
			for owner, registered := range current.primaryOwners {
				primary[owner] = registered
			}
		}
		for owner, bundle := range addition.sources {
			if !module && primary[owner] {
				return fmt.Errorf("service error owner is already installed: %s", owner)
			}
			if existing, exists := sources[owner]; exists {
				merged, err := mergeServiceModules(existing, bundle)
				if err != nil {
					return err
				}
				sources[owner] = merged
			} else {
				sources[owner] = copyServiceBundle(bundle)
			}
			if !module {
				primary[owner] = true
			}
		}
		owners := make([]string, 0, len(sources))
		for owner := range sources {
			owners = append(owners, owner)
		}
		slices.Sort(owners)
		all := make([]ServiceResources, 0, len(owners))
		for _, owner := range owners {
			all = append(all, sources[owner])
		}
		merged, err := CompileServices(all...)
		if err != nil {
			return err
		}
		merged.primaryOwners = primary
		if serviceRegistry.CompareAndSwap(current, merged) {
			return nil
		}
	}
}

func mergeServiceModules(first, second ServiceResources) (ServiceResources, error) {
	merged := copyServiceBundle(first)
	merged.Definitions = append(merged.Definitions, copyServiceBundle(second).Definitions...)
	if len(first.Languages) != len(second.Languages) {
		return ServiceResources{}, fmt.Errorf("service modules for %s have different languages", first.Owner)
	}
	for lang, data := range first.Languages {
		extraData, exists := second.Languages[lang]
		if !exists {
			return ServiceResources{}, fmt.Errorf("service module for %s is missing %s", first.Owner, lang)
		}
		entries, err := decode(data)
		if err != nil {
			return ServiceResources{}, err
		}
		extra, err := decode(extraData)
		if err != nil {
			return ServiceResources{}, err
		}
		for value, message := range extra {
			if _, duplicate := entries[value]; duplicate {
				return ServiceResources{}, fmt.Errorf("duplicate service code %d", value)
			}
			entries[value] = message
		}
		merged.Languages[lang], err = json.Marshal(entries)
		if err != nil {
			return ServiceResources{}, err
		}
	}
	return merged, nil
}

func LookupService(value int) (Definition, bool) {
	return currentServiceRegistry().Lookup(value)
}

func RenderService(value int, lang string, params map[string]any) (string, bool, error) {
	return currentServiceRegistry().Render(value, lang, params)
}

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

// Render never returns a different language or partial text. Request-language
// fallback is decided before calling the renderer, not by this registry.
func (registry *Registry) Render(value int, lang string, params map[string]any) (string, bool, error) {
	if registry == nil {
		return "", false, nil
	}
	entry, found := registry.entries[value]
	if !found {
		return "", false, nil
	}
	tag, err := businessLanguageTag(lang)
	if err != nil {
		return "", true, err
	}
	selected := entry.templates[tag.String()]
	if selected == nil {
		return "", true, fmt.Errorf("missing %s service resource for code %d", tag, value)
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
	var output bytes.Buffer
	if err := selected.Execute(&output, values); err != nil {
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
