package locale

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/language"
)

// HeaderFixedLanguage carries an internal request's fixed-message preference.
// It does not request translation of response data or describe the language of
// a returned error. The latter remains X-DAS-Error-Language.
const HeaderFixedLanguage = "X-DAS-Fixed-Language"

type fixedLanguageState struct {
	languages       map[string]bool
	ordered         []string
	defaultLanguage string
}

var fixedLanguages atomic.Pointer[fixedLanguageState]

var builtInFixedLanguages = &fixedLanguageState{
	languages:       map[string]bool{Chinese: true, English: true},
	ordered:         []string{English, Chinese},
	defaultLanguage: Chinese,
}

// InstallFixedLanguages installs the complete, validated resource languages at
// startup. No files are read here. Repeating the same installation is safe;
// changing it requires restarting the process, never an in-flight hot reload.
func InstallFixedLanguages(languages []string, defaultLang string) error {
	next := &fixedLanguageState{languages: make(map[string]bool, len(languages))}
	for _, raw := range languages {
		lang, err := fixedLanguageTag(raw)
		if err != nil {
			return err
		}
		if next.languages[lang] {
			return fmt.Errorf("duplicate fixed-message language %s", lang)
		}
		next.languages[lang] = true
		next.ordered = append(next.ordered, lang)
	}
	if defaultLang == "" {
		defaultLang = Chinese
	}
	lang, err := fixedLanguageTag(defaultLang)
	if err != nil {
		return err
	}
	if !next.languages[lang] {
		return fmt.Errorf("missing %s fixed-message resources", lang)
	}
	next.defaultLanguage = lang
	slices.Sort(next.ordered)
	if fixedLanguages.CompareAndSwap(nil, next) {
		return nil
	}
	current := fixedLanguages.Load()
	if current.defaultLanguage == next.defaultLanguage && slices.Equal(current.ordered, next.ordered) {
		return nil
	}
	return fmt.Errorf("fixed-message languages are already initialized; changing them requires a restart")
}

func fixedLanguageTag(raw string) (string, error) {
	if raw == "" || strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, ",;_") {
		return "", fmt.Errorf("invalid fixed-message language %q", raw)
	}
	tag, err := language.Parse(raw)
	base, _, _ := tag.Raw()
	if err != nil || base.String() == "und" {
		return "", fmt.Errorf("invalid fixed-message language %q", raw)
	}
	return tag.String(), nil
}

func currentFixedLanguages() *fixedLanguageState {
	if current := fixedLanguages.Load(); current != nil {
		return current
	}
	return builtInFixedLanguages
}

func (state *fixedLanguageState) supported(raw string) (string, bool) {
	tag, err := language.Parse(strings.TrimSpace(raw))
	base, _, _ := tag.Raw()
	if err != nil || base.String() == "und" {
		return "", false
	}
	lang := tag.String()
	if state.languages[lang] {
		return lang, true
	}
	// Preserve the old request aliases for Chinese and English. Other loaded
	// languages match exactly: fr-FR is not silently treated as fr.
	if alias, ok := supported(raw); ok && state.languages[alias] {
		return alias, true
	}
	return "", false
}

// FixedNegotiate chooses only installed fixed-message languages. Normal client
// preference is lang, then Accept-Language, then the configured default. The
// dedicated internal header preserves this preference across raw service calls.
func FixedNegotiate(header http.Header) string {
	state := currentFixedLanguages()
	for _, name := range []string{HeaderFixedLanguage, HeaderLanguage} {
		if lang, ok := state.supported(header.Get(name)); ok {
			return lang
		}
	}
	tags, _, err := language.ParseAcceptLanguage(header.Get("Accept-Language"))
	if err == nil {
		for _, tag := range tags {
			if lang, ok := state.supported(tag.String()); ok {
				return lang
			}
		}
	}
	return state.defaultLanguage
}

// WithFixedLanguage does not change the data-translation language in context.
func WithFixedLanguage(ctx context.Context, lang string) context.Context {
	state := currentFixedLanguages()
	value, ok := state.supported(lang)
	if !ok {
		value = state.defaultLanguage
	}
	return context.WithValue(RequestContext(ctx), fixedLanguageKey, value)
}

func FixedFromContext(ctx context.Context) string {
	if c, ok := ctx.(*gin.Context); ok && c.Request != nil {
		return FixedFromRequest(c.Request)
	}
	ctx = RequestContext(ctx)
	if value, ok := ctx.Value(fixedLanguageKey).(string); ok {
		return value
	}
	// Existing internal callers set only WithLanguage. Preserve their explicit
	// Chinese/English preference rather than overriding it with a new default.
	if value, ok := ctx.Value(languageKey).(string); ok {
		if lang, found := currentFixedLanguages().supported(value); found {
			return lang
		}
	}
	return currentFixedLanguages().defaultLanguage
}

func FixedFromRequest(req *http.Request) string {
	if req == nil {
		return currentFixedLanguages().defaultLanguage
	}
	ctx := RequestContext(req.Context())
	if value, ok := ctx.Value(fixedLanguageKey).(string); ok {
		return value
	}
	if value, ok := ctx.Value(languageKey).(string); ok {
		if lang, found := currentFixedLanguages().supported(value); found {
			return lang
		}
	}
	return FixedNegotiate(req.Header)
}
