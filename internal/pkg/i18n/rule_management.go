package i18n

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	ErrRuleVersionConflict = errors.New("i18n rule publication base changed")
	ErrRuleCatalogChanged  = errors.New("i18n rule catalog changed")
	ErrRuleInvalid         = errors.New("invalid i18n rule publication")
	ErrRuleNotFound        = errors.New("i18n rule resource not found")
)

type FieldChange struct {
	FieldID string `json:"fieldId"`
	Enabled bool   `json:"enabled"`
}

type RouteChange struct {
	RouteID string        `json:"routeId"`
	Fields  []FieldChange `json:"fields"`
}

type PublishRequest struct {
	BaseVersion    string        `json:"baseVersion"`
	CatalogVersion string        `json:"catalogVersion"`
	Changes        []RouteChange `json:"changes"`
}

type publicationChange struct {
	rule     Rule
	allowNew bool
}

// Rule snapshots are management writes, not individual model translation saves.
const managementWriteBudget = 10 * time.Second

type ruleSnapshotChanges func(*gorm.DB, Release, []Rule, *Catalog) ([]publicationChange, error)

// PublishRules saves a complete immutable snapshot. Applying that snapshot to an
// instance is a separate operation: a successful commit must remain distinguishable
// from a failed instance reload.
func (e *Engine) PublishRules(ctx context.Context, request PublishRequest, catalog *Catalog) (Release, error) {
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	if catalog == nil || request.CatalogVersion == "" {
		return Release{}, ErrRuleCatalogChanged
	}
	base, err := parseRuleVersion(request.BaseVersion)
	if err != nil {
		return Release{}, err
	}
	release, _, err := e.publishRuleSnapshot(ctx, base, request.CatalogVersion, catalog,
		func(_ *gorm.DB, _ Release, _ []Rule, publicationCatalog *Catalog) ([]publicationChange, error) {
			return publicationChanges(request.Changes, publicationCatalog)
		})
	return release, err
}

// The caller holds catalogMu. Selection runs inside every transaction attempt,
// before archiving the current release, so imports never race an online edit.
func (e *Engine) publishRuleSnapshot(ctx context.Context, base uint64, catalogVersion string, catalog *Catalog, selectChanges ruleSnapshotChanges) (Release, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, managementWriteBudget)
	defer cancel()
	var saved Release
	written := false
	for attempt := 0; ; attempt++ {
		// Every retry starts a new database transaction and checks the base again.
		// SQLite may reject a read-snapshot upgrade with SQLITE_BUSY even when a
		// competing writer has already committed the new release.
		err := e.translationConnection(ctx, func(db *gorm.DB) error {
			return db.Transaction(func(tx *gorm.DB) error {
				var current []Release
				if err := tx.Where("status = ?", "PUBLISHED").Limit(2).Find(&current).Error; err != nil {
					return err
				}
				if len(current) > 1 {
					return fmt.Errorf("i18n publication: multiple current releases")
				}
				currentID := uint64(0)
				if len(current) == 1 {
					currentID = current[0].ID
				}
				if currentID != base {
					return ErrRuleVersionConflict
				}
				if len(current) == 1 && current[0].CatalogVersion != "" && current[0].CatalogVersion != catalogVersion {
					return ErrRuleCatalogChanged
				}
				publicationCatalog := catalog
				if publicationCatalog.Version != catalogVersion {
					// A saved catalog can precede this instance's reload. Resolve it
					// from the same transaction instead of requiring a loaded snapshot.
					if len(current) != 1 || current[0].CatalogVersion == "" {
						return ErrRuleCatalogChanged
					}
					var err error
					publicationCatalog, err = loadCatalogSnapshot(tx, current[0].CatalogVersion)
					if err != nil {
						return err
					}
				}
				var previous []Rule
				if currentID != 0 {
					if err := tx.Where("release_id = ?", currentID).Find(&previous).Error; err != nil {
						return err
					}
				}
				var head Release
				if len(current) == 1 {
					head = current[0]
				}
				changes, err := selectChanges(tx, head, previous, publicationCatalog)
				if err != nil {
					return err
				}
				if len(changes) == 0 {
					saved, written = head, false
					return nil
				}
				if currentID != 0 {
					archived := tx.Model(&Release{}).Where("id = ? AND status = ?", base, "PUBLISHED").UpdateColumn("status", "ARCHIVED")
					if archived.Error != nil {
						return archived.Error
					}
					if archived.RowsAffected != 1 {
						return ErrRuleVersionConflict
					}
				}
				release := Release{Status: "PUBLISHED", BaseVersion: base, CreatedAt: time.Now().UTC()}
				if err := tx.Create(&release).Error; err != nil {
					return err
				}
				rules := mergePublishedRules(previous, changes, release.ID)
				if len(current) == 1 && current[0].CatalogVersion != "" {
					release.CatalogVersion = current[0].CatalogVersion
					var versionErr error
					release.ServiceVersions, versionErr = nextServiceVersions(current[0], publicationCatalog, publicationCatalog, previous, rules, release.ID)
					if versionErr != nil {
						return versionErr
					}
					if err := tx.Model(&release).Updates(map[string]any{"catalog_version": release.CatalogVersion, "service_versions": release.ServiceVersions}).Error; err != nil {
						return err
					}
				}
				if len(rules) > 0 {
					if err := tx.CreateInBatches(rules, 100).Error; err != nil {
						return err
					}
				}
				saved, written = release, true
				return nil
			})
		})
		if err == nil {
			return saved, written, nil
		}
		if ctx.Err() != nil {
			return Release{}, false, ctx.Err()
		}
		if attempt >= 7 || !rulePublicationBusy(err) {
			return Release{}, false, err
		}
		timer := time.NewTimer(time.Duration(attempt+1) * 5 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return Release{}, false, ctx.Err()
		case <-timer.C:
		}
	}
}

