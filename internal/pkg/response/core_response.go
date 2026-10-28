package response

import (
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	baseerrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// WriteCoreResponse is an opt-in adapter for selected legacy core call sites.
// It preserves code/msg/data/meta, options and success text; success is never
// added. In particular core's unregistered 9999 remains HTTP 500/code 1.
func WriteCoreResponse(c *gin.Context, err error, data interface{}, opts ...core.Option) {
	resp := &core.Response{Code: 200, Msg: "ok"}
	for _, option := range opts {
		option(resp)
	}
	if err == nil {
		resp.Data = data
		if err := i18n.WriteJSON(c, http.StatusOK, resp); err != nil && !c.Writer.Written() {
			// A fresh CORE envelope preserves the legacy wire shape and never
			// exposes successful data or metadata after translation failure.
			c.JSON(http.StatusOK, core.Response{Code: code.ErrTranslationUnavailable, Msg: translationFailureMessage(c)})
		}
		return
	}
	log.Errorf("%#+v", err)
	resolved := bizerr.Resolve(err)
	if resolved.Owner == "" && resolved.ResponsePolicy == nil && resolved.Remote == nil {
		// Unmigrated core paths used only the top-level ParseCoder result;
		// importing YFK's 9999 or wrapped-code behavior would change them.
		coder := baseerrors.ParseCoder(err)
		resolved = bizerr.Resolved{Code: coder.Code(), HTTPStatus: coder.HTTPStatus(), Message: coder.String()}
	}
	resolved, message := localizeResolved(c, resolved)
	status := resolved.HTTPStatus
	if policy := resolved.ResponsePolicy; policy != nil {
		status = policy.HTTPStatus
	}
	resp.Code, resp.Msg = resolved.Code, message
	writeErrorHeaders(c, resolved, status)
	c.JSON(status, resp)
}
