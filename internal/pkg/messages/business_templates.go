package messages

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"text/template"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

// BusinessDefinition declares a complete business sentence, independently of
// numeric error codes and HTTP responses. Params declares every named value
// used in both language templates. For fixed decimal precision, format the
// number before calling RenderBusiness and declare that value as StringParam.
type BusinessDefinition struct {
	Key    Key
	Params map[string]ParamType
}

// BusinessResources contains one service's business text resources. Keys in
// both JSON objects must exactly match Definitions. For example, the owner
// das-config-server owns keys beginning with "config.". Each service combines
// its modules into one bundle and registers it once during package startup.
// These resources contain no business data or administrator-editable templates.
type BusinessResources struct {
	Owner       string
	Definitions []BusinessDefinition
	Chinese     []byte
	English     []byte
}

type businessTemplate struct {
	definition BusinessDefinition
	chinese    *template.Template
	english    *template.Template
}

// BusinessRegistry is an immutable set of compiled business templates. Its zero
// value is empty. Compiling and rendering do not access the model, database or
// cache, and do not modify application objects or choose a persistence language.
type BusinessRegistry struct {
	entries map[Key]businessTemplate
	owners  map[string]bool
}

var businessTemplateRegistry atomic.Pointer[BusinessRegistry]
var businessTemplateKey = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// CompileBusiness validates complete bilingual bundles without installing
// them. Templates allow only plain text and {{.NamedParameter}} placeholders;
// expressions, functions and nested lookups are not supported. Definitions and
// resource contents are copied into the compiled result.
func CompileBusiness(bundles ...BusinessResources) (*BusinessRegistry, error) {
	registry := &BusinessRegistry{entries: make(map[Key]businessTemplate), owners: make(map[string]bool)}
	reserved := make(map[Key]bool, len(businessKeys)+1)
	for _, key := range businessKeys {
		reserved[key] = true
	}
	reserved[faultTripDescriptionKey] = true
	for _, bundle := range bundles {
		if _, known := ownerSegment(bundle.Owner); !known {
			return nil, fmt.Errorf("unrecognized business text owner %q", bundle.Owner)
		}
		if registry.owners[bundle.Owner] {
			return nil, fmt.Errorf("duplicate business text owner %s", bundle.Owner)
		}
		if len(bundle.Definitions) == 0 {
			return nil, fmt.Errorf("business text definitions are empty for %s", bundle.Owner)
		}
		prefix := strings.TrimSuffix(strings.TrimPrefix(bundle.Owner, "das-"), "-server") + "."
		chinese, err := decodeBusiness(bundle.Chinese)
		if err != nil {
			return nil, fmt.Errorf("%s Chinese business templates: %w", bundle.Owner, err)
		}
		english, err := decodeBusiness(bundle.English)
		if err != nil {
			return nil, fmt.Errorf("%s English business templates: %w", bundle.Owner, err)
		}
		if len(chinese) != len(bundle.Definitions) || len(english) != len(bundle.Definitions) {
			return nil, fmt.Errorf("%s business text resources and definitions differ", bundle.Owner)
		}
		for _, input := range bundle.Definitions {
			if !businessTemplateKey.MatchString(string(input.Key)) || !strings.HasPrefix(string(input.Key), prefix) {
				return nil, fmt.Errorf("business text key %q does not belong to %s", input.Key, bundle.Owner)
			}
			if reserved[input.Key] {
				return nil, fmt.Errorf("business text key %q is reserved by existing resources", input.Key)
			}
			if _, exists := registry.entries[input.Key]; exists {
				return nil, fmt.Errorf("duplicate business text key %q", input.Key)
			}
			definition := BusinessDefinition{Key: input.Key, Params: make(map[string]ParamType, len(input.Params))}
			for name, kind := range input.Params {
				if !parameterName.MatchString(name) {
					return nil, fmt.Errorf("invalid parameter name for business text %q", input.Key)
				}
				if kind != StringParam && kind != IntParam && kind != NumberParam {
					return nil, fmt.Errorf("invalid parameter type for business text %q", input.Key)
				}
				definition.Params[name] = kind
			}
			zh, hasChinese := chinese[definition.Key]
			en, hasEnglish := english[definition.Key]
			if !hasChinese || !hasEnglish {
				return nil, fmt.Errorf("missing business text for key %q", definition.Key)
			}
			parameters := Definition{Params: definition.Params}
			zhTemplate, err := compileServiceTemplate(zh, parameters)
			if err != nil {
				return nil, fmt.Errorf("business text %q Chinese template: %w", definition.Key, err)
			}
			enTemplate, err := compileServiceTemplate(en, parameters)
			if err != nil {
				return nil, fmt.Errorf("business text %q English template: %w", definition.Key, err)
			}
			registry.entries[definition.Key] = businessTemplate{definition, zhTemplate, enTemplate}
		}
		registry.owners[bundle.Owner] = true
	}
	return registry, nil
}

