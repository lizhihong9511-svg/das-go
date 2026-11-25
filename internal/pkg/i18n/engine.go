package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const contextKey = "das.i18n.engine"

type snapshot struct {
	DefaultSourceLang      string
	Version                uint64
	Routes                 map[string][]Rule
	Catalog                *Catalog
	AutomaticCatalog       *Catalog
	ServiceVersions        map[string]uint64
	ServiceCatalogVersions map[string]string
}
type leaf struct {
	Reference   fieldpath.Reference
	Translation Translation
	Rule        Rule
}

type Engine struct {
	db                  *gorm.DB
	readPool            *sqliteReadPool
	storageMetrics      storageDiagnostics
	redis               *redis.Client
	cacheNamespace      string
	cacheEpoch          atomic.Uint64
	cacheMisses         atomic.Uint64
	cacheErrors         atomic.Uint64
	cacheNanos          atomic.Uint64
	service             string
	current             atomic.Pointer[snapshot]
	reloadMu            sync.Mutex
	defaultSourceLang   string
	ctx                 context.Context
	cancel              context.CancelFunc
	wg                  sync.WaitGroup
	lifeMu              sync.Mutex
	closed              bool
	startOnce           sync.Once
	closeOnce           sync.Once
	model               *synchronousModel
	usageMu             sync.Mutex
	usage               map[uint64]time.Time
	usageStopped        bool
	usageDropped        atomic.Uint64
	usageRunner         *usageScheduler
	usageGrantMu        sync.Mutex
	usageGrants         map[uint64]uint64
	usageGrantOrder     []uint64
	usageGrantNext      int
	modelCalls          atomic.Uint64
	cacheHits           atomic.Uint64
	misses              atomic.Uint64
	readNanos           atomic.Uint64
	readQueries         atomic.Uint64
	transformNanos      atomic.Uint64
	worker              bool
	managementLoad      atomic.Pointer[managementLoadState]
	catalogCandidateDir string
	catalogSyncEnabled  bool
	compiledCatalog     *Catalog
	catalogMu           sync.Mutex

	displayMaxResponseBytes int
	jsonTranslationLimits   JSONTranslationLimits
	translationCacheTTL     time.Duration
}

var processEngine *Engine

func Migrate(db *gorm.DB) error {
	return migrateSchema(db)
}

// Install is opt-in, and must run before business routes are registered.
func Install(router *gin.Engine, service string) error {
	foundation, err := PrepareFoundationFromConfig()
	if err != nil || foundation == nil {
		return err
	}
	if service != "das-config-server" {
		foundation.Close()
		return fmt.Errorf("dynamic translation foundation is limited to das-config-server")
	}
	processEngine = foundation.engine
	foundation.Bind(router)
	foundation.Start()
	return nil
}

func New(db *gorm.DB, client *redis.Client, service string) *Engine {
	ctx, cancel := context.WithCancel(context.Background())
	e := &Engine{db: db, redis: client, cacheNamespace: newCacheNamespace(), service: service, ctx: ctx, cancel: cancel, usage: make(map[uint64]time.Time)}
	e.jsonTranslationLimits = JSONTranslationLimits{MaxRequestBytes: JSONTranslationMaxBody, MaxNodes: jsonTranslationMaxNodes}
	e.translationCacheTTL = translationCacheTTL
	e.usageRunner = newUsageScheduler(service, "provider", e.pendingUsage, e.persistUsage, &e.usageDropped)
	e.current.Store(&snapshot{Routes: make(map[string][]Rule)})
	return e
}

func Shutdown() {
	if processEngine != nil {
		processEngine.Close()
	}
}
func (e *Engine) Close() {
	e.closeOnce.Do(func() {
		e.lifeMu.Lock()
		e.closed = true
		e.usageMu.Lock()
		e.usageStopped = true
		e.usageMu.Unlock()
		e.cancel()
		e.lifeMu.Unlock()
		e.wg.Wait()
		if e.model != nil && e.model.closeHTTPMetrics != nil {
			e.model.closeHTTPMetrics()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		if err := e.flushUsage(ctx); err != nil {
			log.Printf("国际化使用记录最终写库失败 service=%s role=provider pending=%d", e.service, e.pendingUsage())
		}
		e.usageRunner.diag.close()
		if e.redis != nil {
			_ = e.redis.Close()
		}
		e.closeSQLiteReadPool()
	})
}
func (e *Engine) start() {
	e.lifeMu.Lock()
	defer e.lifeMu.Unlock()
	if e.closed {
		return
	}
	e.startOnce.Do(e.startLoops)
}

func (e *Engine) startLoops() {
	e.wg.Add(2)
	go func() {
		defer e.wg.Done()
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-e.ctx.Done():
				return
			case <-t.C:
				e.refreshModelControl()
				if err := e.Reload(); err != nil {
					log.Printf("国际化规则重新加载失败：%v", err)
				}
			}
		}
	}()
	go func() { defer e.wg.Done(); e.usageLoop() }()
}

