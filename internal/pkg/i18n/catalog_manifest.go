package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

const ServiceManifestSchemaVersion = 1
const serviceManifestMaxBytes = 32 << 20

// ServiceManifest is a build artifact, not authorization to activate a catalog.
type ServiceManifest struct {
	SchemaVersion         int            `json:"schemaVersion"`
	ServiceCode           string         `json:"serviceCode"`
	BuildRevision         string         `json:"buildRevision"`
	CatalogVersion        string         `json:"catalogVersion"`
	ServiceCatalogVersion string         `json:"serviceCatalogVersion"`
	Routes                []CatalogRoute `json:"routes"`
}

func CatalogServiceCodes() []string {
	return []string{"das-config-server", "das-basic-server", "das-dispatch-server", "das-graph-server", "das-fault-server", "das-forecast-server"}
}

func catalogServiceKnown(service string) bool {
	for _, known := range CatalogServiceCodes() {
		if service == known {
			return true
		}
	}
	return false
}

// CanonicalCatalog preserves every review/display field and owns all slices.
// Content identity excludes only the supplied catalogVersion itself.
func CanonicalCatalog(catalog *Catalog) (*Catalog, error) {
	if catalog == nil || catalog.Routes == nil {
		return nil, fmt.Errorf("catalog routes are required")
	}
	result := &Catalog{AutomaticVersion: catalog.AutomaticVersion, Routes: make([]CatalogRoute, len(catalog.Routes))}
	routeIDs, locations := map[string]bool{}, map[string]bool{}
	for i, original := range catalog.Routes {
		route := cloneCatalogRoute(original)
		key := routeKey(route.ServiceCode, route.HTTPMethod, route.RoutePattern)
		if route.ID == "" || routeIDs[route.ID] || locations[key] {
			return nil, fmt.Errorf("duplicate or empty catalog route identity")
		}
		routeIDs[route.ID], locations[key] = true, true
		if route.Fields == nil {
			route.Fields = []CatalogField{}
		}
		fieldIDs, paths := map[string]bool{}, map[string]bool{}
		for _, field := range route.Fields {
			if field.ID == "" || fieldIDs[field.ID] || paths[field.FieldPath] {
				return nil, fmt.Errorf("duplicate or empty catalog field identity for %s", route.ID)
			}
			fieldIDs[field.ID], paths[field.FieldPath] = true, true
		}
		sort.Slice(route.Fields, func(i, j int) bool { return route.Fields[i].FieldPath < route.Fields[j].FieldPath })
		result.Routes[i] = route
	}
	sort.Slice(result.Routes, func(i, j int) bool {
		left, right := result.Routes[i], result.Routes[j]
		if left.ServiceCode != right.ServiceCode {
			return left.ServiceCode < right.ServiceCode
		}
		if left.RoutePattern != right.RoutePattern {
			return left.RoutePattern < right.RoutePattern
		}
		return left.HTTPMethod < right.HTTPMethod
	})
	data, err := json.Marshal(result.Routes)
	if err != nil {
		return nil, err
	}
	if result.AutomaticVersion != "" {
		data, err = json.Marshal(struct {
			AutomaticVersion string
			Routes           []CatalogRoute
		}{result.AutomaticVersion, result.Routes})
		if err != nil {
			return nil, err
		}
	}
	result.Version = hash(string(data))
	return result, nil
}

// ServiceCatalogVersion fingerprints service contract and admission metadata.
// Display labels and source locations cannot change this hash.
func ServiceCatalogVersion(catalog *Catalog, service string) string {
	if catalog == nil || !catalogServiceKnown(service) {
		return ""
	}
	type fieldContract struct {
		ID           string `json:"fieldId"`
		Path         string `json:"fieldPath"`
		Type         string `json:"valueType"`
		Resource     string `json:"resourceCode"`
		Field        string `json:"fieldCode"`
		SourceLang   string `json:"sourceLang"`
		CanTranslate bool   `json:"canTranslate"`
		Connected    bool   `json:"connected"`
	}
	type routeContract struct {
		ID           string          `json:"routeId"`
		Method       string          `json:"httpMethod"`
		Pattern      string          `json:"routePattern"`
		Behavior     string          `json:"behavior"`
		ResponseKind string          `json:"responseKind"`
		Fields       []fieldContract `json:"fields"`
	}
	routes := []routeContract{}
	for _, route := range catalog.Routes {
		if route.ServiceCode != service {
			continue
		}
		// Operation labels are display metadata, not a runtime contract boundary.
		item := routeContract{ID: route.ID, Method: route.HTTPMethod, Pattern: route.RoutePattern, ResponseKind: route.ResponseKind, Fields: []fieldContract{}}
		for _, field := range route.Fields {
			item.Fields = append(item.Fields, fieldContract{ID: field.ID, Path: field.FieldPath, Type: field.ValueType, Resource: field.ResourceCode, Field: field.FieldCode, SourceLang: field.SourceLang, CanTranslate: field.CanTranslate, Connected: field.Connected})
		}
		sort.Slice(item.Fields, func(i, j int) bool { return item.Fields[i].ID < item.Fields[j].ID })
		routes = append(routes, item)
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].ID < routes[j].ID })
	data, _ := json.Marshal(struct {
		Service string          `json:"serviceCode"`
		Routes  []routeContract `json:"routes"`
	}{service, routes})
	return hash(string(data))
}

