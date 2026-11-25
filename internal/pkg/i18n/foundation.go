package i18n

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/datasource"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

const approvedRulesContextKey = "das.i18n.approved-rules"

const (
	PilotRoute = "/alarm/history/queryHistoryAlarm"
	PilotField = "data[*].content"
)

// FoundationOptions enables the audited response path and optional synchronous
// model client. Rules and translations are never seeded at application startup.
type FoundationOptions struct {
	Enabled               bool
	DisplayEnabled        bool
	Datasource            string
	CatalogCandidateDir   string
	CatalogSyncEnabled    bool
	SQLiteReadPoolEnabled bool
	SQLiteReadConnections int
	DefaultSourceLang     string
	RedisEnabled          bool
	RedisOptions          *redis.Options
	RedisTTL              time.Duration
	RedisConfigError      error
	SharedEnabled         bool
	SharedServices        []string
	SharedAllowedCIDRs    []string
	WorkerEnabled         bool
	ModelEnabled          bool
	ModelPaused           bool
	ModelURL              string
	ModelConcurrency      int
	ModelBatchSize        int
	ModelClientOptions    ModelClientOptions
	ModelTranslator       Translator
	ModelControlReader    func() (ModelControl, error)
	ModelConfigError      error

	DisplayMaxResponseBytes int
	DisplayConfigError      error
	JSONTranslationLimits   JSONTranslationLimits
	JSONTranslationError    error
}

func ReadFoundationOptions(config *viper.Viper) FoundationOptions {
	BindEnvironment(config)
	control, err := readModelControl(config)
	concurrency, concurrencyErr := readModelConcurrency(config)
	if err == nil {
		err = concurrencyErr
	}
	batchSize, batchSizeErr := readModelBatchSize(config)
	if err == nil {
		err = batchSizeErr
	}
	clientOptions, clientErr := readModelClientOptions(config)
	if err == nil {
		err = clientErr
	}
	displayMaxBytes, displayErr := readDisplayMaxResponseBytes(config)
	jsonLimits, jsonLimitsErr := readJSONTranslationLimits(config)
	redisTTL, redisErr := readTranslationCacheTTL(config)
	options := FoundationOptions{
		Enabled: config.GetBool("i18n.enabled"), DisplayEnabled: config.GetBool("i18n.display.enabled"),
		DisplayMaxResponseBytes: displayMaxBytes, DisplayConfigError: displayErr,
		JSONTranslationLimits: jsonLimits, JSONTranslationError: jsonLimitsErr,
		RedisTTL: redisTTL, RedisConfigError: redisErr,
		Datasource: config.GetString("i18n.datasource"), DefaultSourceLang: config.GetString("i18n.default-source-lang"),
		CatalogCandidateDir: strings.TrimSpace(config.GetString("i18n.catalog.candidate-dir")), CatalogSyncEnabled: config.GetBool("i18n.catalog.sync-enabled"),
		SQLiteReadPoolEnabled: config.GetBool("i18n.sqlite.read-pool.enabled"), SQLiteReadConnections: defaultSQLiteReadConnections,
		RedisEnabled: config.GetBool("i18n.redis.enabled"), WorkerEnabled: config.GetBool("i18n.worker.enabled"),
		ModelEnabled: control.Enabled, ModelPaused: control.Paused, ModelURL: strings.TrimSpace(config.GetString("i18n.model.url")), ModelConfigError: err,
		ModelConcurrency:   concurrency,
		ModelBatchSize:     batchSize,
		ModelClientOptions: clientOptions,
	}
	if config.IsSet("i18n.sqlite.read-pool.connections") {
		options.SQLiteReadConnections = config.GetInt("i18n.sqlite.read-pool.connections")
	}
	if options.RedisEnabled {
		password := config.GetString("i18n.redis.password")
		if name := config.GetString("i18n.redis.password-env"); name != "" {
			password = os.Getenv(name)
		}
		options.RedisOptions = &redis.Options{
			Addr:     strings.TrimSpace(config.GetString("i18n.redis.address")),
			Username: config.GetString("i18n.redis.username"), Password: password,
			DB: config.GetInt("i18n.redis.database"),
		}
	}
	options.SharedEnabled = config.GetBool("i18n.internal.enabled")
	if options.SharedEnabled {
		options.SharedServices = config.GetStringSlice("i18n.internal.services")
		if config.IsSet("i18n.internal.allowed-cidrs") {
			options.SharedAllowedCIDRs = config.GetStringSlice("i18n.internal.allowed-cidrs")
			if options.SharedAllowedCIDRs == nil {
				options.SharedAllowedCIDRs = []string{}
			}
		}
	}
	if path := config.ConfigFileUsed(); path != "" {
		options.ModelControlReader = func() (ModelControl, error) {
			fresh := viper.New()
			fresh.SetConfigFile(path)
			if err := fresh.ReadInConfig(); err != nil {
				return ModelControl{}, err
			}
			return readModelControl(fresh)
		}
	}
	return options
}

