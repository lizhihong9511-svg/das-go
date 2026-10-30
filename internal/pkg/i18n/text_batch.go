package i18n

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

const (
	TextBatchMaxItems       = 200
	TextBatchMaxItemIDBytes = 128
	TextBatchMaxTextBytes   = 16 << 10
)

var (
	ErrTextBatchInvalid     = errors.New("invalid text translation batch")
	ErrTextBatchUnavailable = errors.New("text translation batch unavailable")
)

type TextBatchRequest struct {
	SceneCode string          `json:"sceneCode"`
	Items     []TextBatchItem `json:"items"`
}

type TextBatchItem struct {
	ItemID string `json:"itemId"`
	Text   string `json:"text"`
}

// UsedIDs are returned solely for confirmation after the complete response was
// written successfully. Resolving or serializing this result never records use.
type TextBatchResult struct {
	Items   []TextBatchItem `json:"items"`
	UsedIDs []uint64        `json:"-"`
}

func validateTextBatch(request TextBatchRequest) (textScene, error) {
	scene, ok := registeredTextScene(request.SceneCode)
	if !ok {
		return textScene{}, fmt.Errorf("%w: unknown scene", ErrTextBatchInvalid)
	}
	if len(request.Items) == 0 || len(request.Items) > TextBatchMaxItems {
		return textScene{}, fmt.Errorf("%w: item count", ErrTextBatchInvalid)
	}
	seen := make(map[string]struct{}, len(request.Items))
	for _, item := range request.Items {
		if strings.TrimSpace(item.ItemID) == "" || !utf8.ValidString(item.ItemID) || len(item.ItemID) > TextBatchMaxItemIDBytes {
			return textScene{}, fmt.Errorf("%w: item identifier", ErrTextBatchInvalid)
		}
		if _, exists := seen[item.ItemID]; exists {
			return textScene{}, fmt.Errorf("%w: repeated item identifier", ErrTextBatchInvalid)
		}
		seen[item.ItemID] = struct{}{}
		if !utf8.ValidString(item.Text) || len(item.Text) > TextBatchMaxTextBytes {
			return textScene{}, fmt.Errorf("%w: source text", ErrTextBatchInvalid)
		}
	}
	return scene, nil
}

func textBatchUnavailable(reason string, cause error) error {
	return newDisplayError(reason, errors.Join(ErrTextBatchUnavailable, cause))
}

// textBatchEngine reads lifecycle state without holding a mutex during model or
// database work. Engine cancellation also stops work already in progress.
func (f *Foundation) textBatchEngine() (*Engine, bool) {
	if f == nil {
		return nil, false
	}
	f.lifeMu.Lock()
	engine, display, closed := f.engine, f.display, f.closed
	f.lifeMu.Unlock()
	if closed || engine == nil || engine.db == nil {
		return nil, false
	}
	engine.lifeMu.Lock()
	closed = engine.closed
	engine.lifeMu.Unlock()
	if closed {
		return nil, false
	}
	return engine, display
}

// ResolveTextBatch adapts explicitly submitted display text to the same store,
// cache and synchronous model used by approved JSON response fields. Scenes are
// separate from JSON route rules; callers cannot choose a translation identity.
func (f *Foundation) ResolveTextBatch(parent context.Context, request TextBatchRequest, lang string, raw bool) (TextBatchResult, error) {
	scene, err := validateTextBatch(request)
	if err != nil {
		return TextBatchResult{}, err
	}
	if parent == nil || (lang != locale.Chinese && lang != locale.English) {
		return TextBatchResult{}, fmt.Errorf("%w: request context or language", ErrTextBatchInvalid)
	}
	engine, display := f.textBatchEngine()
	if engine == nil {
		return TextBatchResult{}, textBatchUnavailable("FOUNDATION_UNAVAILABLE", nil)
	}
	if err := parent.Err(); err != nil {
		return TextBatchResult{}, textBatchUnavailable("REQUEST_CANCELLED", err)
	}
	result := TextBatchResult{Items: append([]TextBatchItem(nil), request.Items...)}
	sourceLang := effectiveSourceLanguage(engine.defaultSourceLang, scene.sourceLang)
	if raw || !display || !translationNeeded(sourceLang, lang) {
		return result, nil
	}

	ctx, cancel := context.WithTimeout(parent, TranslationBudget)
	defer cancel()
	stopEngineCancellation := context.AfterFunc(engine.ctx, cancel)
	defer stopEngineCancellation()
	if err := engine.ctx.Err(); err != nil {
		return TextBatchResult{}, textBatchUnavailable("FOUNDATION_UNAVAILABLE", err)
	}
	want := make(map[string]Translation)
	identities := make([]string, len(request.Items))
	for index, item := range request.Items {
		if skipTextBatchTranslation(item.Text) {
			continue
		}
		source := strings.TrimSpace(item.Text)
		row := Translation{
			ResourceCode: scene.resourceCode, FieldCode: scene.fieldCode, SourceLang: sourceLang, SceneCode: request.SceneCode,
			SourceText: source, SourceHash: hash(source), TargetLang: lang,
			TranslateSource: "AUTO", Status: "PENDING", Version: 1,
		}
		key := identity(row)
		identities[index], want[key] = key, row
	}
	if len(want) == 0 {
		return result, nil
	}
	found, err := engine.resolveTranslations(ctx, want)
	if err != nil {
		return TextBatchResult{}, textBatchUnavailable("STORE_UNAVAILABLE", err)
	}
	if err := ctx.Err(); err != nil {
		return TextBatchResult{}, textBatchUnavailable("REQUEST_CANCELLED", err)
	}
	for key, source := range want {
		if found[key].Status == "DISABLED" {
			continue
		}
		if !validDisplayTranslation(found[key]) {
			return TextBatchResult{}, textBatchUnavailable("NOT_READY", nil)
		}
		if svgLabelTranslation(source) && !validSVGLabelInvariants(source.SourceText, found[key].TargetText) {
			return TextBatchResult{}, textBatchUnavailable("SVG_PROTECTION_FAILED", nil)
		}
	}
	used := make(map[uint64]struct{}, len(want))
	for index, key := range identities {
		if key == "" {
			continue
		}
		row := found[key]
		if row.Status == "DISABLED" {
			continue
		}
		result.Items[index].Text = row.TargetText
		if _, exists := used[row.ID]; !exists {
			result.UsedIDs = append(result.UsedIDs, row.ID)
			used[row.ID] = struct{}{}
		}
	}
	return result, nil
}

// RecordTextBatchUsage confirms a successful complete response, not a lookup or
// a browser paint. It only queues the existing bounded, asynchronous usage path.
func (f *Foundation) RecordTextBatchUsage(ids []uint64) {
	if len(ids) == 0 {
		return
	}
	engine, _ := f.textBatchEngine()
	if engine != nil {
		engine.recordUsage(ids, time.Now().UTC())
	}
}
