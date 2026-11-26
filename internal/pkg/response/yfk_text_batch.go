package response

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

const YfkTextBatchMaxResponseBytes = 2 << 20

type YfkTextBatchWriteObservation struct {
	SerializationNanos uint64
	WriteNanos         uint64
	Confirmed          bool
}

type yfkTextBatchObserverKey struct{}

// WithYfkTextBatchWriteObserver is an in-process acceptance hook. Production
// requests cannot enable it through a header or retain source text in metrics.
func WithYfkTextBatchWriteObserver(ctx context.Context, observe func(YfkTextBatchWriteObservation)) context.Context {
	return context.WithValue(ctx, yfkTextBatchObserverKey{}, observe)
}

// WriteYfkTextBatch writes an explicitly translated result once. It bypasses
// automatic JSON field translation and confirms use only after a complete write.
func WriteYfkTextBatch(c *gin.Context, err error, data any, confirm func()) {
	observation := YfkTextBatchWriteObservation{}
	defer func() {
		if observe, ok := c.Request.Context().Value(yfkTextBatchObserverKey{}).(func(YfkTextBatchWriteObservation)); ok && observe != nil {
			observe(observation)
		}
	}()
	if c.Writer.Written() || c.Request.Context().Err() != nil {
		return
	}
	if err != nil {
		WriteYfkResponse(c, err, nil)
		return
	}
	started := time.Now()
	body, marshalErr := json.Marshal(YfkResponse{
		Code: 200, Msg: messages.Success(locale.FixedFromRequest(c.Request)), Success: true, Data: data,
	})
	observation.SerializationNanos = uint64(time.Since(started))
	if marshalErr != nil || len(body) > YfkTextBatchMaxResponseBytes {
		log.Errorf("internationalized text batch could not be serialized within its response limit")
		WriteYfkResponse(c, bizerr.WithResponsePolicy(bizerr.New(code.ErrTranslationUnavailable), bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false}), nil)
		return
	}
	if c.Request.Context().Err() != nil {
		return
	}
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Status(http.StatusOK)
	started = time.Now()
	written, writeErr := c.Writer.Write(body)
	observation.WriteNanos = uint64(time.Since(started))
	if writeErr != nil || written != len(body) || c.Writer.Status() != http.StatusOK || c.Request.Context().Err() != nil {
		log.Errorf("internationalized text batch response write was incomplete; no translation use recorded")
		return
	}
	observation.Confirmed = true
	if confirm != nil {
		confirm()
	}
}
