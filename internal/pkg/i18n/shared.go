package i18n

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpolicy"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	SharedPrefix        = "/internal/i18n/v1"
	SharedV2Prefix      = "/internal/i18n/v2"
	SharedTokenHeader   = "X-DAS-I18n-Token"
	UsageAcceptedHeader = "X-I18n-Usage-Accepted"
	UsageStateHeader    = "X-I18n-Usage-State"
	sharedMaxBody       = 2 << 20
	sharedMaxText       = 16384
	sharedMaxItems      = 4096
)

// Resolver is shared by in-process users and HTTP consumers. Resolution never
// records use: the caller must report only translations actually written in a
// successful business response.
type Resolver interface {
	Rules(context.Context, string) (SharedRules, error)
	Resolve(context.Context, ResolveRequest) (ResolveResponse, error)
	ReportUsage(context.Context, UsageRequest) error
}

// ConditionalRulesResolver is optional so existing in-process resolvers remain
// compatible with unconditional rule retrieval.
type ConditionalRulesResolver interface {
	RulesConditional(context.Context, string, string) (RulesFetchResult, error)
}

// ServiceCatalogResolver selects one service contract explicitly. The existing
// Resolver interface keeps its v1 meaning for in-process callers and fixtures.
type ServiceCatalogResolver interface {
	RulesForCatalog(context.Context, string, string, string) (RulesFetchResult, error)
	ResolveForCatalog(context.Context, ResolveRequest) (ResolveResponse, error)
}

type RulesFetchResult struct {
	Rules       SharedRules
	ETag        string
	NotModified bool
	// Nonempty only for v2. Rules.CatalogVersion is normalized to this value
	// internally; SharedRules is never serialized as the v2 wire format.
	ServiceCatalogVersion string
}

type SharedRulesV2 struct {
	ServiceCode           string       `json:"serviceCode"`
	ServiceCatalogVersion string       `json:"serviceCatalogVersion"`
	ServiceRuleVersion    string       `json:"serviceRuleVersion"`
	Rules                 []SharedRule `json:"rules"`
}

type ResolveRequestV2 struct {
	ServiceCode           string        `json:"serviceCode"`
	ServiceCatalogVersion string        `json:"serviceCatalogVersion"`
	ServiceRuleVersion    string        `json:"serviceRuleVersion"`
	TargetLang            string        `json:"targetLang"`
	Items                 []ResolveItem `json:"items"`
}

type ResolveResponseV2 struct {
	ServiceCatalogVersion string          `json:"serviceCatalogVersion"`
	ServiceRuleVersion    string          `json:"serviceRuleVersion"`
	Items                 []ResolveResult `json:"items"`
}

func (v ResolveRequestV2) normalized() ResolveRequest {
	return ResolveRequest{ServiceCode: v.ServiceCode, CatalogVersion: v.ServiceCatalogVersion, RuleVersion: v.ServiceRuleVersion, TargetLang: v.TargetLang, Items: v.Items}
}

type SharedRule struct {
	RouteID      string `json:"routeId"`
	FieldID      string `json:"fieldId"`
	HTTPMethod   string `json:"httpMethod"`
	RoutePattern string `json:"routePattern"`
	FieldPath    string `json:"fieldPath"`
	ResourceCode string `json:"resourceCode"`
	FieldCode    string `json:"fieldCode"`
	SourceLang   string `json:"sourceLang"`
}

type SharedRules struct {
	ServiceCode    string       `json:"serviceCode"`
	CatalogVersion string       `json:"catalogVersion"`
	RuleVersion    string       `json:"ruleVersion"`
	Rules          []SharedRule `json:"rules"`
}

type ResolveItem struct {
	ItemID     string `json:"itemId"`
	RouteID    string `json:"routeId"`
	FieldID    string `json:"fieldId"`
	SourceText string `json:"sourceText"`
}

type ResolveRequest struct {
	ServiceCode    string        `json:"serviceCode"`
	CatalogVersion string        `json:"catalogVersion"`
	RuleVersion    string        `json:"ruleVersion"`
	TargetLang     string        `json:"targetLang"`
	Items          []ResolveItem `json:"items"`
}

