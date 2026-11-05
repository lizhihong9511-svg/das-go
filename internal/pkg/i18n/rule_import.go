package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"gorm.io/gorm"
)

// RuleImportPackage lists exact display fields, not business values or translations.
// Pending requirements are retained for services/routes not yet integrated. They
// never become rules implicitly, even if a later catalog contains a matching name.
type RuleImportPackage struct {
	FormatVersion int                 `json:"formatVersion"`
	Source        string              `json:"source,omitempty"`
	Fields        []RuleImportField   `json:"fields"`
	Pending       []RuleImportPending `json:"pending,omitempty"`
}

type RuleImportField struct {
	ServiceCode  string `json:"serviceCode"`
	HTTPMethod   string `json:"httpMethod"`
	RoutePattern string `json:"routePattern"`
	FieldPath    string `json:"fieldPath"`
}

type RuleImportPending struct {
	HTTPMethod  string `json:"httpMethod"`
	RequestPath string `json:"requestPath"`
	Field       string `json:"field"`
}

type RuleImportPreview struct {
	BaseVersion               string `json:"baseVersion"`
	CatalogVersion            string `json:"catalogVersion"`
	PackageHash               string `json:"packageHash"`
	FieldCount                int    `json:"fieldCount"`
	AddedCount                int    `json:"addedCount"`
	PreservedCount            int    `json:"preservedCount"`
	PreviouslyConfiguredCount int    `json:"previouslyConfiguredCount"`
	PendingCount              int    `json:"pendingCount"`
}

type RuleImportApplyRequest struct {
	BaseVersion    string `json:"baseVersion"`
	CatalogVersion string `json:"catalogVersion"`
	PackageHash    string `json:"packageHash"`
}

type RuleImportResult struct {
	RuleImportPreview
	Saved        bool   `json:"saved"`
	Unchanged    bool   `json:"unchanged"`
	SavedVersion string `json:"savedVersion"`
	ReleaseID    string `json:"releaseId"`
}

func importLocation(field RuleImportField) string {
	return location(Rule{ServiceCode: field.ServiceCode, HTTPMethod: field.HTTPMethod, RoutePattern: field.RoutePattern, FieldPath: field.FieldPath})
}

func validImportMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func validImportText(text string, max int) bool {
	return text != "" && len(text) <= max && strings.TrimSpace(text) == text && strings.IndexFunc(text, unicode.IsControl) < 0
}

// Normalize only ordering. Paths must be precise: no suffix matching, gateway
// guessing or name-based field selection takes place in the import endpoint.
func normalizeRuleImport(input RuleImportPackage) (RuleImportPackage, string, error) {
	if input.FormatVersion != 1 || len(input.Fields)+len(input.Pending) == 0 || len(input.Fields)+len(input.Pending) > 1000 || len(input.Source) > 512 {
		return RuleImportPackage{}, "", fmt.Errorf("%w: import requires formatVersion 1 and 1 to 1000 field entries", ErrRuleInvalid)
	}
	pkg := input
	pkg.Fields = append([]RuleImportField{}, input.Fields...)
	pkg.Pending = append([]RuleImportPending(nil), input.Pending...)
	seen := map[string]bool{}
	for _, field := range pkg.Fields {
		if !categoryCode.MatchString(field.ServiceCode) || !validImportMethod(field.HTTPMethod) || !validImportText(field.RoutePattern, 255) || !strings.HasPrefix(field.RoutePattern, "/") || strings.ContainsAny(field.RoutePattern, "?#") || validatePath(field.FieldPath) != nil {
			return RuleImportPackage{}, "", fmt.Errorf("%w: invalid import field location", ErrRuleInvalid)
		}
		key := importLocation(field)
		if seen[key] {
			return RuleImportPackage{}, "", fmt.Errorf("%w: duplicate import field", ErrRuleInvalid)
		}
		seen[key] = true
	}
	seen = map[string]bool{}
	for _, pending := range pkg.Pending {
		if !validImportMethod(pending.HTTPMethod) || !validImportText(pending.RequestPath, 1024) || !strings.HasPrefix(pending.RequestPath, "/") || !validImportText(pending.Field, 255) {
			return RuleImportPackage{}, "", fmt.Errorf("%w: invalid pending field", ErrRuleInvalid)
		}
		key := pending.HTTPMethod + "\x00" + pending.RequestPath + "\x00" + pending.Field
		if seen[key] {
			return RuleImportPackage{}, "", fmt.Errorf("%w: duplicate pending field", ErrRuleInvalid)
		}
		seen[key] = true
	}
	sort.Slice(pkg.Fields, func(i, j int) bool { return importLocation(pkg.Fields[i]) < importLocation(pkg.Fields[j]) })
	sort.Slice(pkg.Pending, func(i, j int) bool {
		a, b := pkg.Pending[i], pkg.Pending[j]
		return a.HTTPMethod+"\x00"+a.RequestPath+"\x00"+a.Field < b.HTTPMethod+"\x00"+b.RequestPath+"\x00"+b.Field
	})
	wire, err := json.Marshal(pkg)
	if err != nil {
		return RuleImportPackage{}, "", err
	}
	return pkg, hash(string(wire)), nil
}