func latest(db *gorm.DB) (Release, error) {
	var release Release
	err := db.Where("status = ?", "PUBLISHED").Order("id DESC").Take(&release).Error
	if err == gorm.ErrRecordNotFound {
		return Release{}, nil
	}
	return release, err
}

func (e *Engine) Reload() error {
	return e.reloadContext(e.ctx)
}

func (e *Engine) reloadContext(parent context.Context) (err error) {
	// Serialize snapshot reads and publication so an earlier, slower reload cannot
	// overwrite a more recent snapshot.
	e.reloadMu.Lock()
	defer e.reloadMu.Unlock()
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	var next *snapshot
	var release Release
	var rules []Rule
	var catalogRecord CatalogSnapshotRecord
	var automaticRecord CatalogSnapshotRecord
	var target uint64
	defer func() { e.recordManagementLoad(target, err) }()
	err = e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var err error
			release, err = latest(tx)
			if err != nil {
				return err
			}
			target = release.ID
			if release.ID <= e.current.Load().Version {
				return nil
			}
			if err = tx.Where("release_id = ? AND enabled = ?", currentRuleSet, true).Find(&rules).Error; err != nil {
				return err
			}
			next = &snapshot{DefaultSourceLang: release.DefaultSourceLang, Version: release.ID, Routes: make(map[string][]Rule)}
			if release.CatalogVersion != "" {
				catalogRecord, err = readCatalogSnapshotRecord(tx, release.CatalogVersion)
				if err != nil {
					return err
				}
				if catalogRecord.AutomaticVersion != "" {
					automaticRecord, err = readCatalogSnapshotRecord(tx, catalogRecord.AutomaticVersion)
					if err != nil {
						return err
					}
				}
			}
			return nil
		})
	})
	if err == nil && next != nil {
		// Keep CPU-heavy decoding and hashing outside the short database lease.
		// The transaction above captured every input from the same release; this
		// serial reload still publishes only after the entire snapshot validates.
		if err = parent.Err(); err != nil {
			return err
		}
		if release.CatalogVersion != "" {
			if next.Catalog, err = decodeCatalogSnapshot(catalogRecord); err != nil {
				return err
			}
			if next.Catalog.AutomaticVersion != "" {
				if automaticRecord.Version != next.Catalog.AutomaticVersion {
					return fmt.Errorf("automatic catalog snapshot is missing")
				}
				if next.AutomaticCatalog, err = decodeCatalogSnapshot(automaticRecord); err != nil {
					return err
				}
			}
			if next.ServiceVersions, err = decodeServiceVersions(release); err != nil {
				return err
			}
			next.ServiceCatalogVersions = map[string]string{}
			for _, service := range CatalogServiceCodes() {
				next.ServiceCatalogVersions[service] = ServiceCatalogVersion(next.Catalog, service)
			}
		}
		for _, r := range rules {
			if err = validatePath(r.FieldPath); err != nil {
				return err
			}
			key := routeKey(r.ServiceCode, r.HTTPMethod, r.RoutePattern)
			next.Routes[key] = append(next.Routes[key], r)
		}
		if err = parent.Err(); err != nil {
			return err
		}
		e.current.Store(next)
	}
	return err
}

func (e *Engine) Status() gin.H {
	s := e.current.Load()
	n := 0
	for _, rules := range s.Routes {
		for _, r := range rules {
			if r.ServiceCode == e.service {
				n++
			}
		}
	}
	status := gin.H{"serviceCode": e.service, "version": fmt.Sprint(s.Version), "ruleCount": n, "workerEnabled": false, "modelCalls": e.modelCalls.Load(), "cacheHits": e.cacheHits.Load(), "missingFields": e.misses.Load(), "usageDropped": e.usageDropped.Load()}
	status["translationReadQueries"], status["translationReadNanos"], status["translationTotalNanos"] = e.readQueries.Load(), e.readNanos.Load(), e.transformNanos.Load()
	status["cacheEnabled"], status["cacheMisses"], status["cacheErrors"], status["cacheNanos"] = e.CacheEnabled(), e.cacheMisses.Load(), e.cacheErrors.Load(), e.cacheNanos.Load()
	status["sqliteStorage"] = e.storageStatus()
	status["usage"] = e.usageRunner.diag.status()
	if e.model != nil {
		e.model.status(status)
	}
	return status
}

