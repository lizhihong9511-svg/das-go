package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

const remoteContextKey = "das.i18n.remote"
const defaultRulesRefreshInterval = 15 * time.Second

type HTTPResolverOptions struct {
	BaseURL               string
	Service               string
	Client                *http.Client
	ServiceCatalogVersion string
	// LegacyV1 is an explicit migration/test opt-in, never an automatic fallback.
	LegacyV1 bool
}

type HTTPResolver struct {
	baseURL               string
	service               string
	client                *http.Client
	serviceCatalogVersion string
	legacyV1              bool
}

func NewHTTPResolver(options HTTPResolverOptions) (*HTTPResolver, error) {
	base, err := url.Parse(options.BaseURL)
	if err != nil || base == nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Path != "" && base.Path != "/") {
		return nil, fmt.Errorf("i18n remote base-url must be an http(s) origin without credentials, path, query or fragment")
	}
	if !categoryCode.MatchString(options.Service) {
		return nil, fmt.Errorf("i18n remote requires a valid service")
	}
	client := &http.Client{Transport: &http.Transport{MaxIdleConns: 100, MaxIdleConnsPerHost: 20, IdleConnTimeout: 90 * time.Second}}
	if options.Client != nil {
		copy := *options.Client
		client = &copy
	}
	client.Timeout = 35 * time.Second
	// Keep internal translation traffic on the configured config origin.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	version := options.ServiceCatalogVersion
	if version == "" && !options.LegacyV1 {
		version = ServiceCatalogVersion(DefaultCatalog(), options.Service)
	}
	return &HTTPResolver{baseURL: strings.TrimRight(options.BaseURL, "/"), service: options.Service, client: client, serviceCatalogVersion: version, legacyV1: options.LegacyV1}, nil
}

func (r *HTTPResolver) request(ctx context.Context, method, path string, request, result any) error {
	return r.requestChecked(ctx, method, path, request, result, nil)
}

func (r *HTTPResolver) resolveResponseMessage(ctx context.Context, message string) (string, error) {
	var translated string
	err := r.request(locale.WithLanguage(ctx, locale.English), http.MethodPost, jsonTranslationRoute, message, &translated)
	return translated, err
}

func (r *HTTPResolver) requestChecked(ctx context.Context, method, path string, request, result any, checkResponse func(*http.Response) error) error {
	return r.requestCheckedPrefix(ctx, SharedPrefix, method, path, request, result, checkResponse)
}

func (r *HTTPResolver) requestCheckedPrefix(ctx context.Context, prefix, method, path string, request, result any, checkResponse func(*http.Response) error) error {
	var reader io.Reader
	if request != nil {
		body, err := json.Marshal(request)
		if err != nil || len(body) > sharedMaxBody {
			return sharedError(413, "REQUEST_TOO_LARGE")
		}
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.baseURL+prefix+path, reader)
	if err != nil {
		return sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	req.Header.Set("Content-Type", "application/json")
	// raw prevents response-exit transformations. The explicit protocol still
	// returns requested translations and never derives its target from headers.
	locale.PrepareInternalRequest(req)
	if id := dasmiddleware.GetRequestID(ctx); id != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, id)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, sharedMaxBody+1))
	if err != nil || len(body) > sharedMaxBody {
		return sharedError(502, "INVALID_RESPONSE")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		protocol := &SharedError{Status: resp.StatusCode, Code: "REMOTE_FAILURE"}
		var wire SharedError
		if json.Unmarshal(body, &wire) == nil && wire.Code != "" && len(wire.Code) <= 64 && categoryCode.MatchString(wire.Code) {
			protocol.Code = wire.Code
		}
		return protocol
	}
	if result == nil {
		if resp.StatusCode != http.StatusNoContent {
			return sharedError(502, "INVALID_RESPONSE")
		}
		if checkResponse != nil {
			return checkResponse(resp)
		}
		return nil
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, result) != nil {
		return sharedError(502, "INVALID_RESPONSE")
	}
	return nil
}

func (r *HTTPResolver) Rules(ctx context.Context, service string) (SharedRules, error) {
	result, err := r.RulesConditional(ctx, service, "")
	return result.Rules, err
}

