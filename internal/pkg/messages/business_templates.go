package messages

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"

	"git.utapp.cn/das-go/internal/pkg/locale"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// BusinessDefinition lists a required key. Parameters come from the resources,
// not a handwritten schema. EnumLabels generates the private fixed-label marker.
type BusinessDefinition struct {
	Key       Key
	enumLabel bool
}

// BusinessResources is one service's complete, embedded catalog. Every language
// must contain exactly Definitions; zh-CN and en remain required baselines.
type BusinessResources struct {
	Owner       string
	Definitions []BusinessDefinition
	Languages   map[string][]byte
}

type businessLanguage struct {
	tag       language.Tag
	localizer *goi18n.Localizer
	parser    businessParser
	plurals   map[Key]bool
}

// BusinessRegistry is an immutable snapshot. Each owner/language has a separate
// Bundle, preventing language matching and default-language fallback on writes.
type BusinessRegistry struct {
	entries map[Key]string
	owners  map[string]map[string]*businessLanguage
	sources map[string]BusinessResources
}

var businessTemplateRegistry atomic.Pointer[BusinessRegistry]
var businessTemplateKey = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// CompileBusiness checks manifests, ownership, all languages and template
// syntax without publishing anything. It never reads configuration or a store.
func CompileBusiness(bundles ...BusinessResources) (*BusinessRegistry, error) {
	registry := &BusinessRegistry{entries: make(map[Key]string), owners: make(map[string]map[string]*businessLanguage), sources: make(map[string]BusinessResources)}
	reserved := make(map[Key]bool, len(businessKeys))
	for _, key := range businessKeys {
		reserved[key] = true
	}
	for _, input := range bundles {
		if _, known := ownerSegment(input.Owner); !known {
			return nil, fmt.Errorf("unrecognized business text owner %q", input.Owner)
		}
		if _, exists := registry.owners[input.Owner]; exists {
			return nil, fmt.Errorf("duplicate business text owner %s", input.Owner)
		}
		if len(input.Definitions) == 0 {
			return nil, fmt.Errorf("business text definitions are empty for %s", input.Owner)
		}
		prefix := strings.TrimSuffix(strings.TrimPrefix(input.Owner, "das-"), "-server") + "."
		for _, definition := range input.Definitions {
			key := definition.Key
			if !businessTemplateKey.MatchString(string(key)) || !strings.HasPrefix(string(key), prefix) {
				return nil, fmt.Errorf("business text key %q does not belong to %s", key, input.Owner)
			}
			if reserved[key] {
				return nil, fmt.Errorf("business text key %q is reserved by existing resources", key)
			}
			if _, exists := registry.entries[key]; exists {
				return nil, fmt.Errorf("duplicate business text key %q", key)
			}
			registry.entries[key] = input.Owner
		}
		catalog := make(map[string]*businessLanguage, len(input.Languages))
		parameterSets := make(map[Key][]string)
		for _, raw := range slices.Sorted(maps.Keys(input.Languages)) {
			tag, err := businessLanguageTag(raw)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", input.Owner, err)
			}
			lang := tag.String()
			if _, exists := catalog[lang]; exists {
				return nil, fmt.Errorf("duplicate business language %s for %s", lang, input.Owner)
			}
			decoded, err := decodeBusinessMessages(input.Languages[raw])
			if err != nil {
				return nil, fmt.Errorf("%s %s business resources: %w", input.Owner, lang, err)
			}
			parser := make(businessParser)
			pluralKeys := make(map[Key]bool)
			bundle := goi18n.NewBundle(tag)
			for _, definition := range input.Definitions {
				forms, exists := decoded[definition.Key]
				if !exists {
					return nil, fmt.Errorf("%s is missing %s business text for key %q", input.Owner, lang, definition.Key)
				}
				delete(decoded, definition.Key)
				parameters := make(map[string]bool)
				for _, form := range slices.Sorted(maps.Keys(forms)) {
					source := forms[form]
					parsed, err := parseBusinessTemplate(source)
					if err != nil {
						return nil, fmt.Errorf("business text %q %s/%s template: %w", definition.Key, lang, form, err)
					}
					parser[source] = parsed
					for _, name := range parsed.names {
						parameters[name] = true
					}
				}
				if definition.enumLabel && (len(parameters) != 0 || len(forms) != 1) {
					return nil, fmt.Errorf("enum label %q must be fixed text without parameters or plural forms", definition.Key)
				}
				names := slices.Sorted(maps.Keys(parameters))
				if previous, exists := parameterSets[definition.Key]; exists && !slices.Equal(previous, names) {
					return nil, fmt.Errorf("business text %q has different language template parameters", definition.Key)
				}
				parameterSets[definition.Key] = names
				pluralKeys[definition.Key] = len(forms) > 1
				message := &goi18n.Message{ID: string(definition.Key), Zero: forms["zero"], One: forms["one"], Two: forms["two"], Few: forms["few"], Many: forms["many"], Other: forms["other"]}
				if err := bundle.AddMessages(tag, message); err != nil {
					return nil, fmt.Errorf("%s %s business resources: %w", input.Owner, lang, err)
				}
			}
			if len(decoded) != 0 {
				unregistered := slices.Sorted(maps.Keys(decoded))
				return nil, fmt.Errorf("%s %s business text has no definition for key %q", input.Owner, lang, unregistered[0])
			}
			catalog[lang] = &businessLanguage{tag: tag, localizer: goi18n.NewLocalizer(bundle, lang), parser: parser, plurals: pluralKeys}
		}
		for _, required := range []string{locale.Chinese, locale.English} {
			if catalog[required] == nil {
				return nil, fmt.Errorf("missing %s business resources for %s", required, input.Owner)
			}
		}
		registry.owners[input.Owner] = catalog
		copy := BusinessResources{Owner: input.Owner, Definitions: slices.Clone(input.Definitions), Languages: make(map[string][]byte)}
		for raw, data := range input.Languages {
			tag, _ := businessLanguageTag(raw)
			copy.Languages[tag.String()] = slices.Clone(data)
		}
		registry.sources[input.Owner] = copy
	}
	return registry, nil
}

