package i18n

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	errCatalogSyncDisabled   = errors.New("catalog synchronization disabled")
	errCatalogPreviewChanged = errors.New("catalog preview changed or expired")
)

type CatalogFileError struct {
	ServiceCode string `json:"serviceCode"`
	Reason      string `json:"reason"`
}
type CatalogServiceDiff struct {
	ServiceCode      string                    `json:"serviceCode"`
	AddedRoutes      int                       `json:"addedRoutes"`
	RemovedRoutes    int                       `json:"removedRoutes"`
	AddedFields      int                       `json:"addedFields"`
	RemovedFields    int                       `json:"removedFields"`
	ChangedFields    int                       `json:"changedFields"`
	AffectedRules    int                       `json:"affectedRules"`
	InvalidatedRules []CatalogRuleInvalidation `json:"invalidatedRules,omitempty"`
}

type CatalogRuleInvalidation struct {
	RouteID   string `json:"routeId"`
	FieldID   string `json:"fieldId"`
	FieldPath string `json:"fieldPath"`
	Reason    string `json:"reason"`
}
type CatalogPreview struct {
	Changed              bool                 `json:"changed"`
	CanApply             bool                 `json:"canApply"`
	PreviewID            string               `json:"previewId"`
	CatalogVersion       string               `json:"catalogVersion"`
	BaseVersion          string               `json:"baseVersion"`
	TargetCatalogVersion string               `json:"targetCatalogVersion"`
	ExpiresAt            *time.Time           `json:"expiresAt"`
	Services             []CatalogServiceDiff `json:"services"`
	Errors               []CatalogFileError   `json:"errors"`
}
type CatalogApplyRequest struct {
	PreviewID      string `json:"previewId"`
	CatalogVersion string `json:"catalogVersion"`
	BaseVersion    string `json:"baseVersion"`
}
type CatalogSyncStatus struct {
	PreviewID      string `json:"previewId"`
	State          string `json:"state"`
	Saved          bool   `json:"saved"`
	SavedVersion   string `json:"savedVersion"`
	ReleaseID      string `json:"releaseId"`
	CatalogVersion string `json:"catalogVersion"`
	LoadStatus     string `json:"loadStatus"`
	Scope          string `json:"scope"`
}

// Fixed filenames only: the browser cannot select an arbitrary server file.
func (e *Engine) readCatalogCandidates() (*Catalog, map[string]string, []CatalogFileError) {
	combined := &Catalog{Routes: []CatalogRoute{}}
	fingerprints := map[string]string{}
	failures := []CatalogFileError{}
	total := 0
	for _, service := range CatalogServiceCodes() {
		name := filepath.Join(e.catalogCandidateDir, service+".json")
		info, err := os.Lstat(name)
		if err != nil || !info.Mode().IsRegular() {
			failures = append(failures, CatalogFileError{service, "FILE_UNAVAILABLE"})
			continue
		}
		if info.Size() > serviceManifestMaxBytes {
			failures = append(failures, CatalogFileError{service, "FILE_TOO_LARGE"})
			continue
		}
		file, err := os.Open(name)
		if err != nil {
			failures = append(failures, CatalogFileError{service, "FILE_UNAVAILABLE"})
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(file, serviceManifestMaxBytes+1))
		closeErr := file.Close()
		total += len(data)
		if readErr != nil || closeErr != nil {
			failures = append(failures, CatalogFileError{service, "FILE_UNREADABLE"})
			continue
		}
		if len(data) > serviceManifestMaxBytes || total > catalogTotalLimit {
			failures = append(failures, CatalogFileError{service, "SIZE_LIMIT"})
			continue
		}
		catalog, err := ParseServiceManifest(data, service)
		if err != nil {
			failures = append(failures, CatalogFileError{service, "INVALID_MANIFEST"})
			continue
		}
		if service == e.service && ServiceCatalogVersion(catalog, service) != ServiceCatalogVersion(e.compiledCatalog, service) {
			failures = append(failures, CatalogFileError{service, "RUNNING_CONTRACT_MISMATCH"})
			continue
		}
		fingerprints[service] = hash(string(data))
		combined.Routes = append(combined.Routes, catalog.Routes...)
	}
	if len(failures) > 0 {
		return nil, fingerprints, failures
	}
	canonical, err := CanonicalCatalog(combined)
	if err != nil {
		return nil, fingerprints, []CatalogFileError{{"", "DUPLICATE_IDENTITY"}}
	}
	return canonical, fingerprints, failures
}

