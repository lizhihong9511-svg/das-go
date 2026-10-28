package i18n

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Candidate rows are not active. Only the current PUBLISHED release is the head.
type CatalogSnapshotRecord struct {
	Version   string `gorm:"primaryKey;size:64"`
	Content   []byte
	CreatedAt time.Time
}

func (CatalogSnapshotRecord) TableName() string { return "sys_i18n_catalog_snapshot" }

type CatalogSyncRecord struct {
	ID             string `gorm:"primaryKey;size:64"`
	TargetVersion  string `gorm:"size:64;index"`
	CatalogVersion string `gorm:"size:64"`
	BaseVersion    uint64
	Fingerprints   string    `gorm:"type:text"`
	Summary        string    `gorm:"type:text"`
	State          string    `gorm:"size:16;index"`
	ExpiresAt      time.Time `gorm:"index"`
	CreatedAt      time.Time
	ReleaseID      uint64
}

func (CatalogSyncRecord) TableName() string { return "sys_i18n_catalog_sync" }

const catalogTotalLimit = 64 << 20

func saveCatalogSnapshot(tx *gorm.DB, catalog *Catalog) error {
	data, err := json.Marshal(catalog)
	if err != nil {
		return err
	}
	if len(data) > catalogTotalLimit {
		return fmt.Errorf("invalid catalog snapshot size")
	}
	var content bytes.Buffer
	writer := gzip.NewWriter(&content)
	if _, err = writer.Write(data); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	record := CatalogSnapshotRecord{Version: catalog.Version, Content: content.Bytes(), CreatedAt: time.Now().UTC()}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record).Error
}

func readCatalogSnapshotRecord(tx *gorm.DB, version string) (CatalogSnapshotRecord, error) {
	var record CatalogSnapshotRecord
	if err := tx.Where("version = ?", version).Take(&record).Error; err != nil {
		return record, fmt.Errorf("load confirmed catalog %s: %w", version, err)
	}
	return record, nil
}

func loadCatalogSnapshot(tx *gorm.DB, version string) (*Catalog, error) {
	record, err := readCatalogSnapshotRecord(tx, version)
	if err != nil {
		return nil, err
	}
	return decodeCatalogSnapshot(record)
}

func decodeCatalogSnapshot(record CatalogSnapshotRecord) (*Catalog, error) {
	reader, err := gzip.NewReader(bytes.NewReader(record.Content))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, catalogTotalLimit+1))
	if err != nil || len(data) > catalogTotalLimit {
		return nil, fmt.Errorf("confirmed catalog exceeds limit or is unreadable")
	}
	var saved Catalog
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, err
	}
	canonical, err := CanonicalCatalog(&saved)
	if err != nil {
		return nil, err
	}
	if canonical.Version != record.Version || saved.Version != record.Version {
		return nil, fmt.Errorf("confirmed catalog hash mismatch")
	}
	return canonical, nil
}

// InitializeCatalog is called only after the dedicated store has been validated.
// Subsequent starts never inspect candidate files and never repair a broken head.
func (e *Engine) InitializeCatalog(ctx context.Context, compiled *Catalog, dir string, enabled bool) error {
	canonical, err := CanonicalCatalog(compiled)
	if err != nil {
		return err
	}
	e.compiledCatalog, e.catalogCandidateDir, e.catalogSyncEnabled = canonical, dir, enabled
	if enabled && dir == "" {
		return fmt.Errorf("i18n.catalog.candidate-dir is required when synchronization is enabled")
	}
	err = e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var marker CatalogSyncRecord
			probe := tx.Where("id = ?", "bootstrap").Take(&marker).Error
			current, err := latest(tx)
			if err != nil {
				return err
			}
			if probe == nil {
				if current.ID == 0 || current.CatalogVersion == "" {
					return fmt.Errorf("confirmed catalog head is missing")
				}
				_, err = loadCatalogSnapshot(tx, current.CatalogVersion)
				return err
			}
			if probe != gorm.ErrRecordNotFound {
				return probe
			}
			if current.CatalogVersion != "" {
				return fmt.Errorf("confirmed catalog bootstrap marker is missing")
			}
			if err = saveCatalogSnapshot(tx, canonical); err != nil {
				return err
			}
			if current.ID == 0 {
				current = Release{Status: "PUBLISHED", CreatedAt: time.Now().UTC()}
				if err = tx.Create(&current).Error; err != nil {
					return err
				}
			}
			versions := map[string]uint64{}
			for _, service := range CatalogServiceCodes() {
				versions[service] = current.ID
			}
			wire, _ := json.Marshal(versions)
			if err = tx.Model(&Release{}).Where("id = ?", current.ID).Updates(map[string]any{"catalog_version": canonical.Version, "service_versions": string(wire)}).Error; err != nil {
				return err
			}
			return tx.Create(&CatalogSyncRecord{ID: "bootstrap", State: "APPLIED", TargetVersion: canonical.Version, ReleaseID: current.ID, CreatedAt: time.Now().UTC()}).Error
		})
	})
	if err != nil {
		return err
	}
	return e.Reload()
}

