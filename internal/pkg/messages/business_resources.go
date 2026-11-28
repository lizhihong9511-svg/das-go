package messages

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
)

// NewBusinessRegistrar returns a service's one-time startup hook. A service may
// start with an empty catalog until its first enum label or template is added.
func NewBusinessRegistrar(owner string, files fs.FS, enums func() ([]BusinessDefinition, error), templates func() []BusinessDefinition) func() error {
	return sync.OnceValue(func() error {
		enumDefinitions, err := enums()
		if err != nil {
			return fmt.Errorf("%s business enums: %w", owner, err)
		}
		definitions := slices.Concat(enumDefinitions, templates())
		empty := len(definitions) == 0
		bundle, err := loadBusinessResources(owner, definitions, files, "resources", empty)
		if err != nil {
			return fmt.Errorf("%s business catalog: %w", owner, err)
		}
		if empty {
			return nil
		}
		if err := RegisterBusiness(bundle); err != nil {
			return fmt.Errorf("%s business catalog: %w", owner, err)
		}
		return nil
	})
}

// LoadBusinessResources recursively aggregates JSON from language directories.
// It checks JSON shape/duplicates, but does not compile or register templates.
// RegisterBusiness performs semantic validation once before consumers start.
func LoadBusinessResources(owner string, definitions []BusinessDefinition, files fs.FS, root string) (BusinessResources, error) {
	return loadBusinessResources(owner, definitions, files, root, false)
}

func loadBusinessResources(owner string, definitions []BusinessDefinition, files fs.FS, root string, expectEmpty bool) (BusinessResources, error) {
	if files == nil {
		return BusinessResources{}, fmt.Errorf("business resource filesystem is nil")
	}
	if !fs.ValidPath(root) || strings.Contains(root, `\`) {
		return BusinessResources{}, fmt.Errorf("invalid business resource root %q", root)
	}
	directories, err := fs.ReadDir(files, root)
	if err != nil {
		return BusinessResources{}, err
	}
	bundle := BusinessResources{Owner: owner, Definitions: append([]BusinessDefinition(nil), definitions...), Languages: make(map[string][]byte)}
	for _, directory := range directories {
		if !directory.IsDir() {
			return BusinessResources{}, fmt.Errorf("business resource language path %q is not a directory", path.Join(root, directory.Name()))
		}
		tag, err := businessLanguageTag(directory.Name())
		if err != nil {
			return BusinessResources{}, err
		}
		lang := tag.String()
		if _, exists := bundle.Languages[lang]; exists {
			return BusinessResources{}, fmt.Errorf("duplicate business language directory %s", lang)
		}
		directoryPath := path.Join(root, directory.Name())
		data, err := loadBusinessLanguage(files, directoryPath)
		if err != nil {
			return BusinessResources{}, fmt.Errorf("%s %s business resources: %w", owner, lang, err)
		}
		if expectEmpty && data != nil {
			return BusinessResources{}, fmt.Errorf("%s has business messages in %s but no definitions", owner, directoryPath)
		}
		if !expectEmpty && data == nil {
			return BusinessResources{}, fmt.Errorf("%s: no business messages found below %s", owner, directoryPath)
		}
		bundle.Languages[lang] = data
	}
	return bundle, nil
}

func loadBusinessLanguage(files fs.FS, directory string) ([]byte, error) {
	entries := make(map[string]json.RawMessage)
	origins := make(map[string]string)
	err := fs.WalkDir(files, directory, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(name) != ".json" {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("business resource %q is not a regular file", name)
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		decoded, err := uniqueBusinessObject(data)
		if err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		for key, value := range decoded {
			if _, err := decodeBusinessForms(value); err != nil {
				return fmt.Errorf("decode %s key %q: %w", name, key, err)
			}
			if previous, exists := origins[key]; exists {
				return fmt.Errorf("duplicate business message key %q in %s and %s", key, previous, name)
			}
			entries[key], origins[key] = value, name
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
	return json.Marshal(entries)
}

// Decode both the top-level map and plural objects without silently accepting
// duplicate JSON properties (encoding/json's normal map decode overwrites them).
func uniqueBusinessObject(data []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	opening, err := decoder.Token()
	if err != nil || opening != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	result := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("expected a JSON key")
		}
		if _, exists := result[key]; exists {
			return nil, fmt.Errorf("duplicate business message key %q", key)
		}
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, err
		}
		result[key] = raw
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing JSON")
	}
	return result, nil
}

func decodeBusinessMessages(data []byte) (map[Key]map[string]string, error) {
	object, err := uniqueBusinessObject(data)
	if err != nil {
		return nil, err
	}
	result := make(map[Key]map[string]string, len(object))
	for key, raw := range object {
		forms, err := decodeBusinessForms(raw)
		if err != nil {
			return nil, fmt.Errorf("business text %q: %w", key, err)
		}
		result[Key(key)] = forms
	}
	return result, nil
}

func decodeBusinessForms(data []byte) (map[string]string, error) {
	raw := bytes.TrimSpace(data)
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty message")
	}
	forms := make(map[string]string)
	if raw[0] == '{' {
		object, err := uniqueBusinessObject(raw)
		if err != nil {
			return nil, err
		}
		for name, value := range object {
			switch name {
			case "zero", "one", "two", "few", "many", "other":
			default:
				return nil, fmt.Errorf("unknown plural form %q", name)
			}
			var text string
			if err := json.Unmarshal(value, &text); err != nil || strings.TrimSpace(text) == "" {
				return nil, fmt.Errorf("plural form %s must be nonblank text", name)
			}
			forms[name] = text
		}
	} else {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil || strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("message must be nonblank text or a plural object")
		}
		forms["other"] = text
	}
	if forms["other"] == "" {
		return nil, fmt.Errorf("plural message requires other")
	}
	return forms, nil
}
