package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Manual definitions are configuration metadata, never business columns or
// enablement rules. Automatic catalog replacement cannot delete these rows.
type ManualCatalogField struct {
	ID           string    `gorm:"primaryKey;size:32" json:"fieldId"`
	RouteID      string    `gorm:"size:32;index" json:"routeId"`
	ServiceCode  string    `gorm:"size:128;index" json:"serviceCode"`
	HTTPMethod   string    `gorm:"size:16" json:"httpMethod"`
	RoutePattern string    `gorm:"size:255" json:"routePattern"`
	FieldPath    string    `gorm:"size:255" json:"fieldPath"`
	Name         string    `gorm:"size:256" json:"name"`
	ValueType    string    `gorm:"size:16" json:"valueType"`
	ResourceCode string    `gorm:"size:128" json:"-"`
	FieldCode    string    `gorm:"size:128" json:"-"`
	SourceLang   string    `gorm:"size:16" json:"-"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

func (ManualCatalogField) TableName() string { return "sys_i18n_manual_field" }

type ManualFieldInput struct {
	RouteID      string `json:"routeId,omitempty"`
	ServiceCode  string `json:"serviceCode,omitempty"`
	HTTPMethod   string `json:"httpMethod,omitempty"`
	RoutePattern string `json:"routePattern,omitempty"`
	FieldPath    string `json:"fieldPath"`
	Name         string `json:"name"`
	ValueType    string `json:"valueType"`
}
type ManualFieldRef struct {
	RouteID   string `json:"routeId"`
	FieldPath string `json:"fieldPath"`
}
type ManualFieldPackage struct {
	SchemaVersion int                `json:"schemaVersion"`
	Fields        []ManualFieldInput `json:"fields"`
	Remove        []ManualFieldRef   `json:"remove,omitempty"`
}
type ManualFieldRequest struct {
	BaseVersion    string             `json:"baseVersion"`
	CatalogVersion string             `json:"catalogVersion"`
	Package        ManualFieldPackage `json:"package"`
	PackageHash    string             `json:"packageHash,omitempty"`
}
type ManualFieldChange struct {
	Action    string `json:"action"`
	RouteID   string `json:"routeId"`
	FieldPath string `json:"fieldPath"`
	Name      string `json:"name"`
}
type ManualFieldPreview struct {
	BaseVersion    string              `json:"baseVersion"`
	CatalogVersion string              `json:"catalogVersion"`
	PackageHash    string              `json:"packageHash"`
	Changed        bool                `json:"changed"`
	CanApply       bool                `json:"canApply"`
	Changes        []ManualFieldChange `json:"changes"`
	Warnings       []string            `json:"warnings"`
}
type ManualFieldView struct {
	ManualCatalogField
	Origin string `json:"origin"`
	Status string `json:"status"`
}
type ManualFieldList struct {
	BaseVersion    string            `json:"baseVersion"`
	CatalogVersion string            `json:"catalogVersion"`
	Fields         []ManualFieldView `json:"fields"`
}

func connectedJSONRoute(route CatalogRoute) bool {
	switch route.ResponseKind {
	case "JSON", "DAS", "YFK", "API_RESULT", "CORE":
	default:
		return false
	}
	for _, field := range route.Fields {
		if field.Connected {
			return true
		}
	}
	return false
}

func automaticCatalog(tx *gorm.DB, effective *Catalog) (*Catalog, error) {
	if effective.AutomaticVersion == "" {
		return effective, nil
	}
	auto, err := loadCatalogSnapshot(tx, effective.AutomaticVersion)
	if err != nil {
		return nil, err
	}
	if auto.AutomaticVersion != "" {
		return nil, fmt.Errorf("nested automatic catalog reference")
	}
	return auto, nil
}

func manualCatalogRows(tx *gorm.DB) ([]ManualCatalogField, error) {
	rows := []ManualCatalogField{}
	err := tx.Order("id").Limit(10001).Find(&rows).Error
	if len(rows) > 10000 {
		return nil, fmt.Errorf("manual field limit exceeded")
	}
	return rows, err
}

// The original automatic snapshot stays immutable. Manual fields may describe
// unknown JSON values, but never connect a new route or override a known number.
func mergeManualCatalog(auto *Catalog, rows []ManualCatalogField) (*Catalog, error) {
	if len(rows) == 0 {
		return CanonicalCatalog(auto)
	}
	result, err := CanonicalCatalog(auto)
	if err != nil {
		return nil, err
	}
	result.AutomaticVersion = auto.Version
	positions := map[string]int{}
	connections := map[string]bool{}
	for i, route := range result.Routes {
		positions[route.ID] = i
		connections[route.ID] = connectedJSONRoute(route)
	}
	for _, row := range rows {
		position, found := positions[row.RouteID]
		if !found {
			position = len(result.Routes)
			positions[row.RouteID] = position
			result.Routes = append(result.Routes, CatalogRoute{ID: row.RouteID, ServiceCode: row.ServiceCode, ServiceName: row.ServiceCode, HTTPMethod: row.HTTPMethod, RoutePattern: row.RoutePattern, Title: row.RoutePattern, ModuleCode: "manual", ModuleName: "人工字段", Behavior: "UNKNOWN", ResponseKind: "UNKNOWN", Reason: "人工定义保留；自动目录中已无此接口", Fields: []CatalogField{}})
		}
		route := &result.Routes[position]
		connected := connections[row.RouteID]
		field := CatalogField{ID: row.ID, Name: row.Name, FieldPath: row.FieldPath, ValueType: "string", ResourceCode: row.ResourceCode, FieldCode: row.FieldCode, SourceLang: row.SourceLang, CanTranslate: true, Connected: connected, Origin: "MANUAL", ReviewStatus: "NOT_REQUIRED", Reason: "人工声明的响应字符串；仅勾选并发布后翻译"}
		if !connected {
			field.CanTranslate = false
			field.Reason = "接口已删除或未接入公共JSON响应；保留人工定义和勾选"
		}
		replaced := false
		for i, original := range route.Fields {
			if original.FieldPath != row.FieldPath {
				continue
			}
			replaced = true
			field.Origin = "AUTO_AND_MANUAL"
			field.SourcePath, field.SourceLine = original.SourcePath, original.SourceLine
			if original.ValueType != "string" && original.ValueType != "UNKNOWN" && original.ValueType != "unknown" {
				field.CanTranslate = false
				field.Connected = false
				field.Reason = "自动目录类型与人工字符串声明冲突；保留勾选，暂停应用"
			}
			route.Fields[i] = field
			break
		}
		if !replaced {
			route.Fields = append(route.Fields, field)
		}
	}
	return CanonicalCatalog(result)
}

func manualPackageHash(request ManualFieldRequest) string {
	request.PackageHash = ""
	data, _ := json.Marshal(request)
	return hash(string(data))
}

func planManualFields(tx *gorm.DB, request ManualFieldRequest) (ManualFieldPreview, Release, *Catalog, *Catalog, []ManualCatalogField, []Rule, error) {
	view := ManualFieldPreview{BaseVersion: request.BaseVersion, CatalogVersion: request.CatalogVersion, PackageHash: manualPackageHash(request), Changes: []ManualFieldChange{}, Warnings: []string{}}
	invalid := func(err error) (ManualFieldPreview, Release, *Catalog, *Catalog, []ManualCatalogField, []Rule, error) {
		return view, Release{}, nil, nil, nil, nil, err
	}
	base, err := parseRuleVersion(request.BaseVersion)
	if err != nil {
		return invalid(err)
	}
	current, err := latest(tx)
	if err != nil {
		return invalid(err)
	}
	if current.ID != base {
		return invalid(ErrRuleVersionConflict)
	}
	if current.CatalogVersion == "" || current.CatalogVersion != request.CatalogVersion {
		return invalid(ErrRuleCatalogChanged)
	}
	old, err := loadCatalogSnapshot(tx, current.CatalogVersion)
	if err != nil {
		return invalid(err)
	}
	auto, err := automaticCatalog(tx, old)
	if err != nil {
		return invalid(err)
	}
	rows, err := manualCatalogRows(tx)
	if err != nil {
		return invalid(err)
	}
	var rules []Rule
	if err = tx.Where("release_id = ?", currentRuleSet).Find(&rules).Error; err != nil {
		return invalid(err)
	}
	pack := request.Package
	if pack.SchemaVersion != 1 || len(pack.Fields)+len(pack.Remove) == 0 || len(pack.Fields)+len(pack.Remove) > 1000 {
		return invalid(fmt.Errorf("%w: manual package needs 1 to 1000 changes", ErrRuleInvalid))
	}
	byID := map[string]ManualCatalogField{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	seen := map[string]bool{}
	now := time.Now().UTC()
	for _, input := range pack.Fields {
		id := input.RouteID
		if id == "" {
			id = hash(routeKey(input.ServiceCode, input.HTTPMethod, input.RoutePattern))[:32]
		}
		route, exists := auto.Route(id)
		if !exists || !connectedJSONRoute(route) {
			return invalid(fmt.Errorf("%w: route must have a registered common JSON response exit", ErrRuleInvalid))
		}
		if (input.ServiceCode != "" && input.ServiceCode != route.ServiceCode) || (input.HTTPMethod != "" && input.HTTPMethod != route.HTTPMethod) || (input.RoutePattern != "" && input.RoutePattern != route.RoutePattern) {
			return invalid(ErrRuleInvalid)
		}
		if input.ValueType != "string" || strings.TrimSpace(input.Name) == "" || len(input.Name) > 256 || !utf8.ValidString(input.Name) || strings.ContainsAny(input.Name, "\x00\r\n") || validatePath(input.FieldPath) != nil {
			return invalid(fmt.Errorf("%w: invalid string field declaration", ErrRuleInvalid))
		}
		fieldID := hash(route.ID + "\x00" + input.FieldPath)[:32]
		if seen[fieldID] {
			return invalid(fmt.Errorf("%w: duplicate manual field", ErrRuleInvalid))
		}
		seen[fieldID] = true
		row, existing := byID[fieldID]
		if !existing {
			row = ManualCatalogField{ID: fieldID, RouteID: route.ID, ServiceCode: route.ServiceCode, HTTPMethod: route.HTTPMethod, RoutePattern: route.RoutePattern, FieldPath: input.FieldPath, ValueType: "string", ResourceCode: "route." + route.ID, FieldCode: "field." + fieldID, SourceLang: "zh-CN", CreatedAt: now}
		}
		for _, known := range route.Fields {
			if known.FieldPath != input.FieldPath {
				continue
			}
			if known.ValueType != "string" && known.ValueType != "UNKNOWN" && known.ValueType != "unknown" {
				return invalid(fmt.Errorf("%w: known non-string field cannot be declared as string", ErrRuleInvalid))
			}
			if !existing && known.ResourceCode != "" && known.FieldCode != "" && (known.SourceLang == "" || supportedSourceLanguage(known.SourceLang)) {
				row.ResourceCode, row.FieldCode, row.SourceLang = known.ResourceCode, known.FieldCode, known.SourceLang
			}
		}
		if !existing || row.Name != input.Name {
			action := "UPDATE"
			if !existing {
				action = "ADD"
			}
			view.Changes = append(view.Changes, ManualFieldChange{action, route.ID, input.FieldPath, input.Name})
			row.Name = input.Name
			row.UpdatedAt = now
		}
		byID[fieldID] = row
	}
	for _, ref := range pack.Remove {
		fieldID := hash(ref.RouteID + "\x00" + ref.FieldPath)[:32]
		if seen[fieldID] {
			return invalid(fmt.Errorf("%w: duplicate manual field change", ErrRuleInvalid))
		}
		seen[fieldID] = true
		row, exists := byID[fieldID]
		if !exists {
			return invalid(ErrRuleNotFound)
		}
		automaticField, autoField := auto.Field(row.RouteID, row.ID)
		automaticRoute, _ := auto.Route(row.RouteID)
		preservesChoice := autoField && sharedFieldAllowed(automaticRoute, automaticField) && automaticField.ResourceCode == row.ResourceCode && automaticField.FieldCode == row.FieldCode && automaticField.SourceLang == row.SourceLang
		if !preservesChoice {
			for _, rule := range rules {
				if rule.ServiceCode == row.ServiceCode && rule.HTTPMethod == row.HTTPMethod && rule.RoutePattern == row.RoutePattern && rule.FieldPath == row.FieldPath && rule.Enabled {
					return invalid(fmt.Errorf("%w: disable the field before deleting its manual definition", ErrRuleInvalid))
				}
			}
		}
		delete(byID, fieldID)
		view.Changes = append(view.Changes, ManualFieldChange{"REMOVE", row.RouteID, row.FieldPath, row.Name})
	}
	if len(byID) > 10000 {
		return invalid(fmt.Errorf("%w: manual field limit exceeded", ErrRuleInvalid))
	}
	rows = make([]ManualCatalogField, 0, len(byID))
	for _, row := range byID {
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	next, err := mergeManualCatalog(auto, rows)
	if err != nil {
		return invalid(err)
	}
	view.Changed = len(view.Changes) > 0
	view.CanApply = view.Changed
	return view, current, old, next, rows, rules, nil
}

func (e *Engine) previewManualFields(ctx context.Context, request ManualFieldRequest) (ManualFieldPreview, error) {
	ctx, cancel := context.WithTimeout(ctx, managementWriteBudget)
	defer cancel()
	var view ManualFieldPreview
	err := e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var err error
			view, _, _, _, _, _, err = planManualFields(tx, request)
			return err
		})
	})
	return view, err
}

func (e *Engine) applyManualFields(ctx context.Context, request ManualFieldRequest) (gin.H, error) {
	ctx, cancel := context.WithTimeout(ctx, managementWriteBudget)
	defer cancel()
	if request.PackageHash == "" || request.PackageHash != manualPackageHash(request) {
		return nil, fmt.Errorf("%w: manual preview hash changed", ErrRuleInvalid)
	}
	e.catalogMu.Lock()
	defer e.catalogMu.Unlock()
	var saved Release
	err := e.catalogWriteConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			view, current, old, next, rows, previous, err := planManualFields(tx, request)
			if err != nil {
				return err
			}
			if !view.Changed {
				saved = current
				return nil
			}
			if err = saveCatalogSnapshot(tx, next); err != nil {
				return err
			}
			// Replace only the manual namespace, under the same versioned transaction.
			if err = tx.Where("1 = 1").Delete(&ManualCatalogField{}).Error; err != nil {
				return err
			}
			if len(rows) > 0 {
				if err = tx.CreateInBatches(rows, 100).Error; err != nil {
					return err
				}
			}
			saved = Release{ID: current.ID + 1, BaseVersion: current.ID, Status: "PUBLISHED", CatalogVersion: next.Version, DefaultSourceLang: e.defaultSourceLang, CreatedAt: time.Now().UTC()}
			rules := mergePublishedRules(retainCatalogRules(previous, old, next), nil, currentRuleSet)
			saved.ServiceVersions, err = nextServiceVersions(current, old, next, previous, rules, saved.ID)
			if err != nil {
				return err
			}
			if _, err = persistCurrentRules(tx, previous, rules); err != nil {
				return err
			}
			if err = saveCurrentHead(tx, current, saved); err != nil {
				return err
			}
			return cleanupCatalogCandidates(tx, time.Now().UTC())
		})
	})
	if err != nil {
		return nil, err
	}
	loadStatus := "LOADED"
	if err = e.reloadContext(ctx); err != nil {
		loadStatus = "FAILED"
	}
	return gin.H{"saved": true, "releaseId": catalogBaseVersion(saved.ID), "catalogVersion": saved.CatalogVersion, "loadStatus": loadStatus, "scope": "CURRENT_INSTANCE"}, nil
}

func (e *Engine) listManualFields(ctx context.Context, service, routeID string) (ManualFieldList, error) {
	ctx, cancel := context.WithTimeout(ctx, managementReadBudget)
	defer cancel()
	view := ManualFieldList{Fields: []ManualFieldView{}}
	err := e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			head, err := latest(tx)
			if err != nil {
				return err
			}
			view.BaseVersion, view.CatalogVersion = catalogBaseVersion(head.ID), head.CatalogVersion
			if head.CatalogVersion == "" {
				return ErrRuleCatalogChanged
			}
			rows, err := manualCatalogRows(tx)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return nil
			}
			// Reuse the immutable loaded catalog only when it matches this
			// transaction's head, avoiding a full catalog decode on every read.
			var catalog *Catalog
			if loaded := e.current.Load(); loaded != nil && loaded.Catalog != nil && loaded.Catalog.Version == head.CatalogVersion {
				catalog = loaded.Catalog
			} else {
				catalog, err = loadCatalogSnapshot(tx, head.CatalogVersion)
				if err != nil {
					return err
				}
			}
			for _, row := range rows {
				if (service != "" && row.ServiceCode != service) || (routeID != "" && row.RouteID != routeID) {
					continue
				}
				field, found := catalog.Field(row.RouteID, row.ID)
				status := "UNAVAILABLE"
				if found && field.CanTranslate && field.Connected {
					status = "AVAILABLE"
				}
				view.Fields = append(view.Fields, ManualFieldView{ManualCatalogField: row, Origin: field.Origin, Status: status})
			}
			return nil
		})
	})
	return view, err
}

func (f *Foundation) installManualCatalog(g *gin.RouterGroup) {
	g.GET("/catalog/manual-fields", func(c *gin.Context) {
		result, err := f.engine.listManualFields(c.Request.Context(), c.Query("serviceCode"), c.Query("routeId"))
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, result, nil)
	})
	g.POST("/catalog/manual-fields/preview", func(c *gin.Context) {
		var request ManualFieldRequest
		if err := strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		result, err := f.engine.previewManualFields(c.Request.Context(), request)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, result, nil)
	})
	g.POST("/catalog/manual-fields/apply", func(c *gin.Context) {
		var request ManualFieldRequest
		if err := strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		result, err := f.engine.applyManualFields(c.Request.Context(), request)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 202, 200, result, nil)
	})
	g.POST("/catalog/manual-fields/sample", func(c *gin.Context) {
		var request struct {
			RouteID   string          `json:"routeId"`
			FieldPath string          `json:"fieldPath"`
			Sample    json.RawMessage `json:"sample"`
		}
		if err := strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		route, found := f.engine.activeCatalog().Route(request.RouteID)
		if !found || !connectedJSONRoute(route) || validatePath(request.FieldPath) != nil || len(request.Sample) == 0 {
			managementFailure(c, errManagementInvalid)
			return
		}
		result, err := previewManualSample(c.Request.Context(), request.FieldPath, request.Sample)
		if err != nil {
			managementFailure(c, errManagementInvalid)
			return
		}
		managementResponse(c, 200, 200, result, nil)
	})
}
