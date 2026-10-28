package response

import (
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	baseerrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// WriteNoRoute keeps the core.WriteResponse envelope used by all six services.
// In particular, it includes meta:null and does not add a success field.
func WriteNoRoute(c *gin.Context) {
	err := baseerrors.WithCode(code.ErrPageNotFound, "Page not found.")
	log.Errorf("%#+v", err)
	resolved, message := resolveError(c, err)
	writeErrorHeaders(c, resolved, resolved.HTTPStatus)
	c.JSON(resolved.HTTPStatus, &core.Response{
		Code: resolved.Code,
		Msg:  message,
	})
}
