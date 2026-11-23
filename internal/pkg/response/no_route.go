package response

import (
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	baseerrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	basemiddleware "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"github.com/gin-gonic/gin"
)

// WriteNoRoute keeps the core.WriteResponse envelope used by all six services.
// In particular, it includes meta:null and does not add a success field.
func WriteNoRoute(c *gin.Context) {
	err := baseerrors.WithCode(code.ErrPageNotFound, "Page not found.")
	// 404 属于客户端请求问题（探针路径写错、网关路径不匹配等），按 WARN 记录，
	// 避免污染错误级告警；同时输出方法/路径，便于定位具体调用方。
	log.Warnf("route not found: method=%s path=%s ip=%s request_id=%s",
		noRouteMethod(c), noRoutePath(c), noRouteIP(c), noRouteRequestID(c))
	resolved, message := resolveError(c, err)
	writeErrorHeaders(c, resolved, resolved.HTTPStatus)
	c.JSON(resolved.HTTPStatus, &core.Response{
		Code: resolved.Code,
		Msg:  message,
	})
}

// noRouteMethod 提取请求方法
func noRouteMethod(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return c.Request.Method
}

// noRoutePath 提取请求路径
func noRoutePath(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	return c.Request.URL.Path
}

// noRouteIP 提取客户端 IP
func noRouteIP(c *gin.Context) string {
	if c == nil {
		return ""
	}
	return c.ClientIP()
}

// noRouteRequestID 提取链路请求 ID，便于与访问日志对齐
func noRouteRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if requestID := basemiddleware.GetRequestIDFromContext(c); requestID != "" {
		return requestID
	}
	if c.Request != nil {
		return basemiddleware.GetRequestIDFromHeaders(c)
	}
	return ""
}
