package i18n

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	TranslationBudget     = 30 * time.Second
	PilotRequestBudget    = 55 * time.Second
	translationReadBudget = 250 * time.Millisecond
	translationSaveBudget = 500 * time.Millisecond
	modelBatchSize        = 8 // compatibility default; the effective size is fixed at startup
	modelMaxBatchSize     = 16
	modelWaitingBatches   = 32
	modelCooldown         = 30 * time.Second
)

// ModelControl is separate from the retired background-worker switch.
type ModelControl struct{ Enabled, Paused bool }

// ModelOptions is fixed at startup. Zero values preserve one running batch
// containing at most eight texts for callers which do not specify options.
type ModelOptions struct {
	Concurrency int
	BatchSize   int
}

func (options ModelOptions) concurrency() (int, error) {
	if options.Concurrency == 0 {
		return 1, nil
	}
	if options.Concurrency < 1 || options.Concurrency > 4 {
		return 0, fmt.Errorf("i18n.model.concurrency must be between 1 and 4")
	}
	return options.Concurrency, nil
}

func (options ModelOptions) batchSize() (int, error) {
	if options.BatchSize == 0 {
		return modelBatchSize, nil
	}
	if options.BatchSize < 1 || options.BatchSize > modelMaxBatchSize {
		return 0, fmt.Errorf("i18n.model.batch-size must be between 1 and %d", modelMaxBatchSize)
	}
	return options.BatchSize, nil
}

type translationFlight struct {
	done  chan struct{}
	value Translation
	job   *translationJob
}

type translationJob struct {
	ctx     context.Context
	cancel  context.CancelFunc
	waiters int // guarded by synchronousModel.mu
}

type synchronousModel struct {
	translator       Translator
	control          atomic.Pointer[ModelControl]
	reload           func() (ModelControl, error)
	refreshMu        sync.Mutex
	mu               sync.Mutex
	flights          map[string]*translationFlight
	slots            chan struct{} // configured running batches plus at most 32 waiting batches
	semaphore        chan struct{}
	batchSize        int
	coolUntil        atomic.Int64
	rejected         atomic.Uint64
	failed           atomic.Uint64
	queueNanos       atomic.Uint64
	modelNanos       atomic.Uint64
	saveNanos        atomic.Uint64
	metrics          modelDiagnostics
	closeHTTPMetrics func()
}

// ConfigureModel must precede Start/requests. It never contacts the model.
func (e *Engine) ConfigureModel(translator Translator, control ModelControl, reload func() (ModelControl, error)) error {
	return e.ConfigureModelWithOptions(translator, control, reload, ModelOptions{})
}

// ConfigureModelWithOptions must precede Start/requests and never contacts the
// model. Each execution slot covers precheck, translation, save and reread.
func (e *Engine) ConfigureModelWithOptions(translator Translator, control ModelControl, reload func() (ModelControl, error), options ModelOptions) error {
	if translator == nil {
		return fmt.Errorf("i18n model translator is nil")
	}
	concurrency, err := options.concurrency()
	if err != nil {
		return err
	}
	batchSize, err := options.batchSize()
	if err != nil {
		return err
	}
	e.lifeMu.Lock()
	defer e.lifeMu.Unlock()
	if e.closed || e.model != nil {
		return fmt.Errorf("i18n model already configured or closed")
	}
	m := &synchronousModel{translator: translator, reload: reload, flights: make(map[string]*translationFlight), slots: make(chan struct{}, modelWaitingBatches+concurrency), semaphore: make(chan struct{}, concurrency), batchSize: batchSize}
	m.control.Store(&control)
	e.model = m
	m.closeHTTPMetrics = registerModelHTTPDiagnostics(e.service, m.translator)
	return nil
}

func (e *Engine) refreshModelControl() {
	if e.model == nil || e.model.reload == nil {
		return
	}
	m := e.model
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()
	control, err := m.reload()
	if err != nil {
		control = ModelControl{Paused: true}
		log.Printf("国际化模型配置无效，已暂停模型调用")
	}
	m.control.Store(&control)
}

func (m *synchronousModel) allowed() bool {
	c := m.control.Load()
	return c != nil && c.Enabled && !c.Paused && time.Now().UnixNano() >= m.coolUntil.Load()
}

