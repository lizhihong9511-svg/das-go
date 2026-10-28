package i18n

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const ManagementPrefix = "/config/i18n/v2"

type ManagementModule struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type ManagementService struct {
	Code              string             `json:"code"`
	Name              string             `json:"name"`
	IntegrationStatus string             `json:"integrationStatus"`
	Modules           []ManagementModule `json:"modules"`
}

func managementServices(catalog *Catalog) []ManagementService {
	services := []ManagementService{}
	for _, entry := range []struct{ code, name string }{{"das-config-server", "配置服务"}, {"das-basic-server", "基础服务"}, {"das-dispatch-server", "调度服务"}, {"das-graph-server", "图形服务"}, {"das-fault-server", "故障服务"}, {"das-forecast-server", "预测服务"}} {
		service := ManagementService{Code: entry.code, Name: entry.name, IntegrationStatus: "NOT_CONNECTED", Modules: []ManagementModule{}}
		modules := map[string]string{}
		for _, route := range catalog.Routes {
			if route.ServiceCode == entry.code {
				modules[route.ModuleCode] = route.ModuleName
				for _, field := range route.Fields {
					if field.Connected {
						service.IntegrationStatus = "AVAILABLE"
						break
					}
				}
			}
		}
		for code, name := range modules {
			service.Modules = append(service.Modules, ManagementModule{Code: code, Name: name})
		}
		sort.Slice(service.Modules, func(i, j int) bool { return service.Modules[i].Code < service.Modules[j].Code })
		services = append(services, service)
	}
	return services
}

