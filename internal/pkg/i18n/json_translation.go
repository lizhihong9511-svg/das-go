package i18n

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

const (
	jsonTranslationRoute      = "/json/translate"
	JSONTranslationPath       = SharedPrefix + jsonTranslationRoute
	JSONTranslationMaxBody    = 2 << 20
	jsonTranslationMaxDepth   = 64
	jsonTranslationMaxNodes   = 65536
	responseMessageContextKey = "das.i18n.response-message"
	responseMessageBudget     = 3 * time.Second
	responseMessageIDPrefix   = "[DAS_ID_"
)

var responseMessageID = regexp.MustCompile(`\[[A-Za-z0-9][A-Za-z0-9_.:@%/-]*\]`)

type responseMessageTranslator interface {
	resolveResponseMessage(context.Context, string) (string, error)
}

// TranslateResponseMessage resolves only the Chinese text of a legacy business
// prompt for an English request. Translation failures keep the original prompt.
func TranslateResponseMessage(c *gin.Context, message string) (string, bool) {
	bound, _ := c.Get(responseMessageContextKey)
	translator, ok := bound.(responseMessageTranslator)
	if !ok || len(message) > sharedMaxText || !hasChinese(message) {
		return message, false
	}
	c.Writer.Header().Add("Vary", "Accept-Language, "+locale.HeaderLanguage)
	if locale.FromRequest(c.Request) != locale.English || strings.Contains(message, responseMessageIDPrefix) {
		return message, false
	}
	// Replace IDs with stable markers so messages differing only by device ID
	// share a translation cache entry and send no device ID to the model.
	var replacements []string
	masked := responseMessageID.ReplaceAllStringFunc(message, func(id string) string {
		marker := responseMessageIDPrefix + strconv.Itoa(len(replacements)/2+1) + "]"
		replacements = append(replacements, marker, id)
		return marker
	})
	ctx, cancel := context.WithTimeout(c.Request.Context(), responseMessageBudget)
	defer cancel()
	translated, err := translator.resolveResponseMessage(ctx, masked)
	if err != nil || translated == masked || strings.TrimSpace(translated) == "" || len(translated) > sharedMaxText {
		return message, false
	}
	for index := 0; index < len(replacements); index += 2 {
		if strings.Count(translated, replacements[index]) != 1 {
			return message, false
		}
	}
	if len(replacements) > 0 {
		translated = strings.NewReplacer(replacements...).Replace(translated)
	}
	if strings.Contains(translated, responseMessageIDPrefix) {
		return message, false
	}
	return translated, true
}

func (e *Engine) resolveResponseMessage(ctx context.Context, message string) (string, error) {
	encoded, err := json.Marshal(message)
	if err != nil {
		return "", err
	}
	result, err := e.ResolveJSON(ctx, encoded, locale.Chinese, locale.English)
	if err != nil {
		return "", err
	}
	var translated string
	err = json.Unmarshal(result.Body, &translated)
	return translated, err
}

type jsonTextSpan struct {
	start, end int
	text, key  string
}

type jsonTranslationDocument struct {
	body  []byte
	spans []jsonTextSpan
	want  map[string]Translation
}

// JSONTranslationResult is fully prepared before any response is committed.
// Usage records delivery to the calling service, not a frontend paint.
type JSONTranslationResult struct {
	Body    []byte
	UsedIDs []uint64
}

// XML/markup strings are opaque payloads, not embedded documents to translate.
func jsonOpaqueText(text string) bool {
	return strings.HasPrefix(text, "<?xml") || (strings.HasPrefix(text, "<") && strings.HasSuffix(text, ">"))
}