type ResolveResult struct {
	ItemID             string `json:"itemId"`
	Text               string `json:"text"`
	State              string `json:"state"`
	Reason             string `json:"reason,omitempty"`
	TranslationID      string `json:"translationId,omitempty"`
	TranslationVersion string `json:"translationVersion,omitempty"`
}

type ResolveResponse struct {
	RuleVersion string          `json:"ruleVersion"`
	Items       []ResolveResult `json:"items"`
}

type UsageItem struct {
	TranslationID string    `json:"translationId"`
	UsedAt        time.Time `json:"usedAt"`
}

type UsageRequest struct {
	ServiceCode string      `json:"serviceCode"`
	Items       []UsageItem `json:"items"`
}

// SharedError contains a stable protocol reason, never a database/model error.
type SharedError struct {
	Status int    `json:"-"`
	Code   string `json:"code"`
}

func (e *SharedError) Error() string            { return "i18n shared protocol: " + e.Code }
func sharedError(status int, code string) error { return &SharedError{Status: status, Code: code} }

type LocalResolver struct {
	engine     *Engine
	catalog    *Catalog
	rulesMu    sync.Mutex
	rulesCache atomic.Pointer[sharedRulesGeneration]
}

func cloneSharedCatalog(catalog *Catalog) *Catalog {
	if catalog == nil {
		return DefaultCatalog()
	}
	copy := &Catalog{Version: catalog.Version, Routes: make([]CatalogRoute, len(catalog.Routes))}
	for i, route := range catalog.Routes {
		copy.Routes[i] = cloneCatalogRoute(route)
	}
	return copy
}

func NewLocalResolver(engine *Engine, catalog *Catalog) (*LocalResolver, error) {
	if engine == nil || engine.db == nil {
		return nil, fmt.Errorf("i18n local resolver requires an engine")
	}
	return &LocalResolver{engine: engine, catalog: cloneSharedCatalog(catalog)}, nil
}

func (r *LocalResolver) serviceExists(service string) bool {
	source := r.engine.current.Load()
	return snapshotServiceExists(source, r.catalogForSnapshot(source), service)
}

func snapshotServiceExists(source *snapshot, catalog *Catalog, service string) bool {
	// A confirmed manifest may deliberately contain no routes. Its persisted
	// service head still represents a known service and an empty rule snapshot.
	if _, exists := source.ServiceVersions[service]; exists && catalogServiceKnown(service) {
		return true
	}
	return catalogServiceExists(catalog, service)
}

func catalogServiceExists(catalog *Catalog, service string) bool {
	for _, route := range catalog.Routes {
		if route.ServiceCode == service {
			return true
		}
	}
	return false
}

// ReviewStatus is legacy metadata, not permission. Connected describes the
// common JSON response exit; CanTranslate describes the field's technical shape.
func displayFieldSupported(route CatalogRoute, field CatalogField) bool {
	return (route.Behavior == "QUERY" || route.Behavior == "EDIT_QUERY") &&
		(route.ResponseKind == "JSON" || route.ResponseKind == "YFK" || route.ResponseKind == "DAS" || route.ResponseKind == "API_RESULT" || route.ResponseKind == "CORE") &&
		field.CanTranslate && field.ValueType == "string" && field.SourceLang == "zh-CN" &&
		!technicalCatalogField(field, route.RoutePattern) &&
		categoryCode.MatchString(field.ResourceCode) && categoryCode.MatchString(field.FieldCode) &&
		validatePath(field.FieldPath) == nil
}

func technicalCatalogField(field CatalogField, routePattern ...string) bool {
	return fieldpolicy.ModelAttributeName(field.FieldPath) ||
		fieldpolicy.Technical(fieldpolicy.LeafName(field.FieldPath), field.SourcePath, routePattern...)
}

func sharedFieldAllowed(route CatalogRoute, field CatalogField) bool {
	return field.Connected && displayFieldSupported(route, field)
}

func (r *LocalResolver) Rules(ctx context.Context, service string) (SharedRules, error) {
	entry, err := r.ruleSnapshot(ctx, service)
	if err != nil {
		return SharedRules{}, err
	}
	return entry.copyRules(), nil
}

