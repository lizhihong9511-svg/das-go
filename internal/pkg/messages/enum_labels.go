package messages

import (
	"fmt"
	"slices"
)

// EnumLabels maps stable enum values to fixed business text keys. It neither
// registers resources nor chooses a language. Its zero value is an empty map.
// Construct one per enum type; enum identity remains independent of its label.
type EnumLabels[K comparable] struct {
	keys map[K]Key
}

// NewEnumLabels copies the mapping so later caller changes cannot alter labels.
// Resource keys are validated by the service's normal startup registration.
func NewEnumLabels[K comparable](keys map[K]Key) EnumLabels[K] {
	copied := make(map[K]Key, len(keys))
	for value, key := range keys {
		copied[value] = key
	}
	return EnumLabels[K]{keys: copied}
}

// Label resolves a known enum value using a registered, parameter-free template.
// Unknown values return found=false even for an unsupported language, allowing
// callers to preserve their legacy unknown-value behavior. Known values return
// found=true on errors, with no partial text and no fallback to another language.
func (labels EnumLabels[K]) Label(value K, lang string) (string, bool, error) {
	key, found := labels.keys[value]
	if !found {
		return "", false, nil
	}
	text, found, err := RenderBusiness(key, lang, nil)
	if err != nil {
		return "", true, err
	}
	if !found {
		return "", true, fmt.Errorf("enum label business text is not registered: %s", key)
	}
	return text, true, nil
}

// Definitions returns fresh parameter-free definitions, sorted by key. Multiple
// enum values may share a key; the service only needs to declare that key once.
func (labels EnumLabels[K]) Definitions() []BusinessDefinition {
	keys := make(map[Key]struct{}, len(labels.keys))
	for _, key := range labels.keys {
		keys[key] = struct{}{}
	}
	return sortedEnumDefinitions(keys)
}

// CollectEnumDefinitions combines enum groups into fresh, sorted definitions.
// It accepts only generated enum definitions, including repeated keys. Key ownership
// and resource completeness remain the responsibility of startup validation.
func CollectEnumDefinitions(groups ...[]BusinessDefinition) ([]BusinessDefinition, error) {
	keys := make(map[Key]struct{})
	for _, definitions := range groups {
		for _, definition := range definitions {
			if !definition.enumLabel {
				return nil, fmt.Errorf("enum label %q must come from EnumLabels.Definitions", definition.Key)
			}
			keys[definition.Key] = struct{}{}
		}
	}
	return sortedEnumDefinitions(keys), nil
}

func sortedEnumDefinitions(keys map[Key]struct{}) []BusinessDefinition {
	ordered := make([]Key, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	slices.Sort(ordered)
	definitions := make([]BusinessDefinition, len(ordered))
	for i, key := range ordered {
		definitions[i] = BusinessDefinition{Key: key, enumLabel: true}
	}
	return definitions
}
