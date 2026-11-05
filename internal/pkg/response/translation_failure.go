package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"github.com/gin-gonic/gin"
)

// Translation errors are generated before writing starts. Use a fresh failure
// envelope so successful data, pagination, and local error options cannot leak.
// Do not call a successful response writer here: it would translate recursively.
func translationFailureMessage(c *gin.Context) string {
	resolved, message := resolveError(c, bizerr.New(code.ErrTranslationUnavailable))
	writeErrorHeaders(c, resolved, http.StatusOK)
	return message
}

func writeAPITranslationUnavailable(c *gin.Context) {
	if c.Writer.Written() {
		return
	}
	c.JSON(http.StatusOK, ApiResult{StatusCode: code.ErrTranslationUnavailable, Message: translationFailureMessage(c)})
}

func writeDASTranslationUnavailable(c *gin.Context) {
	if c.Writer.Written() {
		return
	}
	c.JSON(http.StatusOK, DasResponse{Code: code.ErrTranslationUnavailable, Msg: translationFailureMessage(c)})
}

func writeYFKTranslationUnavailable(c *gin.Context) {
	if c.Writer.Written() {
		return
	}
	c.JSON(http.StatusOK, YfkResponse{Code: code.ErrTranslationUnavailable, Msg: translationFailureMessage(c)})
}