// Keep byte spans rather than reserializing a map. This preserves object keys,
// ordering, numeric lexemes (including integers beyond 2^53), and empty arrays.
func parseTranslationJSON(ctx context.Context, body []byte, source, target string, limits JSONTranslationLimits) (*jsonTranslationDocument, error) {
	if len(body) > limits.MaxRequestBytes {
		return nil, sharedError(413, "REQUEST_TOO_LARGE")
	}
	if !utf8.Valid(body) || !json.Valid(body) {
		return nil, sharedError(400, "INVALID_JSON")
	}
	doc := &jsonTranslationDocument{body: body, want: make(map[string]Translation)}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	visited := 0
	var walk func(int) error
	walk = func(depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		visited++
		if depth > jsonTranslationMaxDepth || visited > limits.MaxNodes {
			return sharedError(413, "JSON_TRAVERSAL_LIMIT")
		}
		before := int(decoder.InputOffset())
		token, err := decoder.Token()
		if err != nil {
			return sharedError(400, "INVALID_JSON")
		}
		switch value := token.(type) {
		case json.Delim:
			for decoder.More() {
				if value == '{' {
					// Consume keys without ever submitting them for translation.
					if _, err := decoder.Token(); err != nil {
						return sharedError(400, "INVALID_JSON")
					}
				}
				if err := walk(depth + 1); err != nil {
					return err
				}
			}
			if _, err := decoder.Token(); err != nil {
				return sharedError(400, "INVALID_JSON")
			}
		case string:
			text := strings.TrimSpace(value)
			if source == target || text == "" || jsonOpaqueText(text) {
				return nil
			}
			if len(text) > sharedMaxText {
				return sharedError(413, "TEXT_TOO_LARGE")
			}
			row := Translation{SourceLang: source, TargetLang: target, SourceText: text, SourceHash: hash(text), TranslateSource: "AUTO", Status: "PENDING", Version: 1}
			key := identity(row)
			doc.want[key] = row
			if len(doc.want) > sharedMaxItems {
				return sharedError(413, "TOO_MANY_TEXTS")
			}
			end := int(decoder.InputOffset())
			start := before + bytes.IndexByte(body[before:end], '"')
			doc.spans = append(doc.spans, jsonTextSpan{start: start, end: end, text: value, key: key})
		}
		return nil
	}
	if err := walk(0); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, sharedError(400, "INVALID_JSON")
	}
	return doc, nil
}

func (d *jsonTranslationDocument) render(ctx context.Context, found map[string]Translation, limit int) (JSONTranslationResult, error) {
	if err := ctx.Err(); err != nil {
		return JSONTranslationResult{}, err
	}
	out := bytes.NewBuffer(make([]byte, 0, min(len(d.body), limit)))
	result := JSONTranslationResult{}
	used := make(map[uint64]bool)
	position := 0
	appendBytes := func(value []byte) bool {
		if len(value) > limit-out.Len() {
			return false
		}
		out.Write(value)
		return true
	}
	for _, span := range d.spans {
		if err := ctx.Err(); err != nil {
			return JSONTranslationResult{}, err
		}
		row := found[span.key]
		if row.Status == "DISABLED" {
			continue
		}
		if !validDisplayTranslation(row) {
			return JSONTranslationResult{}, sharedError(503, "TRANSLATION_NOT_READY")
		}
		source := strings.TrimSpace(span.text)
		left := len(span.text) - len(strings.TrimLeftFunc(span.text, unicode.IsSpace))
		text := span.text[:left] + row.TargetText + span.text[left+len(source):]
		encoded, err := json.Marshal(text)
		if err != nil {
			return JSONTranslationResult{}, sharedError(503, "INVALID_TRANSLATION")
		}
		if !appendBytes(d.body[position:span.start]) || !appendBytes(encoded) {
			return JSONTranslationResult{}, sharedError(413, "RESPONSE_TOO_LARGE")
		}
		position = span.end
		if !used[row.ID] {
			result.UsedIDs = append(result.UsedIDs, row.ID)
			used[row.ID] = true
		}
	}
	if !appendBytes(d.body[position:]) {
		return JSONTranslationResult{}, sharedError(413, "RESPONSE_TOO_LARGE")
	}
	result.Body = out.Bytes()
	return result, nil
}

// ResolveJSON translates every nonempty, non-XML string value, including IDs.
// It is independent of route catalogs, response display flags and raw headers.
// Source language belongs to this request, not the provider's business database.
func (e *Engine) ResolveJSON(parent context.Context, body []byte, source, target string) (JSONTranslationResult, error) {
	if parent == nil || !supportedSourceLanguage(source) || !supportedSourceLanguage(target) {
		return JSONTranslationResult{}, sharedError(400, "INVALID_LANGUAGE")
	}
	ctx, cancel := context.WithTimeout(parent, TranslationBudget)
	defer cancel()
	stop := context.AfterFunc(e.ctx, cancel)
	defer stop()
	if e.ctx.Err() != nil {
		return JSONTranslationResult{}, sharedError(503, "UNAVAILABLE")
	}
	doc, err := parseTranslationJSON(ctx, body, source, target, e.jsonTranslationLimits)
	if err != nil {
		return JSONTranslationResult{}, err
	}
	found, err := e.resolveTranslations(ctx, doc.want)
	if err != nil {
		return JSONTranslationResult{}, err
	}
	return doc.render(ctx, found, e.displayResponseLimit())
}
