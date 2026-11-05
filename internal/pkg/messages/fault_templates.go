package messages

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

// This display template has an independent resource identity and no public
// numeric error code. It shares the fixed service templates' restricted syntax.
const faultTripDescriptionKey Key = "fault.trip_description"

var faultTemplates map[string]*template.Template

func loadFaultTemplates() (map[string]*template.Template, error) {
	chinese, err := resources.ReadFile("resources/templates/" + locale.Chinese + ".json")
	if err != nil {
		return nil, err
	}
	english, err := resources.ReadFile("resources/templates/" + locale.English + ".json")
	if err != nil {
		return nil, err
	}
	return compileFaultTemplates(chinese, english)
}

func compileFaultTemplates(chinese, english []byte) (map[string]*template.Template, error) {
	definition := Definition{Params: map[string]ParamType{"OccurredAt": StringParam, "DeviceName": StringParam}}
	compiled := make(map[string]*template.Template, 2)
	for _, resource := range []struct {
		lang string
		data []byte
	}{{locale.Chinese, chinese}, {locale.English, english}} {
		entries, err := decodeBusiness(resource.data)
		if err != nil {
			return nil, fmt.Errorf("%s fault display templates: %w", resource.lang, err)
		}
		message, present := entries[faultTripDescriptionKey]
		if len(entries) != 1 || !present {
			return nil, fmt.Errorf("%s fault display template resources differ from declared keys", resource.lang)
		}
		value, err := compileServiceTemplate(message, definition)
		if err != nil {
			return nil, fmt.Errorf("%s fault display template: %w", resource.lang, err)
		}
		compiled[resource.lang] = value
	}
	return compiled, nil
}

// FaultTripDescription inserts two original strings into a fixed display
// template. The input values are never interpreted as template or format code.
// Empty parameters or a rendering failure return false for source-text fallback.
func FaultTripDescription(lang, occurredAt, deviceName string) (string, bool) {
	if strings.TrimSpace(occurredAt) == "" || strings.TrimSpace(deviceName) == "" {
		return "", false
	}
	if lang != locale.English {
		lang = locale.Chinese
	}
	selected := faultTemplates[lang]
	if selected == nil {
		return "", false
	}
	var output bytes.Buffer
	if err := selected.Execute(&output, map[string]string{"OccurredAt": occurredAt, "DeviceName": deviceName}); err != nil {
		return "", false
	}
	return output.String(), true
}