func validateResolveRequest(request ResolveRequest) error {
	if request.ServiceCode == "" || request.TargetLang != "en" || len(request.Items) == 0 || len(request.Items) > sharedMaxItems {
		return sharedError(400, "INVALID_REQUEST")
	}
	if _, err := parseRuleVersion(request.RuleVersion); err != nil {
		return sharedError(400, "INVALID_REQUEST")
	}
	seen := make(map[string]bool, len(request.Items))
	for _, item := range request.Items {
		if item.ItemID == "" || len(item.ItemID) > 128 || !utf8.ValidString(item.ItemID) || seen[item.ItemID] || item.RouteID == "" || item.FieldID == "" || !utf8.ValidString(item.SourceText) || len(item.SourceText) > sharedMaxText {
			return sharedError(400, "INVALID_REQUEST")
		}
		seen[item.ItemID] = true
	}
	body, err := json.Marshal(request)
	if err != nil || len(body) > sharedMaxBody {
		return sharedError(413, "REQUEST_TOO_LARGE")
	}
	return nil
}

func (r *LocalResolver) Resolve(parent context.Context, request ResolveRequest) (ResolveResponse, error) {
	return r.resolve(parent, request, false)
}

func (r *LocalResolver) ResolveForCatalog(parent context.Context, request ResolveRequest) (ResolveResponse, error) {
	return r.resolve(parent, request, true)
}

func (r *LocalResolver) resolve(parent context.Context, request ResolveRequest, versioned bool) (ResolveResponse, error) {
	if err := validateResolveRequest(request); err != nil {
		return ResolveResponse{}, err
	}
	ctx, cancel := context.WithTimeout(parent, TranslationBudget)
	defer cancel()
	entry, err := r.ruleSnapshot(ctx, request.ServiceCode)
	if err != nil {
		return ResolveResponse{}, err
	}
	catalogVersion, ruleVersion := entry.rules.CatalogVersion, entry.rules.RuleVersion
	if versioned {
		catalogVersion, ruleVersion = entry.v2.ServiceCatalogVersion, entry.v2.ServiceRuleVersion
	}
	if request.CatalogVersion != catalogVersion {
		return ResolveResponse{}, sharedError(409, "CATALOG_CHANGED")
	}
	if request.RuleVersion != ruleVersion {
		return ResolveResponse{}, sharedError(409, "RULE_VERSION_CHANGED")
	}
	want := make(map[string]Translation)
	identities := make([]string, len(request.Items))
	out := ResolveResponse{RuleVersion: ruleVersion, Items: make([]ResolveResult, len(request.Items))}
	for i, item := range request.Items {
		rule, ok := entry.allowed[item.RouteID+"\x00"+item.FieldID]
		if !ok {
			return ResolveResponse{}, sharedError(403, "FIELD_NOT_ALLOWED")
		}
		out.Items[i] = ResolveResult{ItemID: item.ItemID, Text: item.SourceText, State: "FALLBACK", Reason: "NOT_READY"}
		text := strings.TrimSpace(item.SourceText)
		if text == "" {
			out.Items[i].Reason = "EMPTY_SOURCE"
			continue
		}
		translation := Translation{ResourceCode: rule.ResourceCode, FieldCode: rule.FieldCode, SourceLang: rule.SourceLang, SourceText: text, SourceHash: hash(text), TargetLang: request.TargetLang, TranslateSource: "AUTO", Status: "PENDING", Version: 1}
		key := identity(translation)
		identities[i], want[key] = key, translation
	}
	if len(want) == 0 {
		return out, nil
	}
	found, err := r.engine.resolveTranslations(ctx, want)
	if err != nil {
		for i := range out.Items {
			if identities[i] != "" {
				out.Items[i].Reason = "STORE_UNAVAILABLE"
			}
		}
		return out, nil
	}
	for i, key := range identities {
		if key == "" {
			continue
		}
		row, ok := found[key]
		if ok && usable(row) && row.ID != 0 && utf8.ValidString(row.TargetText) && len(row.TargetText) <= sharedMaxText {
			out.Items[i] = ResolveResult{ItemID: request.Items[i].ItemID, Text: row.TargetText, State: "READY", TranslationID: strconv.FormatUint(row.ID, 10), TranslationVersion: strconv.FormatUint(row.Version, 10)}
		} else if ok && row.Status == "DISABLED" {
			out.Items[i].Reason = "DISABLED"
		}
	}
	// Bound the response as well as input. Keep partial successes when expansion
	// would otherwise exceed the wire budget, preserving original per-item text.
	if encoded, _ := json.Marshal(out); len(encoded) > sharedMaxBody {
		size := len(encoded)
		for i := len(out.Items) - 1; i >= 0; i-- {
			if out.Items[i].State == "READY" {
				before, _ := json.Marshal(out.Items[i])
				out.Items[i] = ResolveResult{ItemID: request.Items[i].ItemID, Text: request.Items[i].SourceText, State: "FALLBACK", Reason: "RESPONSE_TOO_LARGE"}
				after, _ := json.Marshal(out.Items[i])
				size += len(after) - len(before)
			}
			if size <= sharedMaxBody {
				break
			}
		}
		if size > sharedMaxBody {
			return ResolveResponse{}, sharedError(413, "RESPONSE_TOO_LARGE")
		}
	}
	return out, nil
}

