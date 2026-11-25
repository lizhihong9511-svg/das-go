package i18n

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

const HeaderJSONSourceLanguage = "X-I18n-Source-Lang"

// Bound to SharedServer's socket-peer CIDR protection; arbitrary caller projects
// need no DAS service catalog. These headers do not authenticate caller identity.
func (s *SharedServer) translateJSON(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Vary", "lang, "+HeaderJSONSourceLanguage)
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeSharedError(c, sharedError(415, "JSON_CONTENT_TYPE_REQUIRED"))
		return
	}
	target := strings.TrimSpace(c.GetHeader(locale.HeaderLanguage))
	source := strings.TrimSpace(c.GetHeader(HeaderJSONSourceLanguage))
	if source == "" {
		source = locale.Chinese
	}
	if !supportedSourceLanguage(source) || !supportedSourceLanguage(target) {
		writeSharedError(c, sharedError(400, "INVALID_LANGUAGE"))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, int64(s.resolver.engine.jsonTranslationLimits.MaxRequestBytes)))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeSharedError(c, sharedError(413, "REQUEST_TOO_LARGE"))
		} else {
			writeSharedError(c, sharedError(400, "INVALID_JSON"))
		}
		return
	}
	result, err := s.resolver.engine.ResolveJSON(c.Request.Context(), body, source, target)
	if err != nil {
		writeSharedError(c, err)
		return
	}
	if c.Request.Context().Err() != nil {
		return
	}
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Status(http.StatusOK)
	written, err := c.Writer.Write(result.Body)
	if err == nil && written == len(result.Body) && c.Writer.Status() == http.StatusOK && c.Request.Context().Err() == nil {
		s.resolver.engine.recordUsage(result.UsedIDs, time.Now().UTC())
	}
}