func (m *synchronousModel) status(out gin.H) {
	c := m.control.Load()
	out["modelEnabled"], out["modelPaused"] = c.Enabled, c.Paused
	out["modelBatches"], out["modelRejected"], out["modelFailures"] = len(m.slots), m.rejected.Load(), m.failed.Load()
	out["modelQueueNanos"], out["modelCallNanos"], out["modelSaveNanos"] = m.queueNanos.Load(), m.modelNanos.Load(), m.saveNanos.Load()
	out["modelConcurrency"], out["modelWaitingLimit"], out["modelStages"] = cap(m.semaphore), modelWaitingBatches, m.metrics.status()
	out["modelBatchSize"] = m.batchSize
	if diagnostics, ok := m.translator.(modelTransportDiagnostics); ok {
		out["modelTransport"] = diagnostics.ModelTransportDiagnostics()
	}
}

func usable(t Translation) bool { return t.Status == "READY" && strings.TrimSpace(t.TargetText) != "" }

func eligible(t Translation, exists bool) bool {
	if !exists {
		return true
	}
	return !t.Locked && t.TranslateSource != "MANUAL" && t.Status == "PENDING" &&
		!t.LeaseUntil.After(time.Now()) && !t.NextAttemptAt.After(time.Now()) && t.Attempts < 3
}

func (e *Engine) resolveMissing(ctx context.Context, want, found map[string]Translation) {
	if e.model == nil || !e.model.allowed() {
		return
	}
	// Sorting makes batches stable and groups all language pairs without relying
	// on Go map order. Equal texts share one identity across locations.
	keys := make([]string, 0, len(want))
	for key := range want {
		row, ok := found[key]
		if !usable(row) && eligible(row, ok) {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := want[keys[i]], want[keys[j]]
		return a.SourceLang+"\x00"+a.TargetLang+"\x00"+keys[i] < b.SourceLang+"\x00"+b.TargetLang+"\x00"+keys[j]
	})
	for start := 0; start < len(keys) && ctx.Err() == nil; {
		end := start + 1
		a := want[keys[start]]
		for end < len(keys) && end-start < e.model.batchSize {
			b := want[keys[end]]
			if a.SourceLang != b.SourceLang || a.TargetLang != b.TargetLang {
				break
			}
			end++
		}
		e.resolveBatch(ctx, keys[start:end], want, found)
		start = end
	}
}

func (e *Engine) resolveBatch(ctx context.Context, keys []string, want, found map[string]Translation) {
	m := e.model
	m.mu.Lock()
	waiting := make([]*translationFlight, 0, len(keys))
	created := make(map[string]*translationFlight)
	jobCtx, cancel := context.WithTimeout(e.ctx, TranslationBudget)
	if deadline, ok := ctx.Deadline(); ok {
		cancel()
		jobCtx, cancel = context.WithDeadline(e.ctx, deadline)
	}
	// Shared work owns cancellation through waiters; only the test observer is
	// inherited from its creator, never the creator's cancellation signal.
	if observe, ok := ctx.Value(modelObserverContextKey{}).(func(modelObservation)); ok && observe != nil {
		jobCtx = withModelObserver(jobCtx, observe)
	}
	job := &translationJob{ctx: jobCtx, cancel: cancel}
	for _, key := range keys {
		f := m.flights[key]
		if f == nil {
			f = &translationFlight{done: make(chan struct{}), job: job}
			m.flights[key] = f
			created[key] = f
		}
		f.job.waiters++
		waiting = append(waiting, f)
	}
	m.mu.Unlock()
	if len(created) == 0 {
		cancel()
	} else {
		select {
		case m.slots <- struct{}{}:
			e.lifeMu.Lock()
			if e.closed {
				e.lifeMu.Unlock()
				<-m.slots
				e.finishFlights(created, nil)
				cancel()
			} else {
				e.wg.Add(1)
				e.lifeMu.Unlock()
				go func() {
					defer e.wg.Done()
					defer cancel()
					defer func() { <-m.slots }()
					result := e.runModelBatch(job.ctx, created, want)
					e.finishFlights(created, result)
				}()
			}
		default:
			m.rejected.Add(1)
			e.finishFlights(created, nil)
			cancel()
		}
	}
	defer func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, f := range waiting {
			f.job.waiters--
			if f.job.waiters == 0 {
				f.job.cancel()
			}
		}
	}()
	for i, f := range waiting {
		select {
		case <-ctx.Done():
			return
		case <-f.done:
			if f.value.ID != 0 {
				found[keys[i]] = f.value
			}
		}
	}
}

