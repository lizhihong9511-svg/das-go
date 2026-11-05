package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"text/template"
	"time"
	"unicode/utf8"
)

const (
	modelClientBatchLimit    = modelMaxBatchSize
	modelClientTextLimit     = 16 << 10
	modelClientResponseLimit = 2 << 20
)

// Translator returns one result per input, in input order, or no results on error.
type Translator interface {
	Translate(context.Context, string, string, []string) ([]string, error)
}

type TranslationFormat string

const (
	PlainTextFormat     TranslationFormat = "text"
	ProtectedHTMLFormat TranslationFormat = "protected-html"
)

// FormattedTranslator explicitly accepts protected transport. The engine still
// owns strict restoration and validation of protected fragments.
type FormattedTranslator interface {
	TranslateFormatted(context.Context, string, string, []string, TranslationFormat) ([]string, error)
}

type ChatTranslator struct {
	endpoint       string
	name           string
	apiKey         string
	client         *http.Client
	generation     ModelGenerationOptions
	textPrompt     *template.Template
	htmlPrompt     *template.Template
	permits        chan struct{}
	inFlight       atomic.Int64
	waiting        atomic.Int64
	requests       atomic.Uint64
	failures       atomic.Uint64
	failureReasons [len(modelErrorReasons)]atomic.Uint64
}

// HTTPTranslator is a source-compatible name, not a second protocol.
type HTTPTranslator = ChatTranslator

// NewHTTPTranslator preserves callers of the prior constructor, using the
// explicit Hy sampling settings of the existing model acceptance corpus.
func NewHTTPTranslator(baseURL string, client *http.Client) (Translator, error) {
	options := DefaultModelClientOptions()
	options.URL = baseURL
	options.Generation.TopK = modelOptionPointer(20)
	options.Generation.MinP = modelOptionPointer(0.0)
	options.Generation.RepeatPenalty = modelOptionPointer(1.05)
	options.Generation.Seed = modelOptionPointer(int64(42))
	return NewModelTranslator(options, client)
}

func (t *ChatTranslator) Translate(ctx context.Context, sourceLang, targetLang string, texts []string) ([]string, error) {
	return t.TranslateFormatted(ctx, sourceLang, targetLang, texts, PlainTextFormat)
}

func (t *ChatTranslator) TranslateFormatted(ctx context.Context, sourceLang, targetLang string, texts []string, format TranslationFormat) ([]string, error) {
	if ctx == nil {
		return nil, modelLocalError("local_validation")
	}
	if err := ctx.Err(); err != nil {
		return nil, modelContextError(err)
	}
	if !translationNeeded(sourceLang, targetLang) {
		return nil, modelLocalError("capability")
	}
	if len(texts) == 0 || len(texts) > modelClientBatchLimit {
		return nil, modelLocalError("local_validation")
	}
	prompt := t.textPrompt
	switch format {
	case PlainTextFormat:
	case ProtectedHTMLFormat:
		prompt = t.htmlPrompt
	default:
		return nil, modelLocalError("capability")
	}
	// Validate and render the entire batch before sending any source text.
	prompts := make([]string, len(texts))
	for i, text := range texts {
		if strings.TrimSpace(text) == "" || len(text) > modelClientTextLimit || !utf8.ValidString(text) {
			return nil, modelLocalError("local_validation")
		}
		var rendered bytes.Buffer
		if err := prompt.Execute(&rendered, modelPromptValues{SourceText: text, SourceLanguage: modelLanguageName(sourceLang), TargetLanguage: modelLanguageName(targetLang)}); err != nil {
			return nil, modelLocalError("local_validation")
		}
		prompts[i] = rendered.String()
	}
	batchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]string, len(prompts))
	var next atomic.Int64
	var wg sync.WaitGroup
	var first sync.Once
	var firstError error
	for range min(len(prompts), cap(t.permits)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batchCtx.Err() == nil {
				i := int(next.Add(1) - 1)
				if i >= len(prompts) {
					return
				}
				text, err := t.translateOne(batchCtx, prompts[i])
				if err != nil {
					// Store the initiating error before canceling siblings.
					first.Do(func() { firstError = err; cancel() })
					return
				}
				results[i] = text
			}
		}()
	}
	wg.Wait()
	if firstError != nil {
		return nil, firstError
	}
	if err := ctx.Err(); err != nil {
		return nil, modelContextError(err)
	}
	return results, nil
}