func (f *Foundation) installManagement(router *gin.Engine) {
	g := router.Group(ManagementPrefix)
	g.Use(dasmiddleware.RequestIDMiddleware())
	f.installCatalogSync(g)
	g.GET("/metadata", func(c *gin.Context) {
		catalog := f.engine.activeCatalog()
		release, _, err := f.engine.managementRules(c.Request.Context(), nil)
		if err != nil {
			managementFailure(c, err)
			return
		}
		catalog, err = f.engine.catalogForRelease(c.Request.Context(), release, catalog)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, gin.H{"catalogVersion": catalog.Version, "catalogSync": gin.H{"enabled": f.engine.catalogSyncEnabled, "candidateConfigured": f.engine.catalogCandidateDir != ""}, "services": managementServices(catalog), "languages": []gin.H{{"code": "zh-CN", "name": "中文"}, {"code": "en", "name": "English"}}, "defaultTargetLang": "en", "permissions": []string{"rules.read", "rules.publish", "translations.read", "translations.edit"}, "displayEnabled": f.display, "redisEnabled": f.engine.CacheEnabled(), "runtime": f.engine.Status(), "scope": "CURRENT_INSTANCE", "limits": gin.H{"routePageSize": 20, "routePageSizeMax": 100, "translationPageSize": 20, "translationPageSizeMax": 100, "keywordMaxLength": 128, "exactSourceMaxBytes": sharedMaxText, "manualTargetTextMaxBytes": 16384, "displayMaxResponseBytes": f.engine.displayResponseLimit(), "sharedResolveMaxBodyBytes": sharedMaxBody}}, nil)
	})
	g.GET("/routes", func(c *gin.Context) { f.managementRoutes(c, f.engine.activeCatalog()) })
	g.GET("/routes/:routeId/fields", func(c *gin.Context) { f.managementFields(c, f.engine.activeCatalog()) })
	g.POST("/rules/publish", func(c *gin.Context) { f.managementPublish(c, f.engine.activeCatalog()) })
	g.POST("/rules/import/preview", f.managementRuleImportPreview)
	g.POST("/rules/import/apply", f.managementRuleImportApply)
	g.GET("/rules/releases", func(c *gin.Context) { f.managementReleases(c) })
	g.GET("/rules/releases/:releaseId/status", func(c *gin.Context) {
		id, err := positiveID(c.Param("releaseId"), false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		status, err := f.releaseStatus(c.Request.Context(), id, f.engine.activeCatalog())
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, status, nil)
	})
	g.GET("/translations", func(c *gin.Context) {
		size, err := queryInteger(c, "pageSize", 20, 1, 100)
		if err != nil {
			managementFailure(c, err)
			return
		}
		search := translationSearch{TargetLang: c.Query("targetLang"), SearchMode: c.Query("searchMode"), Keyword: c.Query("keyword"), ResourceCode: c.Query("resourceCode"), FieldCode: c.Query("fieldCode"), Source: c.Query("source"), Status: c.Query("status"), TimeType: c.Query("timeType"), From: c.Query("from"), To: c.Query("to"), PageSize: size}
		page, err := f.engine.listTranslations(c.Request.Context(), search, c.Query("cursor"))
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, page, nil)
	})
	g.GET("/translations/:id", func(c *gin.Context) {
		id, err := positiveID(c.Param("id"), false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		row, err := f.engine.translationDetail(c.Request.Context(), id)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, row, nil)
	})
	g.PATCH("/translations/:id/state", func(c *gin.Context) {
		id, err := positiveID(c.Param("id"), false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		var request struct {
			Version string `json:"version"`
			Enabled *bool  `json:"enabled"`
		}
		if err = strictManagementBody(c, &request); err != nil || request.Enabled == nil {
			managementFailure(c, errManagementInvalid)
			return
		}
		version, err := positiveID(request.Version, false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		row, err := f.engine.setTranslationEnabled(c.Request.Context(), id, version, *request.Enabled)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, row, nil)
	})
	g.PATCH("/translations/:id", func(c *gin.Context) {
		id, err := positiveID(c.Param("id"), false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		var request struct {
			Version    string `json:"version"`
			TargetText string `json:"targetText"`
		}
		if err = strictManagementBody(c, &request); err != nil {
			managementFailure(c, err)
			return
		}
		version, err := positiveID(request.Version, false)
		if err != nil {
			managementFailure(c, err)
			return
		}
		row, err := f.engine.modifyTranslation(c.Request.Context(), id, version, request.TargetText)
		if err != nil {
			managementFailure(c, err)
			return
		}
		managementResponse(c, 200, 200, row, nil)
	})
}

func strictManagementBody(c *gin.Context, request any) error {
	reader := http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(request); err != nil {
		return errManagementInvalid
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return errManagementInvalid
	}
	return nil
}

func queryInteger(c *gin.Context, key string, def, min, max int) (int, error) {
	value, exists := c.GetQuery(key)
	if !exists {
		return def, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < min || n > max || strconv.Itoa(n) != value {
		return 0, errManagementInvalid
	}
	return n, nil
}

func requestedRelease(c *gin.Context) (*uint64, error) {
	value, exists := c.GetQuery("releaseId")
	if !exists {
		return nil, nil
	}
	id, err := positiveID(value, false)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

type ManagedRoute struct {
	RouteID                string `json:"routeId"`
	ServiceCode            string `json:"serviceCode"`
	ServiceName            string `json:"serviceName"`
	ModuleCode             string `json:"moduleCode"`
	ModuleName             string `json:"moduleName"`
	HTTPMethod             string `json:"httpMethod"`
	RoutePattern           string `json:"routePattern"`
	Title                  string `json:"title"`
	Behavior               string `json:"behavior"`
	ResponseKind           string `json:"responseKind"`
	ReviewStatus           string `json:"reviewStatus"`
	Reason                 string `json:"reason"`
	SourcePath             string `json:"sourcePath"`
	SourceLine             int    `json:"sourceLine"`
	FieldCount             int    `json:"fieldCount"`
	TranslatableFieldCount int    `json:"translatableFieldCount"`
	ConnectedFieldCount    int    `json:"connectedFieldCount"`
	EnabledFieldCount      int    `json:"enabledFieldCount"`
	RuleStatus             string `json:"ruleStatus"`
}

func (f *Foundation) managementRoutes(c *gin.Context, catalog *Catalog) {
	page, err := queryInteger(c, "page", 1, 1, 1000000)
	if err != nil {
		managementFailure(c, err)
		return
	}
	size, err := queryInteger(c, "pageSize", 20, 1, 100)
	if err != nil {
		managementFailure(c, err)
		return
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	if utf8.RuneCountInString(keyword) > 128 || !utf8.ValidString(keyword) {
		managementFailure(c, errManagementInvalid)
		return
	}
	keyword = strings.ToLower(keyword)
	filter := c.Query("ruleStatus")
	if filter != "" && filter != "configured" && filter != "unconfigured" {
		managementFailure(c, errManagementInvalid)
		return
	}
	id, err := requestedRelease(c)
	if err != nil {
		managementFailure(c, err)
		return
	}
	release, rules, err := f.engine.managementRules(c.Request.Context(), id)
	if err != nil {
		managementFailure(c, err)
		return
	}
	catalog, err = f.engine.catalogForRelease(c.Request.Context(), release, catalog)
	if err != nil {
		managementFailure(c, err)
		return
	}
	configured, enabled := map[string]bool{}, map[string]int{}
	for _, rule := range rules {
		key := routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern)
		configured[key] = true
		if rule.Enabled {
			enabled[key]++
		}
	}
	rows := []ManagedRoute{}
	routes := catalog.Routes
	if id != nil && release.CatalogVersion == "" {
		routes = historicalRoutes(catalog, rules)
	}
	for _, route := range routes {
		if value := c.Query("serviceCode"); value != "" && value != route.ServiceCode {
			continue
		}
		if value := c.Query("moduleCode"); value != "" && value != route.ModuleCode {
			continue
		}
		if value := c.Query("httpMethod"); value != "" && value != route.HTTPMethod {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(route.Title+" "+route.RoutePattern+" "+route.ModuleName), keyword) {
			continue
		}
		key := routeKey(route.ServiceCode, route.HTTPMethod, route.RoutePattern)
		status := "unconfigured"
		if configured[key] {
			status = "configured"
		}
		if filter != "" && filter != status {
			continue
		}
		translatable, connected := 0, 0
		for _, field := range route.Fields {
			if field.CanTranslate && !technicalCatalogField(field, route.RoutePattern) {
				translatable++
			}
			if field.Connected {
				connected++
			}
		}
		rows = append(rows, ManagedRoute{RouteID: route.ID, ServiceCode: route.ServiceCode, ServiceName: route.ServiceName, ModuleCode: route.ModuleCode, ModuleName: route.ModuleName, HTTPMethod: route.HTTPMethod, RoutePattern: route.RoutePattern, Title: route.Title, Behavior: route.Behavior, ResponseKind: route.ResponseKind, ReviewStatus: route.ReviewStatus, Reason: route.Reason, SourcePath: route.SourcePath, SourceLine: route.SourceLine, FieldCount: len(route.Fields), TranslatableFieldCount: translatable, ConnectedFieldCount: connected, EnabledFieldCount: enabled[key], RuleStatus: status})
	}
	total := len(rows)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	managementResponse(c, 200, 200, gin.H{"catalogVersion": catalog.Version, "baseVersion": strconv.FormatUint(release.ID, 10), "releaseId": strconv.FormatUint(release.ID, 10), "rows": rows[start:end], "page": page, "pageSize": size, "total": total}, nil)
}

type ManagedField struct {
	CatalogField
	Enabled    bool `json:"enabled"`
	Configured bool `json:"configured"`
}

func (f *Foundation) managementFields(c *gin.Context, catalog *Catalog) {
	id, err := requestedRelease(c)
	if err != nil {
		managementFailure(c, err)
		return
	}
	release, rules, err := f.engine.managementRules(c.Request.Context(), id)
	if err != nil {
		managementFailure(c, err)
		return
	}
	catalog, err = f.engine.catalogForRelease(c.Request.Context(), release, catalog)
	if err != nil {
		managementFailure(c, err)
		return
	}
	route, exists := catalog.Route(c.Param("routeId"))
	if !exists && id != nil && release.CatalogVersion == "" {
		for _, candidate := range historicalRoutes(catalog, rules) {
			if candidate.ID == c.Param("routeId") {
				route, exists = candidate, true
				break
			}
		}
	}
	if !exists {
		managementFailure(c, errManagementNotFound)
		return
	}
	byPath := map[string]Rule{}
	for _, rule := range rules {
		if rule.ServiceCode == route.ServiceCode && rule.HTTPMethod == route.HTTPMethod && rule.RoutePattern == route.RoutePattern {
			byPath[rule.FieldPath] = rule
		}
	}
	fields := []ManagedField{}
	known := map[string]bool{}
	for _, field := range route.Fields {
		known[field.FieldPath] = true
		if saved, ok := byPath[field.FieldPath]; id != nil && ok {
			if field.ResourceCode != saved.ResourceCode || field.FieldCode != saved.FieldCode || field.SourceLang != saved.SourceLang || saved.SourceLangMode != "FIXED" {
				field.CanTranslate = false
				field.Connected = false
				field.ReviewStatus = "UNKNOWN"
				field.Reason = "HISTORICAL_RULE_METADATA"
			}
			field.ResourceCode, field.FieldCode, field.SourceLang = saved.ResourceCode, saved.FieldCode, saved.SourceLang
		}
		// An older confirmed snapshot can still carry permissive metadata.
		// Show the same technical boundary enforced by publication and loading.
		if technicalCatalogField(field, route.RoutePattern) {
			field.CanTranslate = false
			field.Reason = "TECHNICAL_FIELD_PROTECTED"
		}
		saved, configured := byPath[field.FieldPath]
		fields = append(fields, ManagedField{CatalogField: field, Enabled: saved.Enabled, Configured: configured})
	}
	for path, rule := range byPath {
		if known[path] || release.CatalogVersion != "" {
			continue
		}
		fields = append(fields, ManagedField{CatalogField: CatalogField{ID: hash(route.ID + "\x00" + path), Name: path, FieldPath: path, ValueType: "unknown", ResourceCode: rule.ResourceCode, FieldCode: rule.FieldCode, SourceLang: rule.SourceLang, ReviewStatus: "UNKNOWN", Reason: "NOT_IN_CURRENT_CATALOG"}, Enabled: rule.Enabled, Configured: true})
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].FieldPath < fields[j].FieldPath })
	managementResponse(c, 200, 200, gin.H{"routeId": route.ID, "catalogVersion": catalog.Version, "baseVersion": strconv.FormatUint(release.ID, 10), "releaseId": strconv.FormatUint(release.ID, 10), "readOnly": id != nil, "displayEnabled": f.display, "fields": fields}, nil)
}

// History owns its saved rule values, even after an endpoint leaves the current
// directory. The current directory is only supplementary review information.
func historicalRoutes(catalog *Catalog, rules []Rule) []CatalogRoute {
	routes := append([]CatalogRoute(nil), catalog.Routes...)
	known := map[string]bool{}
	for _, route := range routes {
		known[route.ID] = true
	}
	for _, rule := range rules {
		id := hash(routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern))
		if known[id] {
			continue
		}
		known[id] = true
		routes = append(routes, CatalogRoute{ID: id, ServiceCode: rule.ServiceCode, ServiceName: rule.ServiceCode, ModuleCode: "historical", ModuleName: "历史配置", HTTPMethod: rule.HTTPMethod, RoutePattern: rule.RoutePattern, Title: rule.RoutePattern, Behavior: "UNKNOWN", ResponseKind: "UNKNOWN", ReviewStatus: "UNKNOWN", Reason: "NOT_IN_CURRENT_CATALOG", Fields: []CatalogField{}})
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].ID < routes[j].ID })
	return routes
}