func (r *HTTPResolver) Resolve(ctx context.Context, request ResolveRequest) (ResolveResponse, error) {
	if !r.legacyV1 {
		return r.ResolveForCatalog(ctx, request)
	}
	if request.ServiceCode != r.service {
		return ResolveResponse{}, sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	if err := validateResolveRequest(request); err != nil {
		return ResolveResponse{}, err
	}
	var result ResolveResponse
	err := r.request(ctx, http.MethodPost, "/translations/resolve", request, &result)
	if err != nil {
		return ResolveResponse{}, err
	}
	if err := validateResolveResponse(request, result); err != nil {
		return ResolveResponse{}, err
	}
	return result, nil
}

func (r *HTTPResolver) ResolveForCatalog(ctx context.Context, request ResolveRequest) (ResolveResponse, error) {
	if request.ServiceCode != r.service {
		return ResolveResponse{}, sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	if err := validateResolveRequest(request); err != nil {
		return ResolveResponse{}, err
	}
	wire := ResolveRequestV2{ServiceCode: request.ServiceCode, ServiceCatalogVersion: request.CatalogVersion, ServiceRuleVersion: request.RuleVersion, TargetLang: request.TargetLang, Items: request.Items}
	var result ResolveResponseV2
	if err := r.requestCheckedPrefix(ctx, SharedV2Prefix, http.MethodPost, "/translations/resolve", wire, &result, nil); err != nil {
		return ResolveResponse{}, err
	}
	if result.ServiceCatalogVersion != request.CatalogVersion {
		return ResolveResponse{}, sharedError(502, "INVALID_RESPONSE")
	}
	normalized := ResolveResponse{RuleVersion: result.ServiceRuleVersion, Items: result.Items}
	if err := validateResolveResponse(request, normalized); err != nil {
		return ResolveResponse{}, err
	}
	return normalized, nil
}

// validateResolveResponse also protects consumers backed by a custom Resolver.
// FALLBACK remains a valid protocol result; display exits reject it separately.
func validateResolveResponse(request ResolveRequest, result ResolveResponse) error {
	if result.RuleVersion != request.RuleVersion || len(result.Items) != len(request.Items) {
		return sharedError(502, "INVALID_RESPONSE")
	}
	seen := make(map[string]bool, len(result.Items))
	want := make(map[string]string, len(request.Items))
	for _, item := range request.Items {
		want[item.ItemID] = item.SourceText
	}
	for _, item := range result.Items {
		source, exists := want[item.ItemID]
		if !exists || seen[item.ItemID] || !utf8.ValidString(item.Text) || len(item.Text) > sharedMaxText {
			return sharedError(502, "INVALID_RESPONSE")
		}
		seen[item.ItemID] = true
		switch item.State {
		case "READY":
			id, err := parseRuleVersion(item.TranslationID)
			version, versionErr := parseRuleVersion(item.TranslationVersion)
			if err != nil || versionErr != nil || id == 0 || version == 0 || strings.TrimSpace(item.Text) == "" {
				return sharedError(502, "INVALID_RESPONSE")
			}
		case "FALLBACK":
			if item.Text != source || item.TranslationID != "" || item.TranslationVersion != "" {
				return sharedError(502, "INVALID_RESPONSE")
			}
		default:
			return sharedError(502, "INVALID_RESPONSE")
		}
	}
	return nil
}

func (r *HTTPResolver) ReportUsage(ctx context.Context, request UsageRequest) error {
	if request.ServiceCode != r.service {
		return sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	expected := distinctUsageIDs(request.Items)
	return r.requestChecked(ctx, http.MethodPost, "/translations/usage", request, nil, func(response *http.Response) error {
		accepted, state := response.Header.Values(UsageAcceptedHeader), response.Header.Values(UsageStateHeader)
		if len(accepted) == 0 || len(state) == 0 {
			return sharedError(502, "USAGE_ACK_MISSING")
		}
		if len(accepted) != 1 || len(state) != 1 || state[0] != "queued" {
			return sharedError(502, "USAGE_ACK_INVALID")
		}
		count, err := strconv.ParseUint(accepted[0], 10, 64)
		if err != nil || expected == 0 || count != uint64(expected) || strconv.FormatUint(count, 10) != accepted[0] {
			return sharedError(502, "USAGE_ACK_INVALID")
		}
		return nil
	})
}

func (r *HTTPResolver) Close() { r.client.CloseIdleConnections() }

type RemoteBinding struct{ RouteID, FieldID string }

type remoteRuleSnapshot struct {
	SharedRules
	ETag                  string
	loaded                bool
	byRoute               map[string][]SharedRule
	serviceCatalogVersion string
}

// RemoteFoundation owns only consumer-side rules and usage aggregation. It
// never opens SQLite, Redis or a model client. Dynamic fields remain restricted
// to compiled common-JSON routes and the provider's matching automatic contract.
type RemoteFoundation struct {
	resolver              Resolver
	service               string
	catalog               *Catalog
	serviceCatalogVersion string
	bindings              map[string]SharedRule
	boundRoutes           map[string]struct{}
	dynamicFields         bool
	dynamicRoutes         map[string]CatalogRoute
	current               atomic.Pointer[remoteRuleSnapshot]
	rulesRefreshInterval  time.Duration
	ruleSync              *ruleSyncDiagnostics
	display               bool
	ctx                   context.Context
	cancel                context.CancelFunc
	start                 sync.Once
	close                 sync.Once
	lifeMu                sync.Mutex
	closed                bool
	wg                    sync.WaitGroup
	refreshGate           chan struct{}
	usageMu               sync.Mutex
	usage                 map[uint64]time.Time
	usageStopped          bool
	usageDropped          atomic.Uint64
	usageRunner           *usageScheduler
}

func NewRemoteFoundation(resolver Resolver, service string, catalog *Catalog, bindings []RemoteBinding) (*RemoteFoundation, error) {
	if resolver == nil || !categoryCode.MatchString(service) {
		return nil, fmt.Errorf("i18n remote foundation requires a resolver and service")
	}
	copy := cloneSharedCatalog(catalog)
	ctx, cancel := context.WithCancel(context.Background())
	f := &RemoteFoundation{resolver: resolver, service: service, catalog: copy, bindings: make(map[string]SharedRule), boundRoutes: make(map[string]struct{}), display: true, ctx: ctx, cancel: cancel, usage: make(map[uint64]time.Time), rulesRefreshInterval: defaultRulesRefreshInterval, refreshGate: make(chan struct{}, 1)}
	f.serviceCatalogVersion = ServiceCatalogVersion(copy, service)
	f.usageRunner = newUsageScheduler(service, "consumer", f.pendingUsage, f.sendUsage, &f.usageDropped)
	f.current.Store(&remoteRuleSnapshot{SharedRules: SharedRules{ServiceCode: service, CatalogVersion: copy.Version, RuleVersion: "0", Rules: []SharedRule{}}, byRoute: make(map[string][]SharedRule)})
	for _, binding := range bindings {
		route, found := copy.Route(binding.RouteID)
		field, hasField := copy.Field(binding.RouteID, binding.FieldID)
		key := binding.RouteID + "\x00" + binding.FieldID
		if !found || !hasField || route.ServiceCode != service || !sharedFieldAllowed(route, field) {
			cancel()
			f.usageRunner.diag.close()
			return nil, fmt.Errorf("i18n remote binding requires a supported string path and common JSON response exit")
		}
		if _, duplicate := f.bindings[key]; duplicate {
			cancel()
			f.usageRunner.diag.close()
			return nil, fmt.Errorf("i18n remote binding is duplicated")
		}
		f.bindings[key] = SharedRule{RouteID: route.ID, FieldID: field.ID, HTTPMethod: route.HTTPMethod, RoutePattern: route.RoutePattern, FieldPath: field.FieldPath, ResourceCode: field.ResourceCode, FieldCode: field.FieldCode, SourceLang: field.SourceLang}
		f.boundRoutes[routeKey(service, route.HTTPMethod, route.RoutePattern)] = struct{}{}
	}
	f.ruleSync = newRuleSyncDiagnostics(service)
	return f, nil
}

// NewDynamicRemoteFoundation is the production automatic-binding mode. Explicit
// NewRemoteFoundation callers retain their fixed field allowlist and v2 contract.
func NewDynamicRemoteFoundation(resolver Resolver, service string, catalog *Catalog) (*RemoteFoundation, error) {
	copy := cloneSharedCatalog(catalog)
	bindings := []RemoteBinding{}
	for _, route := range copy.Routes {
		if route.ServiceCode == service {
			for _, field := range route.Fields {
				if sharedFieldAllowed(route, field) {
					bindings = append(bindings, RemoteBinding{RouteID: route.ID, FieldID: field.ID})
				}
			}
		}
	}
	f, err := NewRemoteFoundation(resolver, service, copy, bindings)
	if err != nil {
		return nil, err
	}
	f.dynamicFields = true
	f.dynamicRoutes = make(map[string]CatalogRoute)
	for key, route := range compiledJSONRoutes(copy, service) {
		f.boundRoutes[key] = struct{}{}
		f.dynamicRoutes[route.ID] = route
	}
	return f, nil
}

func (f *RemoteFoundation) hasDisplayBindings() bool {
	return len(f.bindings) > 0 || (f.dynamicFields && len(f.boundRoutes) > 0)
}

func (f *RemoteFoundation) acceptsEffectiveRule(rule SharedRule) bool {
	route, exists := f.dynamicRoutes[rule.RouteID]
	if !exists || route.ServiceCode != f.service || rule.HTTPMethod != route.HTTPMethod || rule.RoutePattern != route.RoutePattern || rule.RouteID != hash(routeKey(f.service, rule.HTTPMethod, rule.RoutePattern))[:32] || rule.FieldID != hash(rule.RouteID + "\x00" + rule.FieldPath)[:32] {
		return false
	}
	field := CatalogField{ID: rule.FieldID, FieldPath: rule.FieldPath, ValueType: "string", ResourceCode: rule.ResourceCode, FieldCode: rule.FieldCode, SourceLang: rule.SourceLang, CanTranslate: true, Connected: true}
	return sharedFieldAllowed(route, field)
}

func (f *RemoteFoundation) Refresh(ctx context.Context) (err error) {
	if f == nil || !f.hasDisplayBindings() {
		return nil
	}
	// Register explicit and periodic refreshes before Close starts waiting.
	f.lifeMu.Lock()
	if f.closed {
		f.lifeMu.Unlock()
		return context.Canceled
	}
	f.wg.Add(1)
	f.lifeMu.Unlock()
	defer f.wg.Done()
	result := "error"
	defer func() { f.ruleSync.record(result, err) }()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	stop := context.AfterFunc(f.ctx, cancel)
	defer stop()
	// The same budget covers both serialization and the actual HTTP request.
	select {
	case f.refreshGate <- struct{}{}:
		defer func() { <-f.refreshGate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	old := f.current.Load()
	var fetched RulesFetchResult
	effectiveFetch := false
	if resolver, ok := f.resolver.(EffectiveCatalogResolver); ok && f.dynamicFields {
		effectiveFetch = true
		var result EffectiveRulesFetchResult
		result, err = resolver.RulesForEffectiveCatalog(ctx, f.service, f.serviceCatalogVersion, old.ETag)
		fetched = result.RulesFetchResult
		if err == nil && (result.BaseCatalogVersion != f.serviceCatalogVersion || !validCatalogFingerprint(result.ServiceCatalogVersion)) {
			err = sharedError(502, "INVALID_RESPONSE")
		}
	} else if versioned, ok := f.resolver.(ServiceCatalogResolver); ok {
		fetched, err = versioned.RulesForCatalog(ctx, f.service, f.serviceCatalogVersion, old.ETag)
	} else if conditional, ok := f.resolver.(ConditionalRulesResolver); ok {
		fetched, err = conditional.RulesConditional(ctx, f.service, old.ETag)
	} else {
		fetched.Rules, err = f.resolver.Rules(ctx, f.service)
	}
	if err != nil {
		var protocol *SharedError
		if errors.As(err, &protocol) && protocol.Code == "INVALID_RESPONSE" {
			f.clearRulesETag(old)
		}
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if fetched.NotModified {
		if !old.loaded || old.ETag == "" || !sameRuleETag(old.ETag, fetched.ETag) || old.serviceCatalogVersion != fetched.ServiceCatalogVersion {
			f.clearRulesETag(old)
			return sharedError(502, "INVALID_RESPONSE")
		}
		result = "not_modified"
		return nil
	}
	if fetched.ETag != "" && !validRuleETag(fetched.ETag) {
		f.clearRulesETag(old)
		return sharedError(502, "INVALID_RESPONSE")
	}
	next := fetched.Rules
	expectedCatalog := f.catalog.Version
	if effectiveFetch {
		expectedCatalog = fetched.ServiceCatalogVersion
	} else if fetched.ServiceCatalogVersion != "" {
		expectedCatalog = f.serviceCatalogVersion
		if fetched.ServiceCatalogVersion != expectedCatalog {
			return sharedError(409, "CATALOG_CHANGED")
		}
	}
	if next.ServiceCode != f.service || next.CatalogVersion != expectedCatalog {
		return sharedError(409, "CATALOG_CHANGED")
	}
	version, err := parseRuleVersion(next.RuleVersion)
	if err != nil {
		return sharedError(502, "INVALID_RESPONSE")
	}
	oldVersion, _ := parseRuleVersion(old.RuleVersion)
	if version < oldVersion {
		return sharedError(409, "RULE_VERSION_CHANGED")
	}
	seen := make(map[string]bool)
	if (effectiveFetch && next.Rules == nil) || len(next.Rules) > sharedMaxRules {
		return sharedError(502, "INVALID_RESPONSE")
	}
	filtered := make([]SharedRule, 0, len(f.bindings))
	byRoute := make(map[string][]SharedRule)
	for _, remote := range next.Rules {
		key := remote.RouteID + "\x00" + remote.FieldID
		if seen[key] {
			return sharedError(502, "INVALID_RESPONSE")
		}
		seen[key] = true
		if effectiveFetch {
			if !f.acceptsEffectiveRule(remote) {
				return sharedError(502, "INVALID_RESPONSE")
			}
			filtered = append(filtered, remote)
			route := routeKey(f.service, remote.HTTPMethod, remote.RoutePattern)
			byRoute[route] = append(byRoute[route], remote)
		} else if local, bound := f.bindings[key]; bound {
			remoteSource := remote.SourceLang
			remote.SourceLang = local.SourceLang
			if remote != local || (remoteSource != "" && !supportedSourceLanguage(remoteSource)) {
				return sharedError(409, "CATALOG_CHANGED")
			}
			local.SourceLang = remoteSource
			filtered = append(filtered, local)
			route := routeKey(f.service, local.HTTPMethod, local.RoutePattern)
			byRoute[route] = append(byRoute[route], local)
		}
	}
	if effectiveFetch {
		if err := validateEffectiveRulePaths(ctx, filtered); err != nil {
			return err
		}
	}
	next.Rules = filtered
	if err := ctx.Err(); err != nil {
		return err
	}
	f.current.Store(&remoteRuleSnapshot{SharedRules: next, ETag: fetched.ETag, loaded: true, byRoute: byRoute, serviceCatalogVersion: fetched.ServiceCatalogVersion})
	result = "updated"
	return nil
}

// refreshGate serializes updates to both accepted rules and their validator.
func (f *RemoteFoundation) clearRulesETag(old *remoteRuleSnapshot) {
	if old.ETag != "" {
		next := *old
		next.ETag = ""
		f.current.Store(&next)
	}
}

func (f *RemoteFoundation) Start() {
	if f == nil {
		return
	}
	f.lifeMu.Lock()
	defer f.lifeMu.Unlock()
	if f.closed {
		return
	}
	f.start.Do(func() {
		if f.hasDisplayBindings() {
			f.wg.Add(1)
			go func() {
				defer f.wg.Done()
				_ = f.Refresh(f.ctx)
				ticker := time.NewTicker(f.rulesRefreshInterval)
				defer ticker.Stop()
				for {
					select {
					case <-f.ctx.Done():
						return
					case <-ticker.C:
						_ = f.Refresh(f.ctx)
					}
				}
			}()
		}
		f.wg.Add(1)
		go func() {
			defer f.wg.Done()
			f.usageRunner.run(f.ctx)
		}()
	})
}

func (f *RemoteFoundation) Close() {
	if f == nil {
		return
	}
	f.close.Do(func() {
		f.lifeMu.Lock()
		f.closed = true
		f.usageMu.Lock()
		f.usageStopped = true
		f.usageMu.Unlock()
		f.cancel()
		f.lifeMu.Unlock()
		f.wg.Wait()
		// wg also includes explicit Refresh calls and queued refresh waiters.
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		if err := f.flushUsage(ctx); err != nil {
			log.Printf("国际化退出前使用记录提交失败；service=%s role=consumer pending=%d", f.service, f.pendingUsage())
		}
		f.usageRunner.diag.close()
		f.ruleSync.close()
		if closer, ok := f.resolver.(interface{ Close() }); ok {
			closer.Close()
		}
	})
}

func (f *RemoteFoundation) Bind(router *gin.Engine) {
	if f == nil || !f.display {
		return
	}
	translator, hasMessageTranslator := f.resolver.(responseMessageTranslator)
	if !hasMessageTranslator && !f.hasDisplayBindings() {
		return
	}
	router.Use(func(c *gin.Context) {
		if hasMessageTranslator {
			c.Set(responseMessageContextKey, translator)
		}
		if _, bound := f.boundRoutes[routeKey(f.service, c.Request.Method, c.FullPath())]; bound {
			c.Set(remoteContextKey, f)
		}
		c.Next()
	})
}

type remoteLeaf struct {
	reference fieldpath.Reference
	itemID    string
}

func (f *RemoteFoundation) Transform(ctx context.Context, method, path string, body []byte, target string, raw bool) ([]byte, []uint64, error) {
	return f.transformAttempt(ctx, method, path, body, target, raw, true)
}

func (f *RemoteFoundation) transformAttempt(ctx context.Context, method, path string, body []byte, target string, raw, retry bool) ([]byte, []uint64, error) {
	if f == nil || !f.display || raw || !supportedSourceLanguage(target) {
		return body, nil, nil
	}
	if _, bound := f.boundRoutes[routeKey(f.service, method, path)]; !bound {
		return body, nil, nil
	}
	snapshot := f.current.Load()
	if snapshot == nil || !snapshot.loaded {
		return body, nil, newDisplayError("RULES_UNAVAILABLE", nil)
	}
	rules := snapshot.byRoute[routeKey(f.service, method, path)]
	needed := false
	for _, rule := range rules {
		if translationNeeded(rule.SourceLang, target) {
			needed = true
			break
		}
	}
	if !needed {
		return body, nil, nil
	}
	if len(body) > sharedMaxBody {
		return body, nil, newDisplayError("RESPONSE_TOO_LARGE", nil)
	}
	// Start the display budget only after business handling has completed;
	// collection, resolution and response-copy encoding share this deadline.
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	request := ResolveRequest{ServiceCode: f.service, CatalogVersion: snapshot.CatalogVersion, RuleVersion: snapshot.RuleVersion, TargetLang: target, Items: []ResolveItem{}}
	var leaves []remoteLeaf
	dedup := make(map[string]string)
	walker := fieldpath.NewWalker(ctx)
	for _, rule := range rules {
		if !translationNeeded(rule.SourceLang, target) {
			continue
		}
		err := collectDisplayLeaves(walker, root, rule.FieldPath, func(ref fieldpath.Reference, text string) error {
			if strings.TrimSpace(text) == "" {
				return nil
			}
			if len(text) > sharedMaxText {
				return newDisplayError("TEXT_TOO_LARGE", nil)
			}
			if len(leaves) >= sharedMaxItems {
				return newDisplayError("TOO_MANY_FIELDS", nil)
			}
			key := rule.RouteID + "\x00" + rule.FieldID + "\x00" + text
			id, found := dedup[key]
			if !found {
				id = strconv.Itoa(len(request.Items) + 1)
				dedup[key] = id
				request.Items = append(request.Items, ResolveItem{ItemID: id, RouteID: rule.RouteID, FieldID: rule.FieldID, SourceText: text})
			}
			leaves = append(leaves, remoteLeaf{reference: ref, itemID: id})
			return nil
		})
		if err != nil {
			return body, nil, err
		}
	}
	if len(request.Items) == 0 {
		return body, nil, nil
	}
	if err := validateResolveRequest(request); err != nil {
		return body, nil, newDisplayError("INVALID_REQUEST", err)
	}
	var result ResolveResponse
	var err error
	if snapshot.serviceCatalogVersion != "" {
		versioned, ok := f.resolver.(ServiceCatalogResolver)
		if !ok {
			return body, nil, newDisplayError("RESOLVE_FAILED", sharedError(502, "INVALID_RESPONSE"))
		}
		result, err = versioned.ResolveForCatalog(ctx, request)
	} else {
		result, err = f.resolver.Resolve(ctx, request)
	}
	if err != nil {
		var protocol *SharedError
		if retry && errors.As(err, &protocol) && protocol.Code == "RULE_VERSION_CHANGED" {
			if refreshErr := f.Refresh(ctx); refreshErr == nil {
				return f.transformAttempt(ctx, method, path, body, target, raw, false)
			}
		}
		return body, nil, newDisplayError("RESOLVE_FAILED", err)
	}
	if err := ctx.Err(); err != nil {
		return body, nil, newDisplayError("RESOLVE_FAILED", err)
	}
	if err := validateResolveResponse(request, result); err != nil {
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	byID := make(map[string]ResolveResult, len(result.Items))
	for _, item := range result.Items {
		if item.State != "READY" && !originalResolveResult(item) {
			return body, nil, newDisplayError("TRANSLATION_UNAVAILABLE", nil)
		}
		byID[item.ItemID] = item
	}
	used := make(map[uint64]bool)
	for _, leaf := range leaves {
		item := byID[leaf.itemID]
		if originalResolveResult(item) {
			continue
		}
		id, _ := strconv.ParseUint(item.TranslationID, 10, 64)
		leaf.reference.SetString(item.Text)
		used[id] = true
	}
	if len(used) == 0 {
		return body, nil, nil
	}
	out, err := json.Marshal(root)
	if err != nil {
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	if len(out) > sharedMaxBody {
		return body, nil, newDisplayError("RESPONSE_TOO_LARGE", nil)
	}
	if err := ctx.Err(); err != nil {
		return body, nil, newDisplayError("RESOLVE_FAILED", err)
	}
	ids := make([]uint64, 0, len(used))
	for id := range used {
		ids = append(ids, id)
	}
	return out, ids, nil
}

// TryWriteRemoteJSON is called at the common successful response exit. The
// returned bool says whether this explicitly bound remote writer handled it.
// Display failures preserve the original business response and are not returned
// to response adapters. Transport failures also never trigger a second write.
func TryWriteRemoteJSON(c *gin.Context, status int, value any) (bool, error) {
	bound, exists := c.Get(remoteContextKey)
	if !exists {
		return false, nil
	}
	f, ok := bound.(*RemoteFoundation)
	if !ok || f == nil {
		return false, nil
	}
	c.Writer.Header().Add("Vary", "Accept-Language")
	c.Writer.Header().Add("Vary", locale.HeaderLanguage)
	c.Writer.Header().Add("Vary", locale.HeaderResponseMode)
	writeResponseCopy(c, status, value, f.service, "consumer", func(body []byte) ([]byte, []uint64, error) {
		return f.Transform(c.Request.Context(), c.Request.Method, c.FullPath(), body, locale.FromRequest(c.Request), locale.IsRaw(c.Request.Context()))
	}, f.RecordUsage)
	return true, nil
}

func (f *RemoteFoundation) RecordUsage(ids []uint64, at time.Time) {
	if f == nil {
		return
	}
	f.usageMu.Lock()
	if f.usageStopped {
		f.usageMu.Unlock()
		return
	}
	var dropped uint64
	for _, id := range ids {
		if id == 0 {
			continue
		}
		prior, exists := f.usage[id]
		if !exists && len(f.usage) >= maxPendingUsage {
			dropped++
			continue
		}
		if at.After(prior) {
			f.usage[id] = at
		}
	}
	pending := len(f.usage)
	f.usageMu.Unlock()
	if dropped > 0 {
		f.usageRunner.diag.drop(dropped)
	}
	if pending >= usageFlushThreshold {
		f.usageRunner.signal()
	}
}

func (f *RemoteFoundation) pendingUsage() int {
	f.usageMu.Lock()
	defer f.usageMu.Unlock()
	return len(f.usage)
}

// Status reports consumer-local diagnostics; it never queries the provider.
func (f *RemoteFoundation) Status() gin.H {
	if f == nil {
		return gin.H{}
	}
	current := f.current.Load()
	bindings := len(f.bindings)
	if f.dynamicFields && current.loaded {
		bindings = len(current.Rules)
	}
	return gin.H{"serviceCode": f.service, "scope": "CURRENT_INSTANCE", "usageDropped": f.usageDropped.Load(), "usage": f.usageRunner.diag.status(), "ruleSync": f.ruleSync.status(f.hasDisplayBindings(), bindings, f.rulesRefreshInterval, current.RuleVersion)}
}

func (f *RemoteFoundation) flushUsage(ctx context.Context) error {
	return f.usageRunner.submit(ctx)
}

func (f *RemoteFoundation) sendUsage(ctx context.Context) error {
	f.usageMu.Lock()
	batch := make(map[uint64]time.Time, len(f.usage))
	for id, at := range f.usage {
		batch[id] = at
	}
	f.usageMu.Unlock()
	for len(batch) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		request := UsageRequest{ServiceCode: f.service, Items: []UsageItem{}}
		part := make(map[uint64]time.Time)
		for id, at := range batch {
			part[id] = at
			delete(batch, id)
			request.Items = append(request.Items, UsageItem{TranslationID: strconv.FormatUint(id, 10), UsedAt: at})
			if len(request.Items) == 200 {
				break
			}
		}
		if err := f.resolver.ReportUsage(ctx, request); err != nil {
			return err
		}
		f.usageMu.Lock()
		for id, at := range part {
			if !f.usage[id].After(at) {
				delete(f.usage, id)
			}
		}
		f.usageMu.Unlock()
	}
	return nil
}

type RemoteOptions struct {
	Enabled              bool
	DisplayEnabled       bool
	BaseURL              string
	RulesRefreshInterval string
}

func ReadRemoteOptions(configuration *viper.Viper) RemoteOptions {
	BindEnvironment(configuration)
	interval := defaultRulesRefreshInterval.String()
	if configuration.IsSet("i18n.remote.rules-refresh-interval") {
		interval = configuration.GetString("i18n.remote.rules-refresh-interval")
	}
	return RemoteOptions{Enabled: configuration.GetBool("i18n.remote.enabled"), DisplayEnabled: configuration.GetBool("i18n.display.enabled"), BaseURL: remoteConfigBaseURL(configuration), RulesRefreshInterval: interval}
}

func remoteConfigBaseURL(configuration *viper.Viper) string {
	// Reuse the resolved business client's config origin unless an i18n override
	// is supplied. Do not bind the shared env var to the business key: doing so
	// could change the address used by existing business clients.
	for _, key := range []string{"i18n.remote.base-url", "client.das-config-server.http.base-path"} {
		if value := strings.TrimSpace(configuration.GetString(key)); value != "" {
			return value
		}
	}
	// Services such as forecast may only have a data-query client. Its address
	// is not necessarily config; use the explicit shared config env var instead.
	return strings.TrimSpace(os.Getenv("DAS_CONFIG_SERVER"))
}

func PrepareRemoteFromConfig(service string) (*RemoteFoundation, error) {
	options := ReadRemoteOptions(viper.GetViper())
	interval, err := parseRulesRefreshInterval(options.RulesRefreshInterval)
	if err != nil {
		return nil, err
	}
	if !options.Enabled {
		return nil, nil
	}
	if options.BaseURL == "" {
		return nil, fmt.Errorf("i18n remote config address is missing: set client.das-config-server.http.base-path or DAS_CONFIG_SERVER; i18n.remote.base-url is an optional override")
	}
	resolver, err := NewHTTPResolver(HTTPResolverOptions{BaseURL: options.BaseURL, Service: service})
	if err != nil {
		return nil, err
	}
	catalog := DefaultCatalog()
	foundation, err := NewDynamicRemoteFoundation(resolver, service, catalog)
	if err != nil {
		resolver.Close()
		return nil, err
	}
	foundation.display = options.DisplayEnabled
	foundation.rulesRefreshInterval = interval
	return foundation, nil
}
