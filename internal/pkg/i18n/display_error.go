package i18n

import (
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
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
func collectDisplayLeaves(walker *fieldpath.Walker, node any, path string, fn func(fieldpath.Reference, string) error) error {
	parsed, err := fieldpath.Parse(path)
	if err != nil {
		return newDisplayError("INVALID_FIELD_PATH", err)
	}
	err = walker.Walk(node, parsed, fn)
	if errors.Is(err, fieldpath.ErrShape) {
		return newDisplayError("FIELD_SHAPE_INVALID", err)
	}
	if errors.Is(err, fieldpath.ErrVisitLimit) {
		return newDisplayError("TRAVERSAL_LIMIT", err)
	}
	return err
}