func (f *Foundation) managementPublish(c *gin.Context, catalog *Catalog) {
	var wire struct {
		BaseVersion    string `json:"baseVersion"`
		CatalogVersion string `json:"catalogVersion"`
		Changes        []struct {
			RouteID string `json:"routeId"`
			Fields  []struct {
				FieldID string `json:"fieldId"`
				Enabled *bool  `json:"enabled"`
			} `json:"fields"`
		} `json:"changes"`
	}
	if err := strictManagementBody(c, &wire); err != nil {
		managementFailure(c, err)
		return
	}
	request := PublishRequest{BaseVersion: wire.BaseVersion, CatalogVersion: wire.CatalogVersion}
	for _, change := range wire.Changes {
		item := RouteChange{RouteID: change.RouteID}
		for _, field := range change.Fields {
			if field.Enabled == nil {
				managementFailure(c, errManagementInvalid)
				return
			}
			item.Fields = append(item.Fields, FieldChange{FieldID: field.FieldID, Enabled: *field.Enabled})
		}
		request.Changes = append(request.Changes, item)
	}
	release, err := f.engine.PublishRules(c.Request.Context(), request, catalog)
	if err != nil {
		managementFailure(c, err)
		return
	}
	// Once committed, a reload failure must never look like a failed publication.
	_ = f.engine.reloadContext(c.Request.Context()) // The load diagnostic is reported separately from persistence.
	status, err := f.releaseStatus(c.Request.Context(), release.ID, catalog)
	if err != nil {
		managementResponse(c, 202, 200, gin.H{"releaseId": strconv.FormatUint(release.ID, 10), "publishedVersion": strconv.FormatUint(release.ID, 10), "saved": true, "status": "UNKNOWN", "scope": "CURRENT_INSTANCE", "reason": "STATUS_UNAVAILABLE"}, nil)
		return
	}
	managementResponse(c, 202, 200, status, nil)
}

func (f *Foundation) managementReleases(c *gin.Context) {
	page, err := queryInteger(c, "page", 1, 1, 1000000)
	if err != nil {
		managementFailure(c, err)
		return
	}
	size, err := queryInteger(c, "pageSize", 20, 1, 100)
	if err != nil {
		managementFailure(c, err)
		return
	}
	ctx, cancel := contextWithManagementRead(c)
	defer cancel()
	rows := []Release{}
	var total int64
	err = f.engine.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			q := tx.Model(&Release{}).Where("status IN ?", []string{"PUBLISHED", "ARCHIVED"})
			if err := q.Count(&total).Error; err != nil {
				return err
			}
			return q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
		})
	})
	if err != nil {
		managementFailure(c, err)
		return
	}
	views := []ReleaseView{}
	for _, row := range rows {
		views = append(views, releaseView(row))
	}
	managementResponse(c, 200, 200, gin.H{"rows": views, "page": page, "pageSize": size, "total": total}, nil)
}

// A separate helper keeps every management query bound to the incoming request.
func contextWithManagementRead(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), managementReadBudget)
}
