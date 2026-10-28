package i18n

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type managementLoadState struct {
	Target    uint64
	CheckedAt time.Time
	LoadedAt  *time.Time
	Failed    bool
}

func (e *Engine) recordManagementLoad(target uint64, err error) {
	state := managementLoadState{Target: target, CheckedAt: time.Now().UTC(), Failed: err != nil}
	if prior := e.managementLoad.Load(); prior != nil {
		state.LoadedAt = prior.LoadedAt
	}
	prior := e.managementLoad.Load()
	if err == nil && e.current.Load().Version == target && (prior == nil || prior.LoadedAt == nil || prior.Target != target) {
		now := state.CheckedAt
		state.LoadedAt = &now
	}
	e.managementLoad.Store(&state)
}

func (e *Engine) managementRules(ctx context.Context, id *uint64) (Release, []Rule, error) {
	ctx, cancel := context.WithTimeout(ctx, managementReadBudget)
	defer cancel()
	var release Release
	rules := []Rule{}
	err := e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var err error
			if id == nil {
				release, err = latest(tx)
			} else {
				err = tx.Where("id = ? AND status IN ?", *id, []string{"PUBLISHED", "ARCHIVED"}).First(&release).Error
			}
			if err == gorm.ErrRecordNotFound {
				return errManagementNotFound
			}
			if err != nil {
				return err
			}
			if release.ID == 0 {
				return nil
			}
			if err = tx.Where("release_id = ?", release.ID).Order("id").Limit(10001).Find(&rules).Error; err != nil {
				return err
			}
			if len(rules) > 10000 {
				return fmt.Errorf("internationalization snapshot exceeds management limit")
			}
			return nil
		})
	})
	return release, rules, err
}

type ReleaseView struct {
	CatalogVersion       string    `json:"catalogVersion"`
	CatalogCompatibility string    `json:"catalogCompatibility"`
	ReleaseID            string    `json:"releaseId"`
	BaseVersion          string    `json:"baseVersion"`
	Status               string    `json:"status"`
	PublishedAt          time.Time `json:"publishedAt"`
}

func releaseView(release Release) ReleaseView {
	compatibility := "SNAPSHOT"
	if release.CatalogVersion == "" {
		compatibility = "LEGACY_UNAVAILABLE"
	}
	return ReleaseView{CatalogVersion: release.CatalogVersion, CatalogCompatibility: compatibility, ReleaseID: strconv.FormatUint(release.ID, 10), BaseVersion: strconv.FormatUint(release.BaseVersion, 10), Status: release.Status, PublishedAt: release.CreatedAt}
}

type FieldIntegration struct {
	RouteID   string `json:"routeId"`
	FieldID   string `json:"fieldId"`
	FieldPath string `json:"fieldPath"`
	Enabled   bool   `json:"enabled"`
	Connected bool   `json:"connected"`
	Active    bool   `json:"active"`
	Reason    string `json:"reason"`
}

type ServiceLoadView struct {
	ServiceCode   string             `json:"serviceCode"`
	Status        string             `json:"status"`
	LoadedVersion *string            `json:"loadedVersion"`
	Fields        []FieldIntegration `json:"fields"`
}

type ReleaseStatusView struct {
	ReleaseID        string            `json:"releaseId"`
	PublishedVersion string            `json:"publishedVersion"`
	Saved            bool              `json:"saved"`
	Status           string            `json:"status"`
	Scope            string            `json:"scope"`
	LoadedVersion    string            `json:"loadedVersion"`
	DisplayEnabled   bool              `json:"displayEnabled"`
	CheckedAt        *time.Time        `json:"checkedAt"`
	LoadedAt         *time.Time        `json:"loadedAt"`
	Reason           *string           `json:"reason"`
	Services         []ServiceLoadView `json:"services"`
}

