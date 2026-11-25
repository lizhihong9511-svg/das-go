package i18n

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

const (
	translationCacheBudget = 100 * time.Millisecond
	translationCacheTTL    = 10 * time.Minute
	translationCacheJitter = time.Minute
)

var cacheNamespaceSequence atomic.Uint64

func newCacheNamespace() string {
	var nonce [16]byte
	if _, err := cryptorand.Read(nonce[:]); err == nil {
		return hex.EncodeToString(nonce[:])
	}
	// Cache identities are not credentials. An optional optimization must not
	// block startup if the random source fails.
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), cacheNamespaceSequence.Add(1))
}

// ConfigureCache copies a named Redis configuration into an owned client. It
// never pings Redis or modifies/owns a shared business client. Call before
// serving requests; Close releases only this dedicated client.
func (e *Engine) ConfigureCache(options *redis.Options) error {
	if options == nil || strings.TrimSpace(options.Addr) == "" || options.DB < 0 {
		return fmt.Errorf("i18n cache Redis address and a nonnegative database are required")
	}
	e.lifeMu.Lock()
	defer e.lifeMu.Unlock()
	if e.closed || e.redis != nil {
		return fmt.Errorf("i18n cache already configured or closed")
	}
	copy := *options
	copy.Addr = strings.TrimSpace(copy.Addr)
	copy.MaxRetries = -1
	copy.DialerRetries = 1
	copy.DialTimeout = translationCacheBudget
	copy.ReadTimeout = translationCacheBudget
	copy.WriteTimeout = translationCacheBudget
	copy.PoolTimeout = translationCacheBudget
	copy.ContextTimeoutEnabled = true
	copy.Protocol = 2
	copy.DisableIdentity = true
	copy.MinIdleConns = 0
	copy.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}
	e.redis = redis.NewClient(&copy)
	return nil
}

func (e *Engine) CacheEnabled() bool { return e.redis != nil }

type translationCacheSnapshot struct {
	client    *redis.Client
	namespace string
	epoch     uint64
}

func (e *Engine) translationCacheSnapshot() translationCacheSnapshot {
	return translationCacheSnapshot{client: e.redis, namespace: e.cacheNamespace, epoch: e.cacheEpoch.Load()}
}

func (s translationCacheSnapshot) key(id string) string {
	return "das:i18n:trans:v4:" + s.namespace + ":" + strconv.FormatUint(s.epoch, 10) + ":" + id
}

// The single config writer rotates after a committed manual/state change and
// before acknowledging it. In-flight fills retain the old generation, even if
// their Redis response times out. Restarting creates a fresh namespace; old
// keys expire without scanning or deleting any shared business keys.
func (e *Engine) rotateCacheEpoch() { e.cacheEpoch.Add(1) }

type translationCacheValue struct {
	UsageServiceMask uint64 `json:"usageServiceMask"`
	Schema           int    `json:"schema"`
	ID               uint64 `json:"id"`
	Version          uint64 `json:"version"`
	ResourceCode     string `json:"resourceCode"`
	FieldCode        string `json:"fieldCode"`
	SourceLang       string `json:"sourceLang"`
	SourceHash       string `json:"sourceHash"`
	SourceText       string `json:"sourceText"`
	TargetLang       string `json:"targetLang"`
	TargetText       string `json:"targetText"`
	TranslateSource  string `json:"translateSource"`
	Locked           bool   `json:"locked"`
	Status           string `json:"status"`
}

func cacheValue(t Translation) translationCacheValue {
	return translationCacheValue{Schema: 3, UsageServiceMask: t.UsageServiceMask, ID: t.ID, Version: t.Version, ResourceCode: t.ResourceCode, FieldCode: t.FieldCode, SourceLang: t.SourceLang, SourceHash: t.SourceHash, SourceText: t.SourceText, TargetLang: t.TargetLang, TargetText: t.TargetText, TranslateSource: t.TranslateSource, Locked: t.Locked, Status: t.Status}
}