func catalogDiff(old, next *Catalog, rules []Rule) []CatalogServiceDiff {
	result := []CatalogServiceDiff{}
	before, after := catalogFields(old), catalogFields(next)
	kept := map[string]bool{}
	for _, rule := range retainCatalogRules(rules, old, next) {
		kept[location(rule)] = rule.Enabled
	}
	for _, service := range CatalogServiceCodes() {
		diff := CatalogServiceDiff{ServiceCode: service}
		oldRoutes, newRoutes := map[string]bool{}, map[string]bool{}
		for _, route := range old.Routes {
			if route.ServiceCode == service {
				oldRoutes[route.ID] = true
			}
		}
		for _, route := range next.Routes {
			if route.ServiceCode == service {
				newRoutes[route.ID] = true
			}
		}
		for id := range oldRoutes {
			if !newRoutes[id] {
				diff.RemovedRoutes++
			}
		}
		for id := range newRoutes {
			if !oldRoutes[id] {
				diff.AddedRoutes++
			}
		}
		for key, item := range before {
			if item.route.ServiceCode == service {
				if _, ok := after[key]; !ok {
					diff.RemovedFields++
				}
			}
		}
		for key, item := range after {
			if item.route.ServiceCode != service {
				continue
			}
			prior, ok := before[key]
			if !ok {
				diff.AddedFields++
			} else if !reflect.DeepEqual(prior.field, item.field) || fieldContractKey(prior.route, prior.field) != fieldContractKey(item.route, item.field) {
				diff.ChangedFields++
			}
		}
		for _, rule := range rules {
			if rule.ServiceCode == service && rule.Enabled && !kept[location(rule)] {
				diff.AffectedRules++
				key := routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern) + "\x00" + rule.FieldPath
				prior := before[key]
				reason := "FIELD_CONTRACT_CHANGED"
				if _, exists := after[key]; !exists {
					reason = "FIELD_REMOVED"
				}
				diff.InvalidatedRules = append(diff.InvalidatedRules, CatalogRuleInvalidation{prior.route.ID, prior.field.ID, rule.FieldPath, reason})
			}
		}
		result = append(result, diff)
	}
	return result
}

func (e *Engine) previewCatalog(ctx context.Context) (CatalogPreview, error) {
	view := CatalogPreview{Services: []CatalogServiceDiff{}, Errors: []CatalogFileError{}}
	if !e.catalogSyncEnabled {
		return view, errCatalogSyncDisabled
	}
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	candidate, fingerprints, failures := e.readCatalogCandidates()
	release, rules, err := e.managementRules(ctx, nil)
	if err != nil {
		return view, err
	}
	old, err := e.catalogForRelease(ctx, release, e.activeCatalog())
	if err != nil {
		return view, err
	}
	view.CatalogVersion, view.BaseVersion = old.Version, catalogBaseVersion(release.ID)
	view.Errors = failures
	if len(failures) > 0 {
		return view, nil
	}
	// Manual definitions and the publication head are read together. A concurrent
	// edit advances the head and invalidates this preview before it can commit.
	automatic := candidate
	err = e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			head, err := latest(tx)
			if err != nil {
				return err
			}
			if head.ID != release.ID || head.CatalogVersion != release.CatalogVersion {
				return ErrRuleVersionConflict
			}
			rows, err := manualCatalogRows(tx)
			if err != nil {
				return err
			}
			candidate, err = mergeManualCatalog(automatic, rows)
			return err
		})
	})
	if err != nil {
		return view, err
	}
	view.TargetCatalogVersion = candidate.Version
	view.Changed = candidate.Version != old.Version
	view.Services = catalogDiff(old, candidate, rules)
	if !view.Changed {
		return view, nil
	}
	view.CanApply = true
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return view, err
	}
	view.PreviewID = hex.EncodeToString(nonce[:])
	now := time.Now().UTC()
	expires := now.Add(30 * time.Minute)
	view.ExpiresAt = &expires
	fingerprintJSON, _ := json.Marshal(fingerprints)
	summary, _ := json.Marshal(view)
	err = e.catalogWriteConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			current, err := latest(tx)
			if err != nil {
				return err
			}
			if current.ID != release.ID || current.CatalogVersion != release.CatalogVersion {
				return ErrRuleVersionConflict
			}
			if err = cleanupCatalogCandidates(tx, now); err != nil {
				return err
			}
			if err = saveCatalogSnapshot(tx, automatic); err != nil {
				return err
			}
			if err = saveCatalogSnapshot(tx, candidate); err != nil {
				return err
			}
			return tx.Create(&CatalogSyncRecord{ID: view.PreviewID, TargetVersion: candidate.Version, CatalogVersion: old.Version, BaseVersion: release.ID, Fingerprints: string(fingerprintJSON), Summary: string(summary), State: "PREVIEWED", ExpiresAt: expires, CreatedAt: now}).Error
		})
	})
	return view, err
}