// resolveTranslations is the one resolution path used both by the local
// business writer and the shared protocol. Neither path counts lookups as use.
func (e *Engine) resolveTranslations(parent context.Context, want map[string]Translation) (map[string]Translation, error) {
	ctx, cancel := context.WithTimeout(parent, TranslationBudget)
	defer cancel()
	if len(want) == 0 {
		return map[string]Translation{}, nil
	}
	readCtx, stopRead := context.WithTimeout(ctx, translationReadBudget)
	found, err := e.lookup(readCtx, want)
	stopRead()
	if err != nil {
		e.recordReadFailure(parent, err)
		return nil, err
	}
	e.resolveMissing(ctx, want, found)
	return found, nil
}

func (r *LocalResolver) ReportUsage(ctx context.Context, request UsageRequest) error {
	// Capture once: a directory publication cannot mix service membership with
	// permissions from a different generation. Historical identities authorize
	// delayed usage accounting only, never rule retrieval or resolution.
	source := r.engine.current.Load()
	catalog := r.catalogForSnapshot(source)
	if !snapshotServiceExists(source, catalog, request.ServiceCode) {
		return sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	if len(request.Items) == 0 || len(request.Items) > sharedMaxItems {
		return sharedError(400, "INVALID_REQUEST")
	}
	allowed := source.UsageSources[request.ServiceCode]
	if source.UsageSources == nil {
		// Compatibility for engines created without the publication registry.
		allowed = make(map[string]bool)
		for _, route := range catalog.Routes {
			if route.ServiceCode != request.ServiceCode {
				continue
			}
			for _, field := range route.Fields {
				if sharedFieldAllowed(route, field) {
					allowed[field.ResourceCode+"\x00"+field.FieldCode+"\x00"+field.SourceLang] = true
				}
			}
		}
	}
	used := make(map[uint64]time.Time)
	now := time.Now().UTC()
	for _, item := range request.Items {
		id, err := strconv.ParseUint(item.TranslationID, 10, 64)
		if err != nil || id == 0 || strconv.FormatUint(id, 10) != item.TranslationID || item.UsedAt.IsZero() || item.UsedAt.After(now.Add(time.Minute)) {
			return sharedError(400, "INVALID_REQUEST")
		}
		if item.UsedAt.After(used[id]) {
			used[id] = item.UsedAt.UTC()
		}
	}
	ids := make([]uint64, 0, len(used))
	for id := range used {
		ids = append(ids, id)
	}
	ctx, cancel := context.WithTimeout(ctx, translationReadBudget)
	defer cancel()
	var valid []uint64
	err := r.engine.translationConnection(ctx, func(db *gorm.DB) error {
		for start := 0; start < len(ids); start += 200 {
			end := start + 200
			if end > len(ids) {
				end = len(ids)
			}
			var rows []Translation
			if err := db.Session(&gorm.Session{NewDB: true}).Select("id", "resource_code", "field_code", "source_lang", "target_lang").Where("id IN ?", ids[start:end]).Find(&rows).Error; err != nil {
				return err
			}
			for _, row := range rows {
				if row.TargetLang == "en" && allowed[row.ResourceCode+"\x00"+row.FieldCode+"\x00"+row.SourceLang] {
					valid = append(valid, row.ID)
				}
			}
		}
		return nil
	})
	if err != nil {
		return sharedError(503, "USAGE_UNAVAILABLE")
	}
	if len(valid) != len(used) {
		return sharedError(403, "USAGE_NOT_ALLOWED")
	}
	return r.engine.acceptUsage(used)
}

func distinctUsageIDs(items []UsageItem) int {
	ids := make(map[string]struct{}, len(items))
	for _, item := range items {
		ids[item.TranslationID] = struct{}{}
	}
	return len(ids)
}

type SharedCredential struct {
	Token    string   `json:"-" mapstructure:"token"`
	Services []string `json:"services" mapstructure:"services"`
}

type SharedServerOptions struct {
	Catalog     *Catalog
	Credentials []SharedCredential
	// Nil keeps the safe loopback-only default. An explicitly empty list is a
	// configuration error; operators must name the Docker subnet deliberately.
	AllowedCIDRs []string
}

type sharedCredential struct {
	digest   [32]byte
	services map[string]bool
}

type SharedServer struct {
	resolver        *LocalResolver
	credentials     []sharedCredential
	allowedNetworks []netip.Prefix
}

func NewSharedServer(engine *Engine, options SharedServerOptions) (*SharedServer, error) {
	resolver, err := NewLocalResolver(engine, options.Catalog)
	if err != nil {
		return nil, err
	}
	if len(options.Credentials) == 0 {
		return nil, fmt.Errorf("i18n shared server requires service credentials")
	}
	server := &SharedServer{resolver: resolver}
	networks := options.AllowedCIDRs
	if networks == nil {
		networks = []string{"127.0.0.1/32", "::1/128"}
	}
	if len(networks) == 0 {
		return nil, fmt.Errorf("i18n shared server allowed-cidrs cannot be empty")
	}
	for _, value := range networks {
		network, err := netip.ParsePrefix(value)
		if err != nil || strings.TrimSpace(value) != value {
			return nil, fmt.Errorf("i18n shared server contains an invalid allowed CIDR")
		}
		server.allowedNetworks = append(server.allowedNetworks, network.Masked())
	}
	seen := make(map[[32]byte]bool)
	for _, credential := range options.Credentials {
		if len(credential.Token) < 32 || len(credential.Token) > 4096 || strings.TrimSpace(credential.Token) != credential.Token || len(credential.Services) == 0 {
			return nil, fmt.Errorf("i18n shared credential requires a token of 32-4096 bytes and explicit services")
		}
		digest := sha256.Sum256([]byte(credential.Token))
		if seen[digest] {
			return nil, fmt.Errorf("i18n shared credentials contain a duplicate token")
		}
		seen[digest] = true
		entry := sharedCredential{digest: digest, services: make(map[string]bool)}
		for _, service := range credential.Services {
			if !resolver.serviceExists(service) {
				return nil, fmt.Errorf("i18n shared credential contains an unknown service")
			}
			entry.services[service] = true
		}
		server.credentials = append(server.credentials, entry)
	}
	return server, nil
}

func (s *SharedServer) authorize(c *gin.Context, service string) bool {
	token := c.GetHeader(SharedTokenHeader)
	digest := sha256.Sum256([]byte(token))
	matched, allowed := 0, 0
	for _, credential := range s.credentials {
		match := subtle.ConstantTimeCompare(digest[:], credential.digest[:])
		matched |= match
		if credential.services[service] {
			allowed |= match
		}
	}
	if matched != 1 {
		writeSharedError(c, sharedError(401, "UNAUTHORIZED"))
		return false
	}
	if allowed != 1 {
		writeSharedError(c, sharedError(403, "SERVICE_NOT_ALLOWED"))
		return false
	}
	return true
}

func (s *SharedServer) networkAllowed(remoteAddress string) bool {
	peer, err := netip.ParseAddrPort(remoteAddress)
	if err != nil {
		return false
	}
	address := peer.Addr().Unmap().WithZone("")
	for _, network := range s.allowedNetworks {
		if network.Contains(address) {
			return true
		}
	}
	return false
}

func writeSharedError(c *gin.Context, err error) {
	var protocol *SharedError
	if !errors.As(err, &protocol) {
		protocol = &SharedError{Status: 503, Code: "UNAVAILABLE"}
	}
	c.AbortWithStatusJSON(protocol.Status, protocol)
}

func readSharedBody(c *gin.Context, value any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, sharedMaxBody)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return sharedError(413, "REQUEST_TOO_LARGE")
		}
		return sharedError(400, "INVALID_REQUEST")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return sharedError(400, "INVALID_REQUEST")
	}
	return nil
}

