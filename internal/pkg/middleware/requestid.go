// Package middleware 提供通用 HTTP/Gin 中间件。
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// =============================================================================
// RequestID 中间件
// ----------------------------------------------------------------
// 设计要点：
//   1. 入口处读 X-Request-ID header；不存在则生成 12 位 hex 短 ID（基于 crypto/rand）；
//   2. 写入 gin.Context + c.Request.Context()，下游可通过 GetRequestID(ctx) 提取；
//   3. 写入响应 header X-Request-ID，便于前端日志关联；
//   4. 中间件日志自动带 request_id（通过 log_helper.go 配合）。
//   5. 不依赖任何三方追踪系统，零部署成本。
// =============================================================================

// HeaderRequestID 标准化的 Request ID HTTP header 名。
const HeaderRequestID = "X-Request-ID"

// requestIDKey 自定义 ctx key 类型，避免与其他包的 key 冲突。
type contextKey string

// RequestIDCtxKey context.Context 中 request_id 的 key。
const RequestIDCtxKey contextKey = "request_id"

// requestIDLength 生成 ID 的字节数（6 字节 → 12 位 hex）。
const requestIDLength = 6

// generateRequestID 生成一个新的 request_id（12 位 hex）。
func generateRequestID() string {
	b := make([]byte, requestIDLength)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 极少失败；失败时降级为空（调用方会跳过日志注入）
		return ""
	}
	return hex.EncodeToString(b)
}

// RequestIDMiddleware Gin 中间件：从 header 读取或生成 request_id，写入 ctx。
//
// 行为：
//   - 若请求已带 X-Request-ID header，沿用上游 ID（支持跨服务透传）；
//   - 否则生成新的 12 位 hex ID；
//   - 写入 gin.Context("request_id") 与 c.Request.Context()；
//   - 响应 header 回写 X-Request-ID。
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(HeaderRequestID)
		if rid == "" {
			rid = generateRequestID()
		}

		// 写入 gin.Context（便于 handler 用 c.GetString 读取）
		c.Set(string(RequestIDCtxKey), rid)

		// 写入 request ctx（便于 service 层 GetRequestID(ctx) 提取）
		ctx := SetRequestID(c.Request.Context(), rid)
		c.Request = c.Request.WithContext(ctx)

		// 响应 header 回写（便于客户端日志关联）
		c.Header(HeaderRequestID, rid)

		// 入口日志（Debug 级别，避免生产刷屏）
		log.Debugf("[请求入口] method=%s path=%s remote=%s request_id=%s",
			c.Request.Method, c.Request.URL.Path, c.ClientIP(), rid)

		c.Next()
	}
}

// GetRequestID 从 ctx 中提取 request_id，不存在则返回空字符串。
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(RequestIDCtxKey).(string); ok {
		return v
	}
	return ""
}

// SetRequestID 把 request_id 写入 ctx，返回新 ctx。
func SetRequestID(ctx context.Context, rid string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, RequestIDCtxKey, rid)
}