func cleanupCatalogCandidates(tx *gorm.DB, now time.Time) error {
	head, err := latest(tx)
	if err != nil {
		return err
	}
	if err := tx.Where("state = ? AND (expires_at < ? OR base_version <> ? OR catalog_version <> ?)", "PREVIEWED", now, head.ID, head.CatalogVersion).Delete(&CatalogSyncRecord{}).Error; err != nil {
		return err
	}
	if err := tx.Where("state = ? AND id <> ? AND id NOT IN (SELECT id FROM sys_i18n_catalog_sync WHERE state = 'APPLIED' AND id <> 'bootstrap' ORDER BY release_id DESC, created_at DESC LIMIT 1)", "APPLIED", "bootstrap").Delete(&CatalogSyncRecord{}).Error; err != nil {
		return err
	}
	return tx.Exec("DELETE FROM sys_i18n_catalog_snapshot WHERE version NOT IN (SELECT catalog_version FROM sys_i18n_rule_release WHERE catalog_version IS NOT NULL) AND version NOT IN (SELECT target_version FROM sys_i18n_catalog_sync WHERE state = 'PREVIEWED') AND version NOT IN (SELECT automatic_version FROM sys_i18n_catalog_snapshot WHERE automatic_version <> '')").Error
}

func validPreviewID(id string) bool {
	_, err := hex.DecodeString(id)
	return len(id) == 32 && err == nil
}

func (e *Engine) catalogSyncStatus(ctx context.Context, id string) (CatalogSyncStatus, error) {
	result := CatalogSyncStatus{PreviewID: id, Scope: "CURRENT_INSTANCE", SavedVersion: "0", ReleaseID: "0", LoadStatus: "NOT_APPLIED"}
	if !validPreviewID(id) {
		return result, errManagementInvalid
	}
	var row CatalogSyncRecord
	err := e.translationConnection(ctx, func(db *gorm.DB) error { return db.Where("id = ?", id).Take(&row).Error })
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return result, errManagementNotFound
	}
	if err != nil {
		return result, err
	}
	result.State, result.CatalogVersion = row.State, row.TargetVersion
	if row.State != "APPLIED" {
		if time.Now().After(row.ExpiresAt) {
			result.State = "EXPIRED"
		}
		return result, nil
	}
	result.Saved = true
	result.ReleaseID = catalogBaseVersion(row.ReleaseID)
	result.SavedVersion = result.ReleaseID
	result.LoadStatus = "LOADING"
	loaded := e.current.Load()
	if loaded.Version == row.ReleaseID {
		result.LoadStatus = "LOADED"
	} else if loaded.Version > row.ReleaseID {
		result.LoadStatus = "SUPERSEDED"
	}
	if diag := e.managementLoad.Load(); diag != nil && diag.Failed && loaded.Version < row.ReleaseID {
		result.LoadStatus = "FAILED"
	}
	return result, nil
}