// WriteJSON is called only from successful business response branches.
func WriteJSON(c *gin.Context, status int, value any) (resultErr error) {
	defer func() { reportDisplayFailure(c, resultErr) }()
	if handled, err := TryWriteRemoteJSON(c, status, value); handled || err != nil {
		return err
	}
	v, ok := c.Get(contextKey)
	if !ok {
		c.JSON(status, value)
		return nil
	}
	e, ok := v.(*Engine)
	if !ok || e == nil {
		c.JSON(status, value)
		return nil
	}
	lang := locale.FromRequest(c.Request)
	c.Writer.Header().Add("Vary", "Accept-Language")
	c.Writer.Header().Add("Vary", locale.HeaderLanguage)
	c.Writer.Header().Add("Vary", locale.HeaderResponseMode)
	// A successful payload may still contain original or untranslated fields.
	// Do not declare the entire mixed response to be in the requested language.
	rules := e.current.Load().Routes[routeKey(e.service, c.Request.Method, c.FullPath())]
	if approved, exists := c.Get(approvedRulesContextKey); exists {
		rules, _ = approved.([]Rule)
	}
	active := false
	for _, rule := range rules {
		if rule.Enabled && translationNeeded(e.ruleSourceLanguage(rule), lang) {
			active = true
			break
		}
	}
	if !supportedSourceLanguage(lang) || locale.IsRaw(c.Request.Context()) || !active {
		c.JSON(status, value)
		return nil
	}
	if mismatch, _ := c.Get("das.i18n.catalog-mismatch"); mismatch == true {
		logDisplayFallback(e.service, "provider", newDisplayError("CATALOG_VERSION_CHANGED", nil))
		c.JSON(status, value)
		return nil
	}
	writeResponseCopy(c, status, value, e.service, "provider", func(body []byte) ([]byte, []uint64, error) {
		return e.transform(c.Request.Context(), body, rules, lang)
	}, e.recordUsage)
	return nil
}

// writeResponseCopy keeps optional display translation outside the business
// result. A failed transform discards its entire copy and writes the original
// serialized envelope once, with the original status. Explicit translation APIs
// still receive errors from Transform/resolve rather than using this exit.
func writeResponseCopy(c *gin.Context, status int, value any, service, role string,
	transform func([]byte) ([]byte, []uint64, error), recordUsage func([]uint64, time.Time),
) {
	body, err := json.Marshal(value)
	if err != nil {
		// Let Gin keep its normal serialization-error behavior; an invalid
		// business value must not become an i18n error envelope.
		logDisplayFallback(service, role, newDisplayError("SERIALIZATION_FAILED", err))
		c.JSON(status, value)
		return
	}
	translated, used, err := transform(body)
	if err != nil {
		logDisplayFallback(service, role, err)
		translated, used = body, nil
	}
	c.Status(status)
	c.Header("Content-Type", "application/json; charset=utf-8")
	written, writeErr := c.Writer.Write(translated)
	if err == nil && writeErr == nil && written == len(translated) && c.Writer.Status() == status && status >= 200 && status < 300 && len(used) > 0 {
		recordUsage(used, time.Now().UTC())
	}
	if writeErr != nil || written != len(translated) {
		log.Printf("国际化响应写出失败，未记录译文使用时间 service=%s role=%s", service, role)
	}
	// Headers or body may already have reached the caller. Never ask the
	// response adapter to append another JSON document after a transport error.
}