func (e *Engine) activeCatalog() *Catalog {
	if s := e.current.Load(); s != nil && s.Catalog != nil {
		return s.Catalog
	}
	return DefaultCatalog()
}

func decodeServiceVersions(release Release) (map[string]uint64, error) {
	if release.CatalogVersion == "" {
		return nil, nil
	}
	var versions map[string]uint64
	if json.Unmarshal([]byte(release.ServiceVersions), &versions) != nil || len(versions) != len(CatalogServiceCodes()) {
		return nil, fmt.Errorf("invalid confirmed service rule versions")
	}
	for _, service := range CatalogServiceCodes() {
		value, ok := versions[service]
		if !ok || value > release.ID {
			return nil, fmt.Errorf("invalid confirmed service rule version for %s", service)
		}
	}
	return versions, nil
}

func usageSourceKey(rule Rule) string {
	return rule.ResourceCode + "\x00" + rule.FieldCode + "\x00" + rule.SourceLang
}

func loadHistoricalUsageSources(tx *gorm.DB) (map[string]map[string]bool, error) {
	var rules []Rule
	err := tx.Table("sys_i18n_rule AS r").Select("DISTINCT r.service_code,r.resource_code,r.field_code,r.source_lang").Joins("JOIN sys_i18n_rule_release AS p ON p.id = r.release_id").Where("p.status IN ? AND r.enabled = ? AND r.source_lang_mode = ? AND r.source_lang = ?", []string{"PUBLISHED", "ARCHIVED"}, true, "FIXED", "zh-CN").Scan(&rules).Error
	if err != nil {
		return nil, err
	}
	sources := map[string]map[string]bool{}
	for _, rule := range rules {
		if sources[rule.ServiceCode] == nil {
			sources[rule.ServiceCode] = map[string]bool{}
		}
		sources[rule.ServiceCode][usageSourceKey(rule)] = true
	}
	return sources, nil
}

// Contract comparison deliberately excludes descriptions, paths to Go files and line numbers.
func fieldContractKey(route CatalogRoute, field CatalogField) string {
	// Review labels and connection metadata do not change a saved text identity.
	// Runtime eligibility is checked separately, including after a rollback.
	data, _ := json.Marshal(struct {
		Service, ID, Method, Path, Behavior, Kind              string
		FieldID, FieldPath, ValueType, Resource, Field, Source string
	}{route.ServiceCode, route.ID, route.HTTPMethod, route.RoutePattern, route.Behavior, route.ResponseKind,
		field.ID, field.FieldPath, field.ValueType, field.ResourceCode, field.FieldCode, field.SourceLang})
	return hash(string(data))
}

func catalogFields(catalog *Catalog) map[string]struct {
	route CatalogRoute
	field CatalogField
} {
	out := map[string]struct {
		route CatalogRoute
		field CatalogField
	}{}
	for _, route := range catalog.Routes {
		for _, field := range route.Fields {
			out[routeKey(route.ServiceCode, route.HTTPMethod, route.RoutePattern)+"\x00"+field.FieldPath] = struct {
				route CatalogRoute
				field CatalogField
			}{route, field}
		}
	}
	return out
}