func (e *Engine) finishFlights(flights map[string]*translationFlight, result map[string]Translation) {
	m := e.model
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, f := range flights {
		f.value = result[key]
		if m.flights[key] == f {
			delete(m.flights, key)
		}
		close(f.done)
	}
}

func (e *Engine) runModelBatch(ctx context.Context, flights map[string]*translationFlight, want map[string]Translation) map[string]Translation {
	m := e.model
	queuedAt := time.Now()
	select {
	case <-ctx.Done():
		m.recordStage(ctx, "queue", queuedAt, ctx.Err())
		return nil
	case m.semaphore <- struct{}{}:
	}
	defer func() { <-m.semaphore }()
	m.recordStage(ctx, "queue", queuedAt, ctx.Err())
	if !m.allowed() || ctx.Err() != nil {
		return nil
	}
	batch := make(map[string]Translation, len(flights))
	for key := range flights {
		batch[key] = want[key]
	}
	readAt := time.Now()
	readCtx, cancel := context.WithTimeout(ctx, translationReadBudget)
	latest, err := e.lookupDatabase(readCtx, batch)
	cancel()
	m.recordStage(ctx, "precheck", readAt, err)
	if err != nil {
		m.failed.Add(1)
		return nil
	}
	keys := make([]string, 0, len(batch))
	for key := range batch {
		row, exists := latest[key]
		if !usable(row) && eligible(row, exists) {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return latest
	}
	sort.Strings(keys)
	texts := make([]string, len(keys))
	for i, key := range keys {
		texts[i] = batch[key].SourceText
	}
	modelTexts, protectedItems, htmlMode, err := prepareSVGModelBatch(keys, batch, texts)
	if err != nil {
		// Input expansion and SVG protection are local scene failures, not an
		// outage of the shared model. Do not cool down other business scenes.
		m.failed.Add(1)
		log.Printf("国际化SVG工程文字保护失败")
		return latest
	}
	formatted, supportsFormat := m.translator.(FormattedTranslator)
	if htmlMode && !supportsFormat {
		// Capability rejection is local: no translator invocation, model-call
		// count, HTTP stage, persistence, or shared-service cooldown is warranted.
		m.failed.Add(1)
		log.Printf("国际化模型批次翻译失败；reason=capability")
		return latest
	}
	// Reserve time for commit/re-read. Every phase shares the original deadline.
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) <= translationSaveBudget+translationReadBudget {
		return latest
	}
	modelCtx, stop := context.WithDeadline(ctx, deadline.Add(-translationSaveBudget-translationReadBudget))
	// Refresh from the config file immediately before an actual model call too.
	e.refreshModelControl()
	if !m.allowed() {
		stop()
		return latest
	}
	callAt := time.Now()
	e.modelCalls.Add(1)
	source := batch[keys[0]]
	var translated []string
	if htmlMode {
		translated, err = formatted.TranslateFormatted(modelCtx, source.SourceLang, source.TargetLang, modelTexts, ProtectedHTMLFormat)
	} else {
		translated, err = m.translator.Translate(modelCtx, source.SourceLang, source.TargetLang, modelTexts)
	}
	// Capture this before stop marks an otherwise successful child cancelled.
	// This deadline reserves persistence time within one request's budget; its
	// expiry says nothing about model availability for later requests.
	modelContextErr := modelCtx.Err()
	stop()
	if err == nil && len(translated) != len(keys) {
		err = &modelClientError{reason: "invalid_output"}
	}
	if err == nil {
		translated, err = restoreSVGModelBatch(translated, protectedItems, htmlMode)
	}
	if err == nil {
		for _, text := range translated {
			if strings.TrimSpace(text) == "" || len(text) > 16384 {
				err = &modelClientError{reason: "invalid_output"}
				break
			}
		}
	}
	m.recordStage(ctx, "http", callAt, err)
	if err != nil {
		if !errors.Is(err, errSVGLabelProtection) && modelContextErr == nil && ctx.Err() == nil && jobHasWaiters(m, flights) {
			if cooldown := modelErrorCooldown(err); cooldown > 0 {
				until := time.Now().Add(cooldown).UnixNano()
				for old := m.coolUntil.Load(); until > old && !m.coolUntil.CompareAndSwap(old, until); old = m.coolUntil.Load() {
				}
			}
		}
		m.failed.Add(1)
		log.Printf("国际化模型批次翻译失败；reason=%s", modelErrorReason(err))
		return latest
	}
	saveAt := time.Now()
	saveCtx, stopSave := context.WithTimeout(ctx, translationSaveBudget)
	err = e.saveTranslations(saveCtx, keys, batch, latest, translated)
	stopSave()
	m.recordStage(ctx, "save", saveAt, err)
	if err != nil {
		m.failed.Add(1)
		log.Printf("国际化译文保存失败，重新查询当前有效译文")
	}
	// Never expose the uncommitted model result. A concurrent manual edit or
	// another writer may have won; only authoritative current READY rows are used.
	cacheSnapshot := e.translationCacheSnapshot()
	readAt = time.Now()
	readCtx, cancel = context.WithTimeout(ctx, translationReadBudget)
	current, readErr := e.lookupDatabase(readCtx, batch)
	cancel()
	m.recordStage(ctx, "reread", readAt, readErr)
	if readErr != nil {
		return latest
	}
	e.fillTranslationCache(ctx, cacheSnapshot, current, translationCacheBudget)
	return current
}

