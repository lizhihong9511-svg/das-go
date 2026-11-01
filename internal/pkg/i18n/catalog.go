package i18n

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"sync"
)

// Catalog is a generated source-shape snapshot, never an observation of live payloads.
type Catalog struct {
	Version          string         `json:"catalogVersion"`
	AutomaticVersion string         `json:"automaticCatalogVersion,omitempty"`
	Routes           []CatalogRoute `json:"routes"`
}

type CatalogRoute struct {
	ID           string         `json:"routeId"`
	ServiceCode  string         `json:"serviceCode"`
	ServiceName  string         `json:"serviceName"`
	ModuleCode   string         `json:"moduleCode"`
	ModuleName   string         `json:"moduleName"`
	HTTPMethod   string         `json:"httpMethod"`
	RoutePattern string         `json:"routePattern"`
	Title        string         `json:"title"`
	Behavior     string         `json:"behavior"`
	ResponseKind string         `json:"responseKind"`
	ReviewStatus string         `json:"reviewStatus"` // Deprecated: informational only; not an approval gate.
	Reason       string         `json:"reason"`
	SourcePath   string         `json:"sourcePath"`
	SourceLine   int            `json:"sourceLine"`
	Handler      string         `json:"handler"`
	Fields       []CatalogField `json:"fields"`
}

type CatalogField struct {
	Origin       string `json:"origin,omitempty"`
	ID           string `json:"fieldId"`
	Name         string `json:"name"`
	FieldPath    string `json:"fieldPath"`
	ValueType    string `json:"valueType"`
	ResourceCode string `json:"resourceCode"`
	FieldCode    string `json:"fieldCode"`
	SourceLang   string `json:"sourceLang"`
	ReviewStatus string `json:"reviewStatus"` // Deprecated: informational only; not an approval gate.
	Reason       string `json:"reason"`
	CanTranslate bool   `json:"canTranslate"`
	Connected    bool   `json:"connected"`
	SourcePath   string `json:"sourcePath"`
	SourceLine   int    `json:"sourceLine"`
}

//go:embed catalog_data.json.gz
var catalogData []byte

var catalogOnce sync.Once
var catalogSnapshot Catalog

// DefaultCatalog returns a deep copy: callers cannot change the process's
// generated directory, field capabilities, or its content-derived version.
func DefaultCatalog() *Catalog {
	catalogOnce.Do(func() {
		reader, err := gzip.NewReader(bytes.NewReader(catalogData))
		if err != nil {
			panic("invalid compressed internationalization catalog: " + err.Error())
		}
		data, err := io.ReadAll(io.LimitReader(reader, 32<<20))
		_ = reader.Close()
		if err != nil {
			panic("unreadable internationalization catalog: " + err.Error())
		}
		if err := json.Unmarshal(data, &catalogSnapshot); err != nil {
			panic("invalid embedded internationalization catalog: " + err.Error())
		}
		content, err := json.Marshal(catalogSnapshot.Routes)
		if err != nil {
			panic(err)
		}
		digest := sha256.Sum256(content)
		catalogSnapshot.Version = hex.EncodeToString(digest[:])
	})
	result := catalogSnapshot
	result.Routes = make([]CatalogRoute, len(catalogSnapshot.Routes))
	for i, route := range catalogSnapshot.Routes {
		result.Routes[i] = cloneCatalogRoute(route)
	}
	return &result
}

func cloneCatalogRoute(route CatalogRoute) CatalogRoute {
	route.Fields = append([]CatalogField(nil), route.Fields...)
	return route
}

func (c *Catalog) Route(id string) (CatalogRoute, bool) {
	if c != nil {
		for _, route := range c.Routes {
			if route.ID == id {
				return cloneCatalogRoute(route), true
			}
		}
	}
	return CatalogRoute{}, false
}

func (c *Catalog) Field(routeID, fieldID string) (CatalogField, bool) {
	if c != nil {
		for _, route := range c.Routes {
			if route.ID != routeID {
				continue
			}
			for _, field := range route.Fields {
				if field.ID == fieldID {
					return field, true
				}
			}
		}
	}
	return CatalogField{}, false
}
