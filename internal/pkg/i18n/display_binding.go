package i18n

// localDisplayBindings takes its permissions from the same immutable catalog
// used by shared consumers. Publication alone cannot connect a response field.
func localDisplayBindings(catalog *Catalog, service string) map[string]map[string]CatalogField {
	bindings := make(map[string]map[string]CatalogField)
	if catalog == nil {
		return bindings
	}
	for _, route := range catalog.Routes {
		if route.ServiceCode != service {
			continue
		}
		for _, field := range route.Fields {
			if !sharedFieldAllowed(route, field) {
				continue
			}
			key := routeKey(service, route.HTTPMethod, route.RoutePattern)
			if bindings[key] == nil {
				bindings[key] = make(map[string]CatalogField)
			}
			bindings[key][field.FieldPath] = field
		}
	}
	return bindings
}

func localDisplayRules(rules []Rule, fields map[string]CatalogField) []Rule {
	approved := make([]Rule, 0, len(fields))
	for _, rule := range rules {
		field, connected := fields[rule.FieldPath]
		// Compare the declared catalog contract here. The effective source
		// language is resolved independently from the environment setting.
		if connected && rule.Enabled && rule.ResourceCode == field.ResourceCode && rule.FieldCode == field.FieldCode && (rule.SourceLangMode == "INHERIT" || rule.SourceLangMode == "FIXED") && rule.SourceLang == field.SourceLang {
			approved = append(approved, rule)
		}
	}
	return approved
}