// Historical locations deliberately survive catalog deletion and identity changes.
// An initializer is not allowed to revive a user's former configuration. If rule
// history is ever compacted, these locations must be retained before that cleanup.
func previouslyConfiguredLocations(tx *gorm.DB, pkg RuleImportPackage) (map[string]bool, error) {
	services := []string{}
	seen := map[string]bool{}
	for _, field := range pkg.Fields {
		if !seen[field.ServiceCode] {
			services = append(services, field.ServiceCode)
			seen[field.ServiceCode] = true
		}
	}
	configured := map[string]bool{}
	if len(services) == 0 {
		return configured, nil
	}
	var rules []Rule
	err := tx.Table("sys_i18n_rule AS r").
		Select("DISTINCT r.service_code,r.http_method,r.route_pattern,r.field_path").
		Where("r.release_id = ? AND r.service_code IN ?", currentRuleSet, services).Scan(&rules).Error
	if err != nil {
		return nil, err
	}
	for _, rule := range rules {
		configured[location(rule)] = true
	}
	return configured, nil
}

func selectImportChanges(tx *gorm.DB, pkg RuleImportPackage, packageHash string, current Release, previous []Rule, catalog *Catalog) (RuleImportPreview, []publicationChange, error) {
	preview := RuleImportPreview{BaseVersion: strconv.FormatUint(current.ID, 10), CatalogVersion: catalog.Version,
		PackageHash: packageHash, FieldCount: len(pkg.Fields), PendingCount: len(pkg.Pending)}
	currentLocations := map[string]bool{}
	for _, rule := range previous {
		currentLocations[location(rule)] = true
	}
	history, err := previouslyConfiguredLocations(tx, pkg)
	if err != nil {
		return preview, nil, err
	}
	fields := catalogFields(catalog)
	changes := []publicationChange{}
	for _, field := range pkg.Fields {
		key := importLocation(field)
		if currentLocations[key] {
			preview.PreservedCount++
			continue
		}
		if history[key] {
			preview.PreviouslyConfiguredCount++
			continue
		}
		item, exists := fields[key]
		if !exists {
			return preview, nil, fmt.Errorf("%w: unknown import field %s %s %s %s", ErrRuleInvalid, field.ServiceCode, field.HTTPMethod, field.RoutePattern, field.FieldPath)
		}
		// Reuse the ordinary publication validation and translation identities.
		selected, err := publicationChanges([]RouteChange{{RouteID: item.route.ID, Fields: []FieldChange{{FieldID: item.field.ID, Enabled: true}}}}, catalog)
		if err != nil {
			return preview, nil, err
		}
		changes = append(changes, selected...)
		preview.AddedCount++
	}
	return preview, changes, nil
}

// PreviewRuleImport does not create releases, rules or saved preview records.
func (e *Engine) PreviewRuleImport(ctx context.Context, input RuleImportPackage) (RuleImportPreview, error) {
	pkg, digest, err := normalizeRuleImport(input)
	if err != nil {
		return RuleImportPreview{}, err
	}
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, managementWriteBudget)
	defer cancel()
	var preview RuleImportPreview
	err = e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			current, err := latest(tx)
			if err != nil {
				return err
			}
			catalog := e.activeCatalog()
			if current.CatalogVersion != "" && current.CatalogVersion != catalog.Version {
				catalog, err = loadCatalogSnapshot(tx, current.CatalogVersion)
				if err != nil {
					return err
				}
			}
			var previous []Rule
			if current.ID != 0 {
				if err := tx.Where("release_id = ?", currentRuleSet).Find(&previous).Error; err != nil {
					return err
				}
			}
			preview, _, err = selectImportChanges(tx, pkg, digest, current, previous, catalog)
			return err
		})
	})
	return preview, err
}

func (e *Engine) ApplyRuleImport(ctx context.Context, input RuleImportPackage, request RuleImportApplyRequest) (RuleImportResult, error) {
	pkg, digest, err := normalizeRuleImport(input)
	if err != nil {
		return RuleImportResult{}, err
	}
	if request.PackageHash != digest {
		return RuleImportResult{}, fmt.Errorf("%w: import file changed since preview", ErrRuleInvalid)
	}
	base, err := parseRuleVersion(request.BaseVersion)
	if err != nil {
		return RuleImportResult{}, err
	}
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	catalog := e.activeCatalog()
	if request.CatalogVersion == "" {
		return RuleImportResult{}, ErrRuleCatalogChanged
	}
	result := RuleImportResult{}
	release, written, err := e.publishRuleSnapshot(ctx, base, request.CatalogVersion, catalog,
		func(tx *gorm.DB, current Release, previous []Rule, publicationCatalog *Catalog) ([]publicationChange, error) {
			preview, changes, err := selectImportChanges(tx, pkg, digest, current, previous, publicationCatalog)
			result.RuleImportPreview = preview
			return changes, err
		})
	if err != nil {
		return RuleImportResult{}, err
	}
	result.Saved = release.ID != 0
	result.Unchanged = !written
	result.ReleaseID = strconv.FormatUint(release.ID, 10)
	result.SavedVersion = result.ReleaseID
	return result, nil
}
