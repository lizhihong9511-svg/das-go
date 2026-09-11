package redis_writer

import (
	"context"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

type loggerContextKey struct{}

// WithLogger scopes Writer logs to the supplied logger. Without an injected
// logger, Writer logs retain the package's existing global logger behavior.
func WithLogger(ctx context.Context, logger log.Logger) context.Context {
	return context.WithValue(ctx, loggerContextKey{}, logger)
}

func loggerFromContext(ctx context.Context) log.Logger {
	if ctx != nil {
		if logger, ok := ctx.Value(loggerContextKey{}).(log.Logger); ok {
			return logger
		}
	}
	return log.WithName("")
}