// RegisterBusiness atomically publishes complete catalogs once per owner. Failed
// or duplicate registration never modifies previously published resources.
func RegisterBusiness(bundles ...BusinessResources) error {
	startupCatalogMu.Lock()
	defer startupCatalogMu.Unlock()
	if catalogSealed() {
		return fmt.Errorf("business resources are sealed; registration requires a restart")
	}
	if len(bundles) == 0 {
		return fmt.Errorf("at least one business text resource bundle is required")
	}
	addition, err := CompileBusiness(bundles...)
	if err != nil {
		return err
	}
	for {
		current := businessTemplateRegistry.Load()
		merged := &BusinessRegistry{entries: make(map[Key]string), owners: make(map[string]map[string]*businessLanguage), sources: make(map[string]BusinessResources)}
		if current != nil {
			maps.Copy(merged.entries, current.entries)
			maps.Copy(merged.owners, current.owners)
			maps.Copy(merged.sources, current.sources)
		}
		for owner, catalog := range addition.owners {
			if _, exists := merged.owners[owner]; exists {
				return fmt.Errorf("business text owner is already installed: %s", owner)
			}
			merged.owners[owner] = catalog
			merged.sources[owner] = addition.sources[owner]
		}
		for key, owner := range addition.entries {
			if _, exists := merged.entries[key]; exists {
				return fmt.Errorf("business text key is already installed: %q", key)
			}
			merged.entries[key] = owner
		}
		if businessTemplateRegistry.CompareAndSwap(current, merged) {
			return nil
		}
	}
}

// ValidateBusinessLanguage must run after registration, before starting HTTP,
// consumers or jobs. A syntactically valid language is not necessarily installed.
func ValidateBusinessLanguage(lang string) error {
	return currentBusinessRegistry().ValidateLanguage(lang)
}

func (registry *BusinessRegistry) ValidateLanguage(lang string) error {
	tag, err := businessLanguageTag(lang)
	if err != nil {
		return err
	}
	if registry == nil || len(registry.owners) == 0 {
		return fmt.Errorf("no business resources are registered")
	}
	for _, owner := range slices.Sorted(maps.Keys(registry.owners)) {
		if registry.owners[owner][tag.String()] == nil {
			return fmt.Errorf("missing %s business resources for %s", tag, owner)
		}
	}
	return nil
}

// RenderBusiness inserts supplied primitive values once. An unknown key returns
// found=false; known-key errors return no partial text and never another language.
func RenderBusiness(key Key, lang string, params map[string]any) (string, bool, error) {
	return currentBusinessRegistry().Render(key, lang, params)
}

// RenderBusinessPlural selects a CLDR plural form using count. Count is not
// injected into params; callers explicitly provide every displayed variable.
func RenderBusinessPlural(key Key, lang string, params map[string]any, count any) (string, bool, error) {
	return currentBusinessRegistry().RenderPlural(key, lang, params, count)
}

func (registry *BusinessRegistry) Render(key Key, lang string, params map[string]any) (string, bool, error) {
	return registry.render(key, lang, params, nil, false)
}

func (registry *BusinessRegistry) RenderPlural(key Key, lang string, params map[string]any, count any) (string, bool, error) {
	return registry.render(key, lang, params, count, true)
}

func (registry *BusinessRegistry) render(key Key, lang string, params map[string]any, count any, plural bool) (string, bool, error) {
	if registry == nil {
		return "", false, nil
	}
	owner, found := registry.entries[key]
	if !found {
		return "", false, nil
	}
	tag, err := businessLanguageTag(lang)
	if err != nil {
		return "", true, err
	}
	selected := registry.owners[owner][tag.String()]
	if selected == nil {
		return "", true, fmt.Errorf("missing %s business resources for %s", tag, owner)
	}
	if !plural && selected.plurals[key] {
		return "", true, fmt.Errorf("business text %q requires RenderBusinessPlural", key)
	}
	if params == nil {
		params = map[string]any{}
	} // Never let go-i18n inject PluralCount.
	config := &goi18n.LocalizeConfig{MessageID: string(key), TemplateData: params, TemplateParser: selected.parser}
	if plural {
		quantity, valid := businessPluralCount(count)
		if !valid {
			return "", true, fmt.Errorf("invalid plural count for business text %q", key)
		}
		config.PluralCount = quantity
	}
	text, actual, err := selected.localizer.LocalizeWithTag(config)
	if err != nil || actual != selected.tag {
		// Library errors can include parameter values. Do not expose these, or
		// accept the best-effort/fallback text returned alongside an error.
		return "", true, fmt.Errorf("cannot render business text %q in %s: check required parameters and plural forms", key, tag)
	}
	return text, true, nil
}

func businessLanguageTag(raw string) (language.Tag, error) {
	if raw == "" || strings.TrimSpace(raw) != raw {
		return language.Und, fmt.Errorf("invalid business language %q", raw)
	}
	tag, err := language.Parse(raw)
	base, _, _ := tag.Raw()
	if err != nil || base.String() == "und" {
		return language.Und, fmt.Errorf("invalid business language %q", raw)
	}
	return tag, nil
}