func parseRuleVersion(value string) (uint64, error) {
	version, err := strconv.ParseUint(value, 10, 64)
	if err != nil || strconv.FormatUint(version, 10) != value {
		return 0, fmt.Errorf("%w: baseVersion must be a canonical unsigned decimal string", ErrRuleInvalid)
	}
	return version, nil
}

func publicationChanges(changes []RouteChange, catalog *Catalog) ([]publicationChange, error) {
	if len(changes) == 0 || len(changes) > 1000 {
		return nil, fmt.Errorf("%w: changes must contain 1 to 1000 routes", ErrRuleInvalid)
	}
	seenRoutes, seenLocations := make(map[string]bool), make(map[string]bool)
	var result []publicationChange
	for _, change := range changes {
		if seenRoutes[change.RouteID] {
			return nil, fmt.Errorf("%w: duplicate route", ErrRuleInvalid)
		}
		seenRoutes[change.RouteID] = true
		route, found := catalog.Route(change.RouteID)
		if !found {
			return nil, fmt.Errorf("%w: unknown route", ErrRuleInvalid)
		}
		if len(change.Fields) == 0 || len(change.Fields) > 1000 || len(result)+len(change.Fields) > 1000 {
			return nil, fmt.Errorf("%w: publication must contain 1 to 1000 field changes", ErrRuleInvalid)
		}
		seenFields := make(map[string]bool)
		for _, fieldChange := range change.Fields {
			if seenFields[fieldChange.FieldID] {
				return nil, fmt.Errorf("%w: duplicate field", ErrRuleInvalid)
			}
			seenFields[fieldChange.FieldID] = true
			field, found := catalog.Field(change.RouteID, fieldChange.FieldID)
			if !found {
				return nil, fmt.Errorf("%w: unknown field", ErrRuleInvalid)
			}
			supported := displayFieldSupported(route, field)
			if fieldChange.Enabled && !supported {
				return nil, fmt.Errorf("%w: field is not supported for Chinese to English display", ErrRuleInvalid)
			}
			if fieldChange.Enabled && !field.Connected {
				return nil, fmt.Errorf("%w: response exit is not connected", ErrRuleInvalid)
			}
			validPath := validatePath(field.FieldPath) == nil
			validClassification := categoryCode.MatchString(field.ResourceCode) && categoryCode.MatchString(field.FieldCode)
			if fieldChange.Enabled && !validPath {
				return nil, fmt.Errorf("%w: field path is not supported", ErrRuleInvalid)
			}
			if fieldChange.Enabled && !validClassification {
				return nil, fmt.Errorf("%w: field translation identity is invalid", ErrRuleInvalid)
			}
			rule := Rule{ServiceCode: route.ServiceCode, HTTPMethod: route.HTTPMethod, RoutePattern: route.RoutePattern,
				FieldPath: field.FieldPath, ResourceCode: field.ResourceCode, FieldCode: field.FieldCode,
				SourceLangMode: "FIXED", SourceLang: field.SourceLang, Enabled: fieldChange.Enabled}
			key := location(rule)
			if seenLocations[key] {
				return nil, fmt.Errorf("%w: duplicate field location", ErrRuleInvalid)
			}
			seenLocations[key] = true
			rule.RuleKey = hash(key)
			result = append(result, publicationChange{rule: rule, allowNew: supported && field.Connected && validPath && validClassification})
		}
	}
	return result, nil
}

func mergePublishedRules(previous []Rule, changes []publicationChange, releaseID uint64) []Rule {
	merged := make(map[string]Rule, len(previous)+len(changes))
	for _, rule := range previous {
		merged[location(rule)] = rule
	}
	for _, change := range changes {
		rule := change.rule
		key := location(rule)
		if !rule.Enabled {
			if existing, found := merged[key]; found {
				// A forbidden/unknown-language field may be safely turned off, but
				// doing so must not rewrite its historical semantic identity.
				existing.Enabled = false
				merged[key] = existing
				continue
			}
			if !change.allowNew {
				continue
			}
		}
		merged[key] = rule
	}
	keys := make([]string, 0, len(merged))
	for key := range merged {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	rules := make([]Rule, 0, len(keys))
	for _, key := range keys {
		rule := merged[key]
		rule.ID, rule.ReleaseID, rule.RuleKey = 0, releaseID, hash(key)
		rules = append(rules, rule)
	}
	return rules
}

func rulePublicationBusy(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") || strings.Contains(message, "database table is locked") || strings.Contains(message, "sqlite_busy")
}