func NewServiceManifest(catalog *Catalog, service, buildRevision string) (ServiceManifest, error) {
	if !catalogServiceKnown(service) || len(buildRevision) > 256 || !utf8.ValidString(buildRevision) || strings.ContainsAny(buildRevision, "\r\n\x00") {
		return ServiceManifest{}, fmt.Errorf("invalid manifest service or build revision")
	}
	if catalog == nil {
		return ServiceManifest{}, fmt.Errorf("catalog is required")
	}
	selected := &Catalog{Routes: []CatalogRoute{}}
	for _, route := range catalog.Routes {
		if route.ServiceCode == service {
			selected.Routes = append(selected.Routes, route)
		}
	}
	canonical, err := CanonicalCatalog(selected)
	if err != nil {
		return ServiceManifest{}, err
	}
	if err := validateManifestRoutes(canonical, service); err != nil {
		return ServiceManifest{}, err
	}
	return ServiceManifest{SchemaVersion: ServiceManifestSchemaVersion, ServiceCode: service, BuildRevision: buildRevision, CatalogVersion: canonical.Version, ServiceCatalogVersion: ServiceCatalogVersion(canonical, service), Routes: canonical.Routes}, nil
}

func ParseServiceManifest(data []byte, expected string) (*Catalog, error) {
	if !catalogServiceKnown(expected) || len(data) == 0 || len(data) > serviceManifestMaxBytes || !utf8.Valid(data) {
		return nil, fmt.Errorf("invalid manifest service or size")
	}
	if err := checkManifestJSONKeys(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var manifest ServiceManifest
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode service manifest: %w", err)
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return nil, fmt.Errorf("service manifest contains trailing data")
	}
	if manifest.SchemaVersion != ServiceManifestSchemaVersion || manifest.ServiceCode != expected || len(manifest.BuildRevision) > 256 || strings.ContainsAny(manifest.BuildRevision, "\r\n\x00") {
		return nil, fmt.Errorf("service manifest version or service mismatch")
	}
	canonical, err := CanonicalCatalog(&Catalog{Routes: manifest.Routes})
	if err != nil {
		return nil, err
	}
	if err := validateManifestRoutes(canonical, expected); err != nil {
		return nil, err
	}
	if manifest.CatalogVersion != canonical.Version || manifest.ServiceCatalogVersion != ServiceCatalogVersion(canonical, expected) {
		return nil, fmt.Errorf("service manifest content hash mismatch")
	}
	return canonical, nil
}

// encoding/json otherwise accepts duplicate object keys by silently keeping the
// last value, which is unsuitable for a reviewed, content-addressed artifact.
func checkManifestJSONKeys(decoder *json.Decoder, depth int) error {
	if depth > 32 {
		return fmt.Errorf("service manifest JSON is too deeply nested")
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, compound := token.(json.Delim)
	if !compound {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return fmt.Errorf("duplicate service manifest JSON key")
			}
			seen[name] = true
			if err := checkManifestJSONKeys(decoder, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for decoder.More() {
			if err := checkManifestJSONKeys(decoder, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("invalid service manifest JSON delimiter")
	}
	_, err = decoder.Token()
	return err
}

func validateManifestRoutes(catalog *Catalog, service string) error {
	for _, route := range catalog.Routes {
		if route.ServiceCode != service || route.ID != hash(routeKey(service, route.HTTPMethod, route.RoutePattern))[:32] {
			return fmt.Errorf("invalid service manifest route identity")
		}
		if !strings.HasPrefix(route.RoutePattern, "/") || strings.ContainsAny(route.RoutePattern, "\r\n\x00") || len(route.RoutePattern) > 255 {
			return fmt.Errorf("invalid service manifest route pattern")
		}
		switch route.HTTPMethod {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE":
		default:
			return fmt.Errorf("invalid service manifest HTTP method")
		}
		for _, field := range route.Fields {
			if field.ID != hash(route.ID + "\x00" + field.FieldPath)[:32] || field.FieldPath == "" || strings.ContainsAny(field.FieldPath, "\r\n\x00") {
				return fmt.Errorf("invalid service manifest field identity")
			}
			if field.Connected && route.ResponseKind != "JSON" && route.ResponseKind != "YFK" && route.ResponseKind != "DAS" && route.ResponseKind != "API_RESULT" && route.ResponseKind != "CORE" {
				return fmt.Errorf("connected manifest field requires a JSON response exit")
			}
			if field.CanTranslate && !displayFieldSupported(route, field) {
				return fmt.Errorf("translatable manifest field has unsupported contract or identity")
			}
		}
	}
	return nil
}
