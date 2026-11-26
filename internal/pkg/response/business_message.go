package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// FailWithMessageKey selects a fixed prompt while preserving FailWithMessage's
// HTTP 200, success=false, caller-supplied statusCode, and null data contract.
func FailWithMessageKey(c *gin.Context, statusCode int, key messages.Key) {
	lang := locale.FixedFromRequest(c.Request)
	message, ok := messages.Business(key, lang)
	if !ok {
		log.Errorf("unknown business message key: %q", key)
		message, _ = messages.Error(code.ErrUnknown, lang)
	}
	writeErrorHeaders(c, bizerr.Resolved{MessageLanguage: lang}, http.StatusOK)
	FailWithMessage(c, statusCode, message)
}

// FailWithErrorMessageKey chooses a fixed local prompt while preserving Fail's
// HTTP/statusCode/success/data contract and already rendered remote errors.
func FailWithErrorMessageKey(c *gin.Context, err error, key messages.Key) {
	failApiResult(c, err, &key)
}