type modelChatRequest struct {
	Model    string             `json:"model"`
	Messages []modelChatMessage `json:"messages"`
	Stream   bool               `json:"stream"`
	ModelGenerationOptions
}
type modelChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (t *ChatTranslator) translateOne(ctx context.Context, prompt string) (_ string, err error) {
	defer func() {
		if err != nil {
			t.failures.Add(1)
			reason := modelErrorReason(err)
			for i, name := range modelErrorReasons {
				if name == reason {
					t.failureReasons[i].Add(1)
					break
				}
			}
		}
	}()
	t.waiting.Add(1)
	select {
	case <-ctx.Done():
		t.waiting.Add(-1)
		return "", modelContextError(ctx.Err())
	case t.permits <- struct{}{}:
		t.waiting.Add(-1)
	}
	defer func() { <-t.permits }()
	if err := ctx.Err(); err != nil {
		return "", modelContextError(err)
	}
	t.inFlight.Add(1)
	defer t.inFlight.Add(-1)
	body, encodeErr := json.Marshal(modelChatRequest{Model: t.name,
		Messages: []modelChatMessage{{Role: "user", Content: prompt}}, ModelGenerationOptions: t.generation})
	if encodeErr != nil {
		return "", modelLocalError("local_validation")
	}
	req, requestErr := http.NewRequestWithContext(ctx, http.MethodPost, t.endpoint, bytes.NewReader(body))
	if requestErr != nil {
		return "", modelLocalError("local_validation")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if t.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
	}
	if err := ctx.Err(); err != nil {
		return "", modelContextError(err)
	}
	t.requests.Add(1)
	response, requestErr := t.client.Do(req)
	if requestErr != nil {
		if ctx.Err() != nil {
			return "", modelContextError(ctx.Err())
		}
		if errors.Is(requestErr, context.Canceled) || errors.Is(requestErr, context.DeadlineExceeded) {
			return "", modelContextError(requestErr)
		}
		return "", &modelClientError{reason: "network", cooldown: 30 * time.Second}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", modelHTTPError(response.StatusCode, response.Header.Get("Retry-After"), time.Now())
	}
	payload, readErr := io.ReadAll(io.LimitReader(response.Body, modelClientResponseLimit+1))
	if readErr != nil {
		if ctx.Err() != nil {
			return "", modelContextError(ctx.Err())
		}
		return "", &modelClientError{reason: "network", cooldown: 30 * time.Second}
	}
	if len(payload) > modelClientResponseLimit || !utf8.Valid(payload) {
		return "", modelLocalError("invalid_output")
	}
	var result struct {
		Error   json.RawMessage `json:"error"`
		Choices []struct {
			Index        int    `json:"index"`
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Role         string          `json:"role"`
				Content      *string         `json:"content"`
				Refusal      json.RawMessage `json:"refusal"`
				ToolCalls    json.RawMessage `json:"tool_calls"`
				FunctionCall json.RawMessage `json:"function_call"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(payload, &result) != nil || !modelEmptyJSON(result.Error) || len(result.Choices) != 1 {
		return "", modelLocalError("invalid_output")
	}
	choice := result.Choices[0]
	message := choice.Message
	if choice.Index != 0 || choice.FinishReason != "stop" || message.Role != "assistant" || message.Content == nil ||
		!modelEmptyJSON(message.Refusal) || !modelEmptyJSON(message.ToolCalls) || !modelEmptyJSON(message.FunctionCall) {
		return "", modelLocalError("invalid_output")
	}
	text := *message.Content
	if strings.TrimSpace(text) == "" || len(text) > modelClientTextLimit || !utf8.ValidString(text) {
		return "", modelLocalError("invalid_output")
	}
	return text, nil
}

func modelEmptyJSON(value json.RawMessage) bool {
	v := strings.TrimSpace(string(value))
	return v == "" || v == "null" || v == "[]" || v == `""`
}

// Failures cover attempted texts including canceled permit waits; requests
// counts actual HTTP client calls, not validation or queue attempts.
func (t *ChatTranslator) ModelTransportDiagnostics() map[string]any {
	reasons := make(map[string]uint64, len(modelErrorReasons))
	for i, name := range modelErrorReasons {
		reasons[name] = t.failureReasons[i].Load()
	}
	return map[string]any{"inFlight": t.inFlight.Load(), "waiting": t.waiting.Load(), "limit": cap(t.permits),
		"requests": t.requests.Load(), "failures": t.failures.Load(), "failuresByReason": reasons}
}