func (v translationCacheValue) translation() Translation {
	return Translation{UsageServiceMask: v.UsageServiceMask, ID: v.ID, Version: v.Version, ResourceCode: v.ResourceCode, FieldCode: v.FieldCode, SourceLang: v.SourceLang, SourceHash: v.SourceHash, SourceText: v.SourceText, TargetLang: v.TargetLang, TargetText: v.TargetText, TranslateSource: v.TranslateSource, Locked: v.Locked, Status: v.Status}
}

func cacheable(t Translation) bool {
	return t.ID > 0 && t.Version > 0 && t.Status == "READY" &&
		strings.TrimSpace(t.TargetText) != "" && len(t.TargetText) <= 16384 && utf8.ValidString(t.TargetText)
}

func (e *Engine) translationCacheExpiration() time.Duration {
	ttl := e.translationCacheTTL
	if ttl == 0 {
		ttl = translationCacheTTL
	}
	// Preserve the original spread, keeping short and near-overflow TTLs valid.
	jitter := min(translationCacheJitter, ttl/10, time.Duration(1<<63-1)-ttl)
	if jitter > 0 {
		ttl += time.Duration(rand.Int63n(int64(2*jitter)+1)) - jitter
	}
	return ttl
}

func (e *Engine) readTranslationCache(ctx context.Context, snapshot translationCacheSnapshot, want map[string]Translation) (map[string]Translation, time.Duration) {
	result := make(map[string]Translation)
	if snapshot.client == nil || len(want) == 0 || ctx.Err() != nil {
		return result, 0
	}
	started := time.Now()
	defer func() { e.cacheNanos.Add(uint64(time.Since(started))) }()
	ids, keys := make([]string, 0, len(want)), make([]string, 0, len(want))
	for id := range want {
		ids, keys = append(ids, id), append(keys, snapshot.key(id))
	}
	cacheCtx, cancel := context.WithTimeout(ctx, translationCacheBudget)
	values, err := snapshot.client.MGet(cacheCtx, keys...).Result()
	cancel()
	if err != nil {
		e.cacheErrors.Add(1)
	} else {
		for i, value := range values {
			if i >= len(ids) {
				break
			}
			data, ok := value.(string)
			if !ok {
				continue
			}
			var cached translationCacheValue
			if len(data) > 128*1024 || json.Unmarshal([]byte(data), &cached) != nil || cached.Schema != 3 {
				e.cacheErrors.Add(1)
				continue
			}
			row := cached.translation()
			if !cacheable(row) || identity(row) != ids[i] || row.SourceText != want[ids[i]].SourceText {
				e.cacheErrors.Add(1)
				continue
			}
			result[ids[i]] = row
			e.cacheHits.Add(1)
		}
	}
	e.cacheMisses.Add(uint64(len(want) - len(result)))
	return result, time.Since(started)
}

func (e *Engine) fillTranslationCache(ctx context.Context, snapshot translationCacheSnapshot, rows map[string]Translation, budget time.Duration) {
	if snapshot.client == nil || budget <= 0 || ctx.Err() != nil || snapshot.epoch != e.cacheEpoch.Load() {
		return
	}
	if budget > translationCacheBudget {
		budget = translationCacheBudget
	}
	started := time.Now()
	defer func() { e.cacheNanos.Add(uint64(time.Since(started))) }()
	cacheCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	pipe := snapshot.client.Pipeline()
	for id, row := range rows {
		if !cacheable(row) || identity(row) != id {
			continue
		}
		data, err := json.Marshal(cacheValue(row))
		if err != nil {
			continue
		}
		pipe.Set(cacheCtx, snapshot.key(id), data, e.translationCacheExpiration())
	}
	if pipe.Len() == 0 {
		return
	}
	if _, err := pipe.Exec(cacheCtx); err != nil {
		e.cacheErrors.Add(1)
	}
}