func logDisplayFallback(service, role string, err error) {
	// Do not log Cause, a resolver error, request values or response text.
	// Reasons are a bounded diagnostic vocabulary, even for custom resolvers.
	reason := "TRANSLATION_UNAVAILABLE"
	var display *DisplayError
	if errors.As(err, &display) {
		switch display.Reason {
		case "CATALOG_VERSION_CHANGED", "RULES_UNAVAILABLE", "SERIALIZATION_FAILED",
			"INPUT_TOO_LARGE", "RESPONSE_TOO_LARGE", "INVALID_RESPONSE", "INVALID_REQUEST",
			"FIELD_SHAPE_INVALID", "INVALID_FIELD_PATH", "TRAVERSAL_LIMIT", "TEXT_TOO_LARGE", "TOO_MANY_ITEMS", "TOO_MANY_FIELDS",
			"STORE_UNAVAILABLE", "NOT_READY", "RESOLVE_FAILED":
			reason = display.Reason
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		reason = "TIMEOUT"
	} else if errors.Is(err, context.Canceled) {
		reason = "CANCELED"
	}
	log.Printf("国际化响应翻译失败，保留原业务响应 service=%s role=%s reason=%s", service, role, reason)
}

func (e *Engine) Transform(ctx context.Context, body []byte, rules []Rule, target string) ([]byte, error) {
	out, _, err := e.transform(ctx, body, rules, target)
	return out, err
}

func (e *Engine) transform(ctx context.Context, body []byte, rules []Rule, target string) ([]byte, []uint64, error) {
	started := time.Now()
	defer func() { e.transformNanos.Add(uint64(time.Since(started))) }()
	if !supportedSourceLanguage(target) {
		return body, nil, nil
	}
	active := make([]Rule, 0, len(rules))
	for _, rule := range rules {
		if rule.Enabled && translationNeeded(e.ruleSourceLanguage(rule), target) {
			active = append(active, rule)
		}
	}
	if len(active) == 0 {
		return body, nil, nil
	}
	if len(body) > e.displayResponseLimit() {
		return body, nil, newDisplayError("INPUT_TOO_LARGE", nil)
	}
	ctx, stop := context.WithTimeout(ctx, TranslationBudget)
	defer stop()
	collectStarted := time.Now()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		e.recordStorageStage(ctx, "response", "collect", collectStarted, err)
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return body, nil, newDisplayError("INVALID_RESPONSE", err)
	}
	var leaves []leaf
	unique := make(map[string]Translation)
	walker := fieldpath.NewWalker(ctx)
	for _, rule := range active {
		sourceLang := e.ruleSourceLanguage(rule)
		// Use the declared source, never the requested display language, as provenance.
		if !rule.Enabled || !translationNeeded(sourceLang, target) {
			continue
		}
		err := collectDisplayLeaves(walker, root, rule.FieldPath, func(ref fieldpath.Reference, text string) error {
			source := strings.TrimSpace(text)
			if source == "" {
				return nil
			}
			if len(text) > sharedMaxText {
				return newDisplayError("TEXT_TOO_LARGE", nil)
			}
			if len(leaves) >= sharedMaxItems {
				return newDisplayError("TOO_MANY_ITEMS", nil)
			}
			t := Translation{ResourceCode: rule.ResourceCode, FieldCode: rule.FieldCode, SourceLang: sourceLang, SourceText: source, SourceHash: hash(source), TargetLang: target, TranslateSource: "AUTO", Status: "PENDING", Version: 1}
			key := identity(t)
			unique[key] = t
			leaves = append(leaves, leaf{Reference: ref, Translation: t, Rule: rule})
			return nil
		})
		if err != nil {
			return body, nil, err
		}
	}
	e.recordStorageStage(ctx, "response", "collect", collectStarted, nil)
	if len(leaves) == 0 {
		return body, nil, nil
	}
	translations, err := e.resolveTranslations(ctx, unique)
	if err != nil {
		return body, nil, newDisplayError("STORE_UNAVAILABLE", err)
	}
	applyStarted := time.Now()
	var missing uint64
	for _, row := range unique {
		if t := translations[identity(row)]; t.Status != "DISABLED" && !validDisplayTranslation(t) {
			missing++
		}
	}
	if missing != 0 {
		e.misses.Add(missing)
		return body, nil, newDisplayError("NOT_READY", nil)
	}
	used := make([]uint64, 0, len(translations))
	for _, l := range leaves {
		t := translations[identity(l.Translation)]
		if t.Status == "DISABLED" {
			continue
		}
		l.Reference.SetString(t.TargetText)
		used = append(used, t.ID)
	}
	if len(used) == 0 {
		e.recordStorageStage(ctx, "response", "apply", applyStarted, nil)
		return body, nil, nil
	}
	out, err := json.Marshal(root)
	e.recordStorageStage(ctx, "response", "apply", applyStarted, err)
	if err != nil {
		return body, nil, newDisplayError("SERIALIZATION_FAILED", err)
	}
	if len(out) > e.displayResponseLimit() {
		return body, nil, newDisplayError("RESPONSE_TOO_LARGE", nil)
	}
	if err := ctx.Err(); err != nil {
		return body, nil, newDisplayError("STORE_UNAVAILABLE", err)
	}
	return out, used, nil
}