func readTranslationCacheTTL(config *viper.Viper) (time.Duration, error) {
	const key = "i18n.redis.ttl"
	if !config.IsSet(key) {
		return translationCacheTTL, nil
	}
	value, ok := config.Get(key).(string)
	if !ok {
		return 0, fmt.Errorf("%s must be a positive duration such as 168h", key)
	}
	ttl, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || ttl <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 168h", key)
	}
	return ttl, nil
}

func readDisplayMaxResponseBytes(config *viper.Viper) (int, error) {
	const key = "i18n.display.max-response-bytes"
	if !config.IsSet(key) {
		return defaultDisplayMaxResponseBytes, nil
	}
	var size int64
	switch value := config.Get(key).(type) {
	case int:
		size = int64(value)
	case int64:
		size = value
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer between %d and %d", key, minDisplayMaxResponseBytes, maxDisplayMaxResponseBytes)
		}
		size = parsed
	default:
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, minDisplayMaxResponseBytes, maxDisplayMaxResponseBytes)
	}
	if size < minDisplayMaxResponseBytes || size > maxDisplayMaxResponseBytes {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, minDisplayMaxResponseBytes, maxDisplayMaxResponseBytes)
	}
	return int(size), nil
}

func readModelConcurrency(config *viper.Viper) (int, error) {
	const key = "i18n.model.concurrency"
	if !config.IsSet(key) {
		return 1, nil
	}
	var concurrency int
	switch value := config.Get(key).(type) {
	case int:
		concurrency = value
	case int64:
		if value < 1 || value > 4 {
			return 0, fmt.Errorf("%s must be an integer between 1 and 4", key)
		}
		concurrency = int(value)
	case string:
		var err error
		concurrency, err = strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer between 1 and 4", key)
		}
	default:
		return 0, fmt.Errorf("%s must be an integer between 1 and 4", key)
	}
	// An explicitly configured zero is invalid; only a missing key or a zero
	// value in the Go options struct receives the compatibility default.
	if concurrency < 1 || concurrency > 4 {
		return 0, fmt.Errorf("%s must be an integer between 1 and 4", key)
	}
	return concurrency, nil
}

func readModelControl(config *viper.Viper) (ModelControl, error) {
	result := ModelControl{Paused: true}
	for key, target := range map[string]*bool{"i18n.model.enabled": &result.Enabled, "i18n.model.paused": &result.Paused} {
		value := config.Get(key)
		if value == nil {
			continue
		}
		boolean, ok := value.(bool)
		if !ok {
			return ModelControl{Paused: true}, fmt.Errorf("%s must be boolean", key)
		}
		*target = boolean
	}
	return result, nil
}

// Foundation owns official management routing, synchronous translation, rule
// reload and usage aggregation. Legacy experimental routes and workers stay off.
type Foundation struct {
	engine  *Engine
	display bool
	start   sync.Once
	close   sync.Once
	lifeMu  sync.Mutex
	closed  bool
	shared  *SharedServer
}

