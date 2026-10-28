package i18n

import (
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	defaultDisplayMaxResponseBytes = 2 << 20
	minDisplayMaxResponseBytes     = 1 << 20
	maxDisplayMaxResponseBytes     = 32 << 20
)

// displayResponseLimit is independent of the shared resolve protocol and model
// transport limits: a business response can contain large untranslated data.
func (e *Engine) displayResponseLimit() int {
	if e.displayMaxResponseBytes == 0 {
		return defaultDisplayMaxResponseBytes
	}
	return e.displayMaxResponseBytes
}

func reportDisplayFailure(c *gin.Context, err error) {
	var displayErr *DisplayError
	if errors.As(err, &displayErr) {
		// FullPath is the registered route pattern. Do not log request values,
		// source/translated text, or the wrapped error, which may contain them.
		log.Printf("i18n display rejected method=%s route=%s reason=%s", c.Request.Method, c.FullPath(), displayErr.Reason)
	}
}

// DisplayError is returned before a business response has been committed.
// Reason is a fixed diagnostic identifier; neither Error nor the public prompt
// includes original text, translated text, credentials or a technical cause.
type DisplayError struct {
	Reason string
	Cause  error
}

func (e *DisplayError) Error() string { return "i18n display unavailable: " + e.Reason }
func (e *DisplayError) Unwrap() error { return e.Cause }

func newDisplayError(reason string, cause error) error {
	return &DisplayError{Reason: reason, Cause: cause}
}

func validDisplayTranslation(row Translation) bool {
	return row.Status == "READY" && row.ID > 0 && row.Version > 0 &&
		strings.TrimSpace(row.TargetText) != "" && utf8.ValidString(row.TargetText) && len(row.TargetText) <= sharedMaxText
}

// collectDisplayLeaves distinguishes absent/empty data from an incompatible
// response shape so configured string fields cannot be silently skipped.
func collectDisplayLeaves(node any, path string, fn func(map[string]any, string, string) error) error {
	var walk func(any, []string) error
	walk = func(node any, parts []string) error {
		if node == nil || len(parts) == 0 {
			return nil
		}
		object, ok := node.(map[string]any)
		if !ok {
			return newDisplayError("FIELD_SHAPE_INVALID", nil)
		}
		part := parts[0]
		array := strings.HasSuffix(part, "[*]")
		name := strings.TrimSuffix(part, "[*]")
		value, exists := object[name]
		if !exists || value == nil {
			return nil
		}
		if array {
			items, ok := value.([]any)
			if !ok {
				return newDisplayError("FIELD_SHAPE_INVALID", nil)
			}
			for _, item := range items {
				if err := walk(item, parts[1:]); err != nil {
					return err
				}
			}
			return nil
		}
		if len(parts) == 1 {
			text, ok := value.(string)
			if !ok {
				// Numeric/boolean leaves are business values, not text to translate.
				// Preserve the existing response contract even in a mixed collection.
				return nil
			}
			return fn(object, name, text)
		}
		return walk(value, parts[1:])
	}
	return walk(node, strings.Split(path, "."))
}