func (e *Engine) applyCatalog(ctx context.Context, request CatalogApplyRequest) (CatalogSyncStatus, error) {
	if !validPreviewID(request.PreviewID) {
		return CatalogSyncStatus{}, errManagementInvalid
	}
	base, err := parseRuleVersion(request.BaseVersion)
	if err != nil {
		return CatalogSyncStatus{}, err
	}
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	// An already committed operation remains discoverable even after expiry or disabling sync.
	var preview CatalogSyncRecord
	err = e.translationConnection(ctx, func(db *gorm.DB) error { return db.Where("id = ?", request.PreviewID).Take(&preview).Error })
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Current-state cleanup removes stale previews after another edit.
		// Preserve the optimistic-concurrency response for their old base.
		err = e.translationConnection(ctx, func(db *gorm.DB) error {
			head, err := latest(db)
			if err != nil {
				return err
			}
			if head.ID != base {
				return ErrRuleVersionConflict
			}
			return nil
		})
		if err != nil {
			return CatalogSyncStatus{}, err
		}
		return CatalogSyncStatus{}, errManagementNotFound
	}
	if err != nil {
		return CatalogSyncStatus{}, err
	}
	if preview.State == "APPLIED" {
		return e.committedCatalogStatus(ctx, preview), nil
	}
	if !e.catalogSyncEnabled {
		return CatalogSyncStatus{}, errCatalogSyncDisabled
	}
	if preview.State != "PREVIEWED" || time.Now().After(preview.ExpiresAt) || preview.BaseVersion != base || preview.CatalogVersion != request.CatalogVersion {
		return CatalogSyncStatus{}, errCatalogPreviewChanged
	}
	_, fingerprints, failures := e.readCatalogCandidates()
	fingerprintJSON, _ := json.Marshal(fingerprints)
	if len(failures) > 0 || string(fingerprintJSON) != preview.Fingerprints {
		return CatalogSyncStatus{}, errCatalogPreviewChanged
	}
	err = e.catalogWriteConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var latestPreview CatalogSyncRecord
			if err := tx.Where("id = ?", preview.ID).Take(&latestPreview).Error; err != nil {
				return err
			}
			if latestPreview.State == "APPLIED" {
				preview = latestPreview
				return nil
			}
			if time.Now().After(latestPreview.ExpiresAt) {
				return errCatalogPreviewChanged
			}
			current, err := latest(tx)
			if err != nil {
				return err
			}
			if current.ID != base {
				return ErrRuleVersionConflict
			}
			if current.CatalogVersion != request.CatalogVersion {
				return ErrRuleCatalogChanged
			}
			old, err := loadCatalogSnapshot(tx, current.CatalogVersion)
			if err != nil {
				return err
			}
			next, err := loadCatalogSnapshot(tx, preview.TargetVersion)
			if err != nil {
				return err
			}
			var previous []Rule
			if err = tx.Where("release_id = ?", currentRuleSet).Find(&previous).Error; err != nil {
				return err
			}
			release := Release{ID: current.ID + 1, BaseVersion: current.ID, Status: "PUBLISHED", CatalogVersion: next.Version, DefaultSourceLang: e.defaultSourceLang, CreatedAt: time.Now().UTC()}
			rules := mergePublishedRules(retainCatalogRules(previous, old, next), nil, currentRuleSet)
			release.ServiceVersions, err = nextServiceVersions(current, old, next, previous, rules, release.ID)
			if err != nil {
				return err
			}
			if _, err = persistCurrentRules(tx, previous, rules); err != nil {
				return err
			}
			if err = saveCurrentHead(tx, current, release); err != nil {
				return err
			}
			changed := tx.Model(&CatalogSyncRecord{}).Where("id = ? AND state = ?", preview.ID, "PREVIEWED").Updates(map[string]any{"state": "APPLIED", "release_id": release.ID})
			if changed.Error != nil {
				return changed.Error
			}
			if changed.RowsAffected != 1 {
				return fmt.Errorf("catalog preview was concurrently changed")
			}
			preview.State, preview.ReleaseID = "APPLIED", release.ID
			return cleanupCatalogCandidates(tx, time.Now().UTC())
		})
	})
	if err != nil {
		return CatalogSyncStatus{}, err
	}
	// Persistence already succeeded. Failure to load must never be reported as a failed commit.
	_ = e.reloadContext(ctx)
	return e.committedCatalogStatus(ctx, preview), nil
}

func (e *Engine) committedCatalogStatus(ctx context.Context, row CatalogSyncRecord) CatalogSyncStatus {
	status, err := e.catalogSyncStatus(ctx, row.ID)
	if err == nil {
		return status
	}
	return CatalogSyncStatus{PreviewID: row.ID, State: "APPLIED", Saved: true, SavedVersion: catalogBaseVersion(row.ReleaseID), ReleaseID: catalogBaseVersion(row.ReleaseID), CatalogVersion: row.TargetVersion, LoadStatus: "UNKNOWN", Scope: "CURRENT_INSTANCE"}
}

// A busy read-to-write upgrade must reread the base in a fresh transaction.
func (e *Engine) catalogWriteConnection(ctx context.Context, fn func(*gorm.DB) error) error {
	for attempt := 0; ; attempt++ {
		err := e.translationConnection(ctx, fn)
		if err == nil || attempt >= 7 || !rulePublicationBusy(err) {
			return err
		}
		timer := time.NewTimer(time.Duration(attempt+1) * 5 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (f *Foundation) installCatalogSync(g *gin.RouterGroup) {
	g.POST("/catalog/sync/preview", func(c *gin.Context) {
		var request struct{}
		if err := strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		result, err := f.engine.previewCatalog(c.Request.Context())
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, result, nil)
	})
	g.POST("/catalog/sync/apply", func(c *gin.Context) {
		var request CatalogApplyRequest
		if err := strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		result, err := f.engine.applyCatalog(c.Request.Context(), request)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 202, 200, result, nil)
	})
	g.GET("/catalog/sync/:previewId", func(c *gin.Context) {
		result, err := f.engine.catalogSyncStatus(c.Request.Context(), c.Param("previewId"))
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, result, nil)
	})
}