func (e *Engine) lookup(ctx context.Context, want map[string]Translation) (_ map[string]Translation, err error) {
	started := time.Now()
	defer func() { e.readNanos.Add(uint64(time.Since(started))) }()
	defer func() {
		if err == nil {
			err = storageContextError(ctx)
		}
		e.recordStorageStage(ctx, "response", "lookup", started, err)
	}()
	snapshot := e.translationCacheSnapshot()
	result, cacheSpent := e.readTranslationCache(ctx, snapshot, want)
	missing := make(map[string]Translation)
	for id, t := range want {
		if _, ok := result[id]; !ok {
			missing[id] = t
		}
	}
	if len(missing) == 0 {
		if snapshot.epoch != e.cacheEpoch.Load() {
			return e.lookupResponseDatabase(ctx, want)
		}
		return result, ctx.Err()
	}
	rows, err := e.lookupResponseDatabase(ctx, missing)
	if err != nil {
		return nil, err
	}
	for id, row := range rows {
		result[id] = row
	}
	// Return the SQLite connection before Redis performs any writes. A late
	// fill retains its captured epoch and cannot enter a newer generation.
	e.fillTranslationCache(ctx, snapshot, rows, translationCacheBudget-cacheSpent)
	if snapshot.epoch != e.cacheEpoch.Load() {
		return e.lookupResponseDatabase(ctx, want)
	}
	return result, ctx.Err()
}

// lookupDatabase is authoritative, including after a model CAS loses to a
// manual edit. It never accesses Redis or changes usage timestamps.
func (e *Engine) lookupDatabase(ctx context.Context, want map[string]Translation) (map[string]Translation, error) {
	return e.lookupDatabaseWith(ctx, want, "writer", e.translationConnection)
}

func (e *Engine) lookupResponseDatabase(ctx context.Context, want map[string]Translation) (map[string]Translation, error) {
	return e.lookupDatabaseWith(ctx, want, "response", e.readTranslationConnection)
}

func (e *Engine) lookupDatabaseWith(ctx context.Context, want map[string]Translation, purpose string, useConnection func(context.Context, func(*gorm.DB) error) error) (map[string]Translation, error) {
	result := make(map[string]Translation)
	if len(want) == 0 {
		return result, ctx.Err()
	}
	type lookupGroup struct {
		source, target string
	}
	groups := make(map[lookupGroup][]string)
	for _, t := range want {
		key := lookupGroup{t.SourceLang, t.TargetLang}
		groups[key] = append(groups[key], t.SourceHash)
	}
	// Each query is one exact semantic/language group, and stays below SQLite's
	// parameter limit. Select only the fields needed for identity and display.
	err := useConnection(ctx, func(connection *gorm.DB) error {
		for group, hashes := range groups {
			for start := 0; start < len(hashes); start += 200 {
				end := start + 200
				if end > len(hashes) {
					end = len(hashes)
				}
				var rows []Translation
				e.readQueries.Add(1)
				queryStarted := time.Now()
				queryErr := connection.Session(&gorm.Session{NewDB: true}).
					Select("id", "usage_service_mask", "resource_code", "field_code", "source_lang", "source_hash", "source_text", "target_lang", "target_text", "status", "version", "translate_source", "locked", "lease_until", "next_attempt_at", "attempts").
					Where("source_lang = ? AND target_lang = ? AND source_hash IN ?", group.source, group.target, hashes[start:end]).
					Find(&rows).Error
				e.recordStorageStage(ctx, purpose, "query", queryStarted, queryErr)
				if queryErr != nil {
					return queryErr
				}
				for _, t := range rows {
					id := identity(t)
					if requested, ok := want[id]; !ok || requested.SourceText != t.SourceText {
						continue
					}
					result[id] = t
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := storageContextError(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

// ruleSourceLanguage uses only reviewed source metadata, never the request
// language or the presence of Han characters. Unknown and AUTO remain raw.
func (e *Engine) ruleSourceLanguage(rule Rule) string {
	var source string
	switch rule.SourceLangMode {
	case "", "INHERIT", "FIXED":
		source = effectiveSourceLanguage(e.defaultSourceLang, rule.SourceLang)
	default:
		return ""
	}
	switch source {
	case locale.Chinese, locale.English:
		return source
	default:
		return ""
	}
}

func (e *Engine) invalidate(t Translation) {
	e.rotateCacheEpoch()
}
