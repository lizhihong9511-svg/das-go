// Package messages loads fixed bilingual public errors into immutable memory.
// It has no dependency on dynamic translations, a database, Redis, or a model.
package messages

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
)

//go:embed resources/*.json resources/business/*.json resources/templates/*.json
var resources embed.FS

var (
	once    sync.Once
	loadErr error
	catalog map[string]map[int]string
)

func init() { MustLoad() }

// MustLoad validates resources before serving requests or starting consumers.
func MustLoad() {
	once.Do(func() {
		catalog = make(map[string]map[int]string, 2)
		for _, lang := range []string{locale.Chinese, locale.English} {
			data, err := resources.ReadFile("resources/" + lang + ".json")
			if err != nil {
				loadErr = err
				return
			}
			entries, err := decode(data)
			if err != nil {
				loadErr = fmt.Errorf("%s error resources: %w", lang, err)
				return
			}
			if err := validate(entries, lang); err != nil {
				loadErr = err
				return
			}
			catalog[lang] = entries
		}
		businessCatalog, loadErr = loadBusinessCatalog()
		if loadErr == nil {
			faultTemplates, loadErr = loadFaultTemplates()
		}
	})
	if loadErr != nil {
		panic(loadErr)
	}
}

func decode(data []byte) (map[int]string, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil, fmt.Errorf("expected an object")
	}
	out := make(map[int]string)
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("invalid resource key")
		}
		value, err := strconv.Atoi(key)
		if err != nil || strconv.Itoa(value) != key {
			return nil, fmt.Errorf("invalid error code %q", key)
		}
		if _, exists := out[value]; exists {
			return nil, fmt.Errorf("duplicate error code %d", value)
		}
		var message string
		if err := d.Decode(&message); err != nil {
			return nil, err
		}
		if strings.TrimSpace(message) == "" {
			return nil, fmt.Errorf("empty message for %d", value)
		}
		out[value] = message
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing resource data")
	}
	return out, nil
}

func validate(entries map[int]string, lang string) error {
	definitions := code.Definitions()
	if len(entries) != len(definitions) {
		return fmt.Errorf("%s: resources and registered codes differ", lang)
	}
	for _, definition := range definitions {
		value, ok := entries[definition.C]
		if !ok {
			return fmt.Errorf("%s: missing code %d", lang, definition.C)
		}
		// Existing Chinese text is part of the first-batch compatibility contract.
		if lang == locale.Chinese && value != definition.Ext {
			return fmt.Errorf("Chinese text changed for %d", definition.C)
		}
	}
	return nil
}

func Error(value int, lang string) (string, bool) {
	if current := configuredResources.Load(); current != nil {
		tag, err := businessLanguageTag(lang)
		if err != nil {
			return "", false
		}
		text, ok := current.public[tag.String()][value]
		return text, ok
	}
	if lang != locale.English {
		lang = locale.Chinese
	}
	text, ok := catalog[lang][value]
	return text, ok
}

func Success(lang string) string {
	text, _ := fixedPrompt(successKey, lang)
	return text
}