func PrepareFoundationFromConfig() (*Foundation, error) {
	options := ReadFoundationOptions(viper.GetViper())
	resolve := datasource.GetDataSourceManager().GetInstance
	if options.Enabled && (strings.TrimSpace(options.Datasource) == "" || strings.TrimSpace(options.Datasource) == "i18n") {
		target, err := resolve("i18n")
		if err != nil {
			return nil, fmt.Errorf("resolve dedicated i18n store: %w", err)
		}
		if legacy, err := resolve("config"); err == nil {
			if err := validateStoreCutover(legacy, target); err != nil {
				return nil, err
			}
		}
	}
	return PrepareFoundation(options, resolve)
}

// PrepareFoundation requires the dedicated i18n data source. Legacy config-store
// translations must be migrated offline before enabling it. Supplying a resolver
// keeps initialization independent of global database resolution.
func PrepareFoundation(options FoundationOptions, resolve func(string) (*gorm.DB, error)) (*Foundation, error) {
	if !options.Enabled {
		return nil, nil
	}
	if options.DisplayConfigError != nil {
		return nil, options.DisplayConfigError
	}
	if options.DisplayMaxResponseBytes == 0 {
		options.DisplayMaxResponseBytes = defaultDisplayMaxResponseBytes
	}
	if options.DisplayMaxResponseBytes < minDisplayMaxResponseBytes || options.DisplayMaxResponseBytes > maxDisplayMaxResponseBytes {
		return nil, fmt.Errorf("i18n.display.max-response-bytes must be an integer between %d and %d", minDisplayMaxResponseBytes, maxDisplayMaxResponseBytes)
	}
	if options.JSONTranslationError != nil {
		return nil, options.JSONTranslationError
	}
	jsonLimits, err := options.JSONTranslationLimits.normalized()
	if err != nil {
		return nil, err
	}
	if options.WorkerEnabled {
		return nil, fmt.Errorf("i18n.worker.enabled must remain false; missing translations are resolved synchronously")
	}
	if options.RedisEnabled && (options.RedisOptions == nil || strings.TrimSpace(options.RedisOptions.Addr) == "" || options.RedisOptions.DB < 0) {
		return nil, fmt.Errorf("i18n.redis.address and a nonnegative database are required when the cache is enabled")
	}
	if options.RedisConfigError != nil {
		return nil, options.RedisConfigError
	}
	if options.RedisTTL == 0 {
		options.RedisTTL = translationCacheTTL
	}
	if options.RedisTTL < 0 {
		return nil, fmt.Errorf("i18n.redis.ttl must be a positive duration such as 168h")
	}
	if options.ModelConfigError != nil {
		return nil, options.ModelConfigError
	}
	if _, err := (ModelOptions{Concurrency: options.ModelConcurrency}).concurrency(); err != nil {
		return nil, err
	}
	if _, err := (ModelOptions{BatchSize: options.ModelBatchSize}).batchSize(); err != nil {
		return nil, err
	}
	translator := options.ModelTranslator
	clientOptions := options.ModelClientOptions
	if clientOptions.URL == "" {
		clientOptions.URL = options.ModelURL
	}
	if translator == nil && clientOptions.URL != "" {
		var err error
		translator, err = NewModelTranslator(clientOptions, nil)
		if err != nil {
			return nil, err
		}
	} else if translator == nil {
		// Even with auto-generation disabled, reject explicitly invalid local
		// model settings. Validation does not probe the network or require a URL.
		if err := ValidateModelClientOptions(clientOptions); err != nil {
			return nil, err
		}
	}
	if options.ModelEnabled && translator == nil {
		return nil, fmt.Errorf("i18n.model.url is required before enabling synchronous translation")
	}
	if options.DefaultSourceLang != "" && !supportedSourceLanguage(options.DefaultSourceLang) {
		return nil, fmt.Errorf("i18n.default-source-lang must be empty, zh-CN or en")
	}
	name := strings.TrimSpace(options.Datasource)
	if name == "" {
		name = "i18n"
	}
	if name != "i18n" {
		return nil, fmt.Errorf("confirmed catalogs require the dedicated i18n SQLite data source; migrate the legacy store before upgrading")
	}
	if options.SQLiteReadPoolEnabled && name == "i18n" && (options.SQLiteReadConnections < 1 || options.SQLiteReadConnections > 16) {
		return nil, fmt.Errorf("i18n.sqlite.read-pool.connections must be between 1 and 16")
	}
	if resolve == nil {
		return nil, fmt.Errorf("i18n data source resolver is required")
	}
	db, err := resolve(name)
	if err != nil {
		return nil, fmt.Errorf("resolve i18n data source: %w", err)
	}
	if db == nil {
		return nil, fmt.Errorf("i18n data source is nil")
	}
	if err = Migrate(db); err != nil {
		return nil, fmt.Errorf("migrate i18n tables: %w", err)
	}
	e := New(db, nil, "das-config-server")
	e.defaultSourceLang = options.DefaultSourceLang
	e.displayMaxResponseBytes = options.DisplayMaxResponseBytes
	e.jsonTranslationLimits = jsonLimits
	e.translationCacheTTL = options.RedisTTL
	if options.SQLiteReadPoolEnabled && name == "i18n" {
		if err := e.configureSQLiteReadPool(options.SQLiteReadConnections); err != nil {
			e.Close()
			return nil, err
		}
	}
	if options.RedisEnabled {
		if err := e.ConfigureCache(options.RedisOptions); err != nil {
			e.Close()
			return nil, err
		}
	}
	if translator != nil {
		if err := e.ConfigureModelWithOptions(translator, ModelControl{Enabled: options.ModelEnabled, Paused: options.ModelPaused}, options.ModelControlReader, ModelOptions{Concurrency: options.ModelConcurrency, BatchSize: options.ModelBatchSize}); err != nil {
			e.Close()
			return nil, err
		}
	}
	if err = e.InitializeCatalog(context.Background(), DefaultCatalog(), options.CatalogCandidateDir, options.CatalogSyncEnabled); err != nil {
		e.Close()
		return nil, fmt.Errorf("load i18n rules: %w", err)
	}
	f := &Foundation{engine: e, display: options.DisplayEnabled}
	if options.SharedEnabled {
		f.shared, err = NewSharedServer(e, SharedServerOptions{Services: options.SharedServices, AllowedCIDRs: options.SharedAllowedCIDRs})
		if err != nil {
			e.Close()
			return nil, err
		}
	}
	return f, nil
}