// RegisterBusiness validates and atomically adds service-owned templates during
// startup. An existing owner or key cannot be replaced; an invalid bundle leaves
// every installed template unchanged. This is not a runtime template-edit API.
func RegisterBusiness(bundles ...BusinessResources) error {
	if len(bundles) == 0 {
		return fmt.Errorf("at least one business text resource bundle is required")
	}
	addition, err := CompileBusiness(bundles...)
	if err != nil {
		return err
	}
	for {
		current := businessTemplateRegistry.Load()
		merged := &BusinessRegistry{entries: make(map[Key]businessTemplate), owners: make(map[string]bool)}
		if current != nil {
			for key, entry := range current.entries {
				merged.entries[key] = entry
			}
			for owner := range current.owners {
				merged.owners[owner] = true
			}
		}
		for owner := range addition.owners {
			if merged.owners[owner] {
				return fmt.Errorf("business text owner is already installed: %s", owner)
			}
			merged.owners[owner] = true
		}
		for key, entry := range addition.entries {
			if _, exists := merged.entries[key]; exists {
				return fmt.Errorf("business text key is already installed: %q", key)
			}
			merged.entries[key] = entry
		}
		if businessTemplateRegistry.CompareAndSwap(current, merged) {
			return nil
		}
	}
}

func MustRegisterBusiness(bundles ...BusinessResources) {
	if err := RegisterBusiness(bundles...); err != nil {
		panic(err)
	}
}

// RenderBusiness returns a complete sentence from a registered business text
// key. The caller supplies its normalized request or background language. An
// unknown key returns found=false; malformed parameters return found=true and
// an error with no partial text. Legacy fixed prompts remain available through
// Business, and numeric business errors continue to use RenderService.
func RenderBusiness(key Key, lang string, params map[string]any) (string, bool, error) {
	return businessTemplateRegistry.Load().Render(key, lang, params)
}

// Render inserts primitive parameter values once, without interpreting their
// contents as templates or translating names, identifiers or numbers. Unknown
// languages fall back to Chinese, consistent with other fixed resources.
// The caller must not mutate params concurrently while Render reads it.
func (registry *BusinessRegistry) Render(key Key, lang string, params map[string]any) (string, bool, error) {
	if registry == nil {
		return "", false, nil
	}
	entry, found := registry.entries[key]
	if !found {
		return "", false, nil
	}
	if len(params) != len(entry.definition.Params) {
		return "", true, fmt.Errorf("parameter set does not match business text %q", key)
	}
	values := make(map[string]any, len(params))
	for name, kind := range entry.definition.Params {
		input, present := params[name]
		if !present {
			return "", true, fmt.Errorf("missing parameter %s for business text %q", name, key)
		}
		input, valid := primitiveParameter(input, kind)
		if !valid {
			return "", true, fmt.Errorf("invalid parameter type %s for business text %q", name, key)
		}
		values[name] = input
	}
	selected := entry.chinese
	if lang == locale.English {
		selected = entry.english
	}
	var output bytes.Buffer
	if err := selected.Execute(&output, values); err != nil {
		return "", true, fmt.Errorf("cannot render business text %q", key)
	}
	return output.String(), true, nil
}