func (f *Foundation) releaseStatus(ctx context.Context, id uint64, catalog *Catalog) (ReleaseStatusView, error) {
	selected, rules, err := f.engine.managementRules(ctx, &id)
	if err != nil {
		return ReleaseStatusView{}, err
	}
	catalog, err = f.engine.catalogForRelease(ctx, selected, catalog)
	if err != nil {
		return ReleaseStatusView{}, err
	}
	current, _, err := f.engine.managementRules(ctx, nil)
	if err != nil {
		return ReleaseStatusView{}, err
	}
	loadedSnapshot := f.engine.current.Load()
	loaded := loadedSnapshot.Version
	compiledCompatible := true
	var localBindings map[string]map[string]CatalogField
	if f.engine.compiledCatalog != nil {
		localBindings = localDisplayBindings(f.engine.compiledCatalog, f.engine.service)
		if loadedSnapshot.ServiceCatalogVersions != nil {
			compiledCompatible = loadedSnapshot.ServiceCatalogVersions[f.engine.service] == ServiceCatalogVersion(f.engine.compiledCatalog, f.engine.service)
		}
	}
	view := ReleaseStatusView{ReleaseID: strconv.FormatUint(selected.ID, 10), PublishedVersion: strconv.FormatUint(current.ID, 10), Saved: true, Status: "LOADING", Scope: "CURRENT_INSTANCE", LoadedVersion: strconv.FormatUint(loaded, 10), DisplayEnabled: f.display, Services: []ServiceLoadView{}}
	if loaded >= id {
		view.Status = "LOADED"
	}
	if diag := f.engine.managementLoad.Load(); diag != nil {
		view.CheckedAt = &diag.CheckedAt
		view.LoadedAt = diag.LoadedAt
		if diag.Failed && (diag.Target == id || (diag.Target == 0 && loaded < id)) {
			view.Status = "FAILED"
			reason := "RULE_LOAD_FAILED"
			view.Reason = &reason
		}
	}
	if selected.ID < current.ID {
		view.Status = "SUPERSEDED"
	}
	routeByKey := make(map[string]CatalogRoute, len(catalog.Routes))
	for _, route := range catalog.Routes {
		routeByKey[routeKey(route.ServiceCode, route.HTTPMethod, route.RoutePattern)] = route
	}
	for _, service := range managementServices(catalog) {
		state := ServiceLoadView{ServiceCode: service.Code, Status: "NOT_CONNECTED", Fields: []FieldIntegration{}}
		if service.Code == f.engine.service {
			version := view.LoadedVersion
			state.LoadedVersion = &version
			state.Status = view.Status
		} else if service.IntegrationStatus != "NOT_CONNECTED" {
			// The catalog proves a response binding, not a remote instance's
			// loaded version or display configuration.
			state.Status = "UNKNOWN"
		}
		for _, rule := range rules {
			if rule.ServiceCode != service.Code {
				continue
			}
			route, exists := routeByKey[routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern)]
			item := FieldIntegration{FieldPath: rule.FieldPath, Enabled: rule.Enabled, Reason: "NOT_CONNECTED"}
			if exists {
				item.RouteID = route.ID
				for _, field := range route.Fields {
					if field.FieldPath == rule.FieldPath {
						item.FieldID = field.ID
						item.Connected = sharedFieldAllowed(route, field) && rule.SourceLangMode == "FIXED" && rule.SourceLang == field.SourceLang && rule.ResourceCode == field.ResourceCode && rule.FieldCode == field.FieldCode
						if technicalCatalogField(field, route.RoutePattern) {
							item.Reason = "TECHNICAL_FIELD_PROTECTED"
						}
						break
					}
				}
			}
			locallyBound := true
			if localBindings != nil {
				fields := localBindings[routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern)]
				locallyBound = len(localDisplayRules([]Rule{rule}, fields)) > 0
			}
			item.Active = item.Connected && service.Code == f.engine.service && compiledCompatible && locallyBound && f.display && rule.Enabled && loaded == id && view.Status == "LOADED"
			if item.Connected {
				item.Reason = "CONNECTED"
				if service.Code != f.engine.service {
					item.Reason = "STATUS_UNAVAILABLE"
				} else if !f.display {
					item.Reason = "DISPLAY_DISABLED"
				} else if !rule.Enabled {
					item.Reason = "RULE_DISABLED"
				} else if !compiledCompatible || !locallyBound {
					item.Reason = "CATALOG_VERSION_CHANGED"
				} else if loaded != id || view.Status != "LOADED" {
					item.Reason = "VERSION_NOT_ACTIVE"
				}
			}
			state.Fields = append(state.Fields, item)
		}
		view.Services = append(view.Services, state)
	}
	return view, nil
}