// Bind must precede business route registration. The catalog supplies supported
// response paths, while published rules carry the maintainer's selection.
// A rule cannot connect a handler that bypasses the common response writer.
func (f *Foundation) Bind(router *gin.Engine) {
	if f == nil {
		return
	}
	f.installManagement(router)
	if f.shared != nil {
		f.shared.Bind(router)
	}
	if !f.display {
		return
	}
	compiled := f.engine.compiledCatalog
	if compiled == nil {
		compiled = DefaultCatalog()
	}
	knownRoutes := compiledJSONRoutes(compiled, f.engine.service)
	var bindingMu sync.Mutex
	var bindingSource *snapshot
	var bindings map[string]map[string]CatalogField
	compatible := true
	router.Use(func(c *gin.Context) {
		c.Set(responseMessageContextKey, f.engine)
		key := routeKey(f.engine.service, c.Request.Method, c.FullPath())
		if _, connected := knownRoutes[key]; connected {
			source := f.engine.current.Load()
			bindingMu.Lock()
			if bindingSource != source {
				bindings, compatible = effectiveLocalDisplayBindings(source, compiled, f.engine.service)
				bindingSource = source
			}
			fields, matches := bindings[key], compatible
			bindingMu.Unlock()
			approved := localDisplayRules(source.Routes[key], fields)
			if len(source.Routes[key]) > 0 && !matches {
				c.Set("das.i18n.catalog-mismatch", true)
			}
			c.Set(contextKey, f.engine)
			c.Set(approvedRulesContextKey, approved)
		}
		c.Next()
	})
}

func (f *Foundation) Start() {
	if f != nil {
		f.lifeMu.Lock()
		defer f.lifeMu.Unlock()
		if !f.closed {
			f.start.Do(f.engine.start)
		}
	}
}

func (f *Foundation) Close() {
	if f != nil {
		f.lifeMu.Lock()
		f.closed = true
		f.lifeMu.Unlock()
		f.close.Do(f.engine.Close)
	}
}

func (f *Foundation) Reload() error {
	if f == nil {
		return nil
	}
	return f.engine.Reload()
}