func jobHasWaiters(m *synchronousModel, flights map[string]*translationFlight) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, f := range flights {
		return f.job.waiters > 0
	}
	return false
}

func (e *Engine) saveTranslations(ctx context.Context, keys []string, want, previous map[string]Translation, texts []string) error {
	return e.translationConnection(ctx, func(connection *gorm.DB) error {
		return connection.Transaction(func(tx *gorm.DB) error {
			for i, key := range keys {
				if err := ctx.Err(); err != nil {
					return err
				}
				prior, exists := previous[key]
				now := time.Now().UTC()
				if !exists {
					row := want[key]
					row.ResourceCode, row.FieldCode = "", ""
					row.TargetText, row.Status, row.TranslateSource = texts[i], "READY", "AUTO"
					row.CreatedAt, row.UpdatedAt = now, now
					if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
						return err
					}
					continue
				}
				// Null legacy provenance is treated as automatic only for an eligible
				// PENDING row. MANUAL/locked/disabled/leased records are never replaced.
				// Eligibility uses parsed Go times. Comparing mixed-offset legacy
				// timestamps as SQLite text can incorrectly treat an expired lease
				// as future. Exact snapshot guards also reject an intervening claim.
				// Newly added nullable legacy columns scan into Go zero values. NULL
				// is equivalent only to that zero snapshot, never to a live claim.
				update := tx.Model(&Translation{}).
					Where("id = ? AND version = ? AND status = ? AND (locked = ? OR locked IS NULL) AND (translate_source = ? OR translate_source = '' OR translate_source IS NULL)", prior.ID, prior.Version, "PENDING", false, "AUTO")
				if prior.LeaseUntil.IsZero() {
					update = update.Where("(lease_until = ? OR lease_until IS NULL)", prior.LeaseUntil)
				} else {
					update = update.Where("lease_until = ?", prior.LeaseUntil)
				}
				if prior.NextAttemptAt.IsZero() {
					update = update.Where("(next_attempt_at = ? OR next_attempt_at IS NULL)", prior.NextAttemptAt)
				} else {
					update = update.Where("next_attempt_at = ?", prior.NextAttemptAt)
				}
				if prior.Attempts == 0 {
					update = update.Where("(attempts = ? OR attempts IS NULL)", prior.Attempts)
				} else {
					update = update.Where("attempts = ?", prior.Attempts)
				}
				err := update.Updates(map[string]any{"target_text": texts[i], "status": "READY", "translate_source": "AUTO", "version": gorm.Expr("version + 1"), "lease_until": time.Time{}, "updated_at": now}).Error
				if err != nil {
					return err
				}
			}
			return nil
		})
	})
}