func retainCatalogRules(previous []Rule, old, next *Catalog) []Rule {
	before, after := catalogFields(old), catalogFields(next)
	kept := []Rule{}
	for _, rule := range previous {
		key := routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern) + "\x00" + rule.FieldPath
		a, existed := before[key]
		b, exists := after[key]
		if !existed || !exists || fieldContractKey(a.route, a.field) != fieldContractKey(b.route, b.field) {
			continue
		}
		if technicalCatalogField(b.field, b.route.RoutePattern) {
			// Keep the original release for audit, but do not carry a machine
			// identity into a newly confirmed display-rule snapshot.
			continue
		}
		if rule.SourceLangMode != "FIXED" || rule.SourceLang != b.field.SourceLang || rule.ResourceCode != b.field.ResourceCode || rule.FieldCode != b.field.FieldCode {
			continue
		}
		kept = append(kept, rule)
	}
	return kept
}

func effectiveRulesFingerprint(catalog *Catalog, rules []Rule, service string) string {
	// Only published, enabled rules can affect this service's runtime version.
	// Avoid indexing every field in the six-service catalog for each service.
	wanted := map[string]map[string]bool{}
	for _, rule := range rules {
		if rule.ServiceCode != service || !rule.Enabled {
			continue
		}
		key := routeKey(service, rule.HTTPMethod, rule.RoutePattern)
		if wanted[key] == nil {
			wanted[key] = map[string]bool{}
		}
		wanted[key][rule.FieldPath] = true
	}
	if len(wanted) == 0 {
		return hash("[]")
	}
	fields := map[string]struct {
		route CatalogRoute
		field CatalogField
	}{}
	for _, route := range catalog.Routes {
		if route.ServiceCode != service {
			continue
		}
		key := routeKey(service, route.HTTPMethod, route.RoutePattern)
		paths := wanted[key]
		if len(paths) == 0 {
			continue
		}
		for _, field := range route.Fields {
			if paths[field.FieldPath] {
				fields[key+"\x00"+field.FieldPath] = struct {
					route CatalogRoute
					field CatalogField
				}{route, field}
			}
		}
	}
	rows := []string{}
	for _, rule := range rules {
		if rule.ServiceCode != service || !rule.Enabled {
			continue
		}
		item, ok := fields[routeKey(service, rule.HTTPMethod, rule.RoutePattern)+"\x00"+rule.FieldPath]
		if !ok || !sharedFieldAllowed(item.route, item.field) || rule.SourceLangMode != "FIXED" || rule.SourceLang != item.field.SourceLang || rule.ResourceCode != item.field.ResourceCode || rule.FieldCode != item.field.FieldCode {
			continue
		}
		rows = append(rows, location(rule)+"\x00"+usageSourceKey(rule))
	}
	sort.Strings(rows)
	data, _ := json.Marshal(rows)
	return hash(string(data))
}

func nextServiceVersions(current Release, old, next *Catalog, previous, rules []Rule, nextID uint64) (string, error) {
	versions, err := decodeServiceVersions(current)
	if err != nil {
		return "", err
	}
	if versions == nil {
		versions = map[string]uint64{}
	}
	for _, service := range CatalogServiceCodes() {
		if _, ok := versions[service]; !ok {
			versions[service] = current.ID
		}
		if (old != next && ServiceCatalogVersion(old, service) != ServiceCatalogVersion(next, service)) || effectiveRulesFingerprint(old, previous, service) != effectiveRulesFingerprint(next, rules, service) {
			versions[service] = nextID
		}
	}
	data, _ := json.Marshal(versions)
	return string(data), nil
}

func (e *Engine) catalogForRelease(ctx context.Context, release Release, fallback *Catalog) (*Catalog, error) {
	if release.CatalogVersion == "" {
		return fallback, nil
	}
	if loaded := e.current.Load(); loaded != nil && loaded.Catalog != nil && loaded.Catalog.Version == release.CatalogVersion {
		return loaded.Catalog, nil
	}
	var catalog *Catalog
	err := e.translationConnection(ctx, func(tx *gorm.DB) error {
		var err error
		catalog, err = loadCatalogSnapshot(tx, release.CatalogVersion)
		return err
	})
	return catalog, err
}

func catalogBaseVersion(id uint64) string { return strconv.FormatUint(id, 10) }
