package middleware

import (
	"context"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// =============================================================================
// log_helper.go
// ----------------------------------------------------------------
// 提供带 ctx 的日志包装，自动从 ctx 提取 request_id 并拼到日志前缀。
//
// 设计要点：
//   1. 与现有 log.Infof/Errorf/Debugf/Warnf 完全并存，不冲突；
//   2. ctx 无 request_id 时行为等价于原 log.Infof，不报错；
//   3. 不修改业务代码：在已有 ctx 形参的方法里把 log.Infof 改为 InfofCtx 即可；
//   4. 没有 ctx 的位置（如 controller 启动期、panic 路径）保留原 log.* 调用。
// =============================================================================

// ctxLogPrefix 返回 "[request_id=xxx] " 前缀，无 ID 时返回空串。
func ctxLogPrefix(ctx context.Context) string {
	if rid := GetRequestID(ctx); rid != "" {
		return "[request_id=" + rid + "] "
	}
	return ""
}

// InfofCtx 带 ctx 的 Info 级别日志，自动注入 request_id。
func InfofCtx(ctx context.Context, format string, args ...interface{}) {
	log.Infof(ctxLogPrefix(ctx)+format, args...)
}

// ErrorfCtx 带 ctx 的 Error 级别日志，自动注入 request_id。
func ErrorfCtx(ctx context.Context, format string, args ...interface{}) {
	log.Errorf(ctxLogPrefix(ctx)+format, args...)
}

// DebugfCtx 带 ctx 的 Debug 级别日志，自动注入 request_id。
func DebugfCtx(ctx context.Context, format string, args ...interface{}) {
	log.Debugf(ctxLogPrefix(ctx)+format, args...)
}

// WarnfCtx 带 ctx 的 Warn 级别日志，自动注入 request_id。
func WarnfCtx(ctx context.Context, format string, args ...interface{}) {
	log.Warnf(ctxLogPrefix(ctx)+format, args...)
}