func (s *SharedServer) Bind(router *gin.Engine) {
	group := router.Group(SharedPrefix)
	group.Use(func(c *gin.Context) {
		// Only the socket peer is authoritative. Gin.ClientIP and forwarding
		// headers can be controlled by an external caller or an unrelated proxy.
		if !s.networkAllowed(c.Request.RemoteAddr) {
			writeSharedError(c, sharedError(403, "NETWORK_NOT_ALLOWED"))
			return
		}
		c.Next()
	})
	group.Use(dasmiddleware.RequestIDMiddleware())
	group.GET("/rules", func(c *gin.Context) {
		service := c.Query("serviceCode")
		if !s.authorize(c, service) {
			return
		}
		entry, err := s.resolver.ruleSnapshot(c.Request.Context(), service)
		if err != nil {
			writeSharedError(c, err)
			return
		}
		c.Header("ETag", entry.etag)
		c.Header("Cache-Control", "private, no-cache")
		if ifNoneMatchRules(strings.Join(c.Request.Header.Values("If-None-Match"), ","), entry.etag) {
			c.Status(http.StatusNotModified)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", entry.body)
	})
	group.POST("/translations/resolve", func(c *gin.Context) {
		var request ResolveRequest
		if err := readSharedBody(c, &request); err != nil {
			writeSharedError(c, err)
			return
		}
		if !s.authorize(c, request.ServiceCode) {
			return
		}
		value, err := s.resolver.Resolve(c.Request.Context(), request)
		if err != nil {
			writeSharedError(c, err)
			return
		}
		c.JSON(http.StatusOK, value)
	})
	group.POST("/translations/usage", func(c *gin.Context) {
		var request UsageRequest
		if err := readSharedBody(c, &request); err != nil {
			writeSharedError(c, err)
			return
		}
		if !s.authorize(c, request.ServiceCode) {
			return
		}
		if err := s.resolver.ReportUsage(c.Request.Context(), request); err != nil {
			writeSharedError(c, err)
			return
		}
		// This confirms the whole batch is queued in memory, not persisted.
		c.Header(UsageAcceptedHeader, strconv.Itoa(distinctUsageIDs(request.Items)))
		c.Header(UsageStateHeader, "queued")
		c.Status(http.StatusNoContent)
	})
	s.bindV2(router)
}

func (s *SharedServer) bindV2(router *gin.Engine) {
	group := router.Group(SharedV2Prefix)
	group.Use(func(c *gin.Context) {
		if !s.networkAllowed(c.Request.RemoteAddr) {
			writeSharedError(c, sharedError(403, "NETWORK_NOT_ALLOWED"))
			return
		}
		c.Next()
	})
	group.Use(dasmiddleware.RequestIDMiddleware())
	group.GET("/rules", func(c *gin.Context) {
		service := c.Query("serviceCode")
		if !s.authorize(c, service) {
			return
		}
		entry, err := s.resolver.ruleSnapshot(c.Request.Context(), service)
		if err != nil {
			writeSharedError(c, err)
			return
		}
		version := c.Query("serviceCatalogVersion")
		if version == "" || version != entry.v2.ServiceCatalogVersion {
			writeSharedError(c, sharedError(409, "CATALOG_CHANGED"))
			return
		}
		c.Header("ETag", entry.v2ETag)
		c.Header("Cache-Control", "private, no-cache")
		if ifNoneMatchRules(strings.Join(c.Request.Header.Values("If-None-Match"), ","), entry.v2ETag) {
			c.Status(http.StatusNotModified)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", entry.v2Body)
	})
	group.POST("/translations/resolve", func(c *gin.Context) {
		var request ResolveRequestV2
		if err := readSharedBody(c, &request); err != nil {
			writeSharedError(c, err)
			return
		}
		if !s.authorize(c, request.ServiceCode) {
			return
		}
		value, err := s.resolver.ResolveForCatalog(c.Request.Context(), request.normalized())
		if err != nil {
			writeSharedError(c, err)
			return
		}
		c.JSON(http.StatusOK, ResolveResponseV2{ServiceCatalogVersion: request.ServiceCatalogVersion, ServiceRuleVersion: value.RuleVersion, Items: value.Items})
	})
}
