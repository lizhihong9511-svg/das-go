// Package locale carries presentation preferences on an individual request.
// Language and raw mode are not authentication or authorization signals.
package locale

import (
	"context"
	"net/http"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/auth"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/language"
)

const (
	Chinese            = "zh-CN"
	English            = "en"
	HeaderLanguage     = "lang"
	HeaderResponseMode = "X-DAS-Response-Mode"
)

type contextKey uint8

const (
	languageKey contextKey = iota
	serviceKey
	rawKey
	fixedLanguageKey
)

func supported(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" || value == "*" {
		return "", false
	}
	tag, err := language.Parse(value)
	if err != nil {
		return "", false
	}
	// Raw prevents "und"/wildcards from becoming inferred English.
	base, _, _ := tag.Raw()
	switch base.String() {
	case "zh":
		return Chinese, true
	case "en":
		return English, true
	default:
		return "", false
	}
}

// Negotiate preserves the existing frontend's explicit lang selection.
func Negotiate(header http.Header) string {
	if lang, ok := supported(header.Get(HeaderLanguage)); ok {
		return lang
	}
	tags, _, err := language.ParseAcceptLanguage(header.Get("Accept-Language"))
	if err == nil {
		for _, tag := range tags {
			if lang, ok := supported(tag.String()); ok {
				return lang
			}
		}
	}
	return Chinese
}

// RequestContext unwraps Gin even when ContextWithFallback is disabled.
func RequestContext(ctx context.Context) context.Context {
	if c, ok := ctx.(*gin.Context); ok && c.Request != nil {
		return c.Request.Context()
	}
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func WithLanguage(ctx context.Context, lang string) context.Context {
	value, ok := supported(lang)
	if !ok {
		value = Chinese
	}
	return context.WithValue(RequestContext(ctx), languageKey, value)
}

func FromContext(ctx context.Context) string {
	if value, ok := RequestContext(ctx).Value(languageKey).(string); ok {
		return value
	}
	return Chinese
}

func FromRequest(req *http.Request) string {
	if req == nil {
		return Chinese
	}
	if value, ok := RequestContext(req.Context()).Value(languageKey).(string); ok {
		return value
	}
	return Negotiate(req.Header)
}

func Service(ctx context.Context) string {
	value, _ := RequestContext(ctx).Value(serviceKey).(string)
	return value
}

func IsRaw(ctx context.Context) bool {
	value, _ := RequestContext(ctx).Value(rawKey).(bool)
	return value
}

func Middleware(service string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := WithLanguage(c.Request.Context(), Negotiate(c.Request.Header))
		ctx = WithFixedLanguage(ctx, FixedNegotiate(c.Request.Header))
		ctx = context.WithValue(ctx, serviceKey, service)
		ctx = context.WithValue(ctx, rawKey, strings.EqualFold(strings.TrimSpace(c.GetHeader(HeaderResponseMode)), "raw"))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// PrepareInternalRequest forwards the caller’s language preferences and the service token.
// Unwrapping a Gin context preserves cancellation and deadlines.
func PrepareInternalRequest(req *http.Request) {
	ctx := RequestContext(req.Context())
	lang, ok := ctx.Value(languageKey).(string)
	if !ok {
		lang = Negotiate(req.Header)
	}
	fixedLang, hasFixed := ctx.Value(fixedLanguageKey).(string)
	if !hasFixed {
		if _, hasDataLanguage := ctx.Value(languageKey).(string); hasDataLanguage {
			fixedLang = FixedFromContext(ctx)
		} else {
			fixedLang = FixedNegotiate(req.Header)
		}
	}
	*req = *req.WithContext(WithFixedLanguage(WithLanguage(ctx, lang), fixedLang))
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set(HeaderLanguage, lang)
	req.Header.Set("Accept-Language", lang)
	req.Header.Set(HeaderFixedLanguage, fixedLang)
	req.Header.Set(HeaderResponseMode, "raw")
	auth.ApplyServiceToken(req)
}
