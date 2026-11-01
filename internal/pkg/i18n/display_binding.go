package i18n

// An UNKNOWN field can still prove the route uses the common JSON response
// exit. Its string leaves may be declared centrally after deployment.
func compiledJSONRoutes(catalog *Catalog, service string) map[string]CatalogRoute {
	routes := make(map[string]CatalogRoute)
	if catalog == nil {
		return routes
	}
	for _, route := range catalog.Routes {
		if route.ServiceCode != service || (route.ResponseKind != "JSON" && route.ResponseKind != "YFK" && route.ResponseKind != "DAS" && route.ResponseKind != "API_RESULT" && route.ResponseKind != "CORE") {
			continue
		}
		for _, field := range route.Fields {
			if field.Connected {
				routes[routeKey(service, route.HTTPMethod, route.RoutePattern)] = route
				break
			}
		}
	}
	return routes
}

func effectiveLocalDisplayBindings(source *snapshot, compiled *Catalog, service string) (map[string]map[string]CatalogField, bool) {
	compatible := ServiceCatalogVersion(automaticSnapshotCatalog(source, compiled), service) == ServiceCatalogVersion(compiled, service)
	effective := compiled
	if source != nil && source.Catalog != nil {
		effective = source.Catalog
	}
	bindings := localDisplayBindings(effective, service)
	known := compiledJSONRoutes(compiled, service)
	for key := range bindings {
		if _, exists := known[key]; !exists {
			delete(bindings, key)
		}
	}
	return bindings, compatible
}

// localDisplayBindings derives field eligibility from one immutable catalog
// generation. The caller also checks the compiled automatic route contract.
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
