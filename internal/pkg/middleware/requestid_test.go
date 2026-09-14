package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// TestGenerateRequestID 验证 ID 唯一性和长度。
func TestGenerateRequestID(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		id := generateRequestID()
		if len(id) != requestIDLength*2 {
			t.Errorf("ID 长度不符合预期: got=%d want=%d (id=%s)", len(id), requestIDLength*2, id)
		}
		if seen[id] {
			t.Errorf("ID 重复: %s", id)
		}
		seen[id] = true
	}
}

// TestGetSetRequestID 验证 ctx 注入与提取。
func TestGetSetRequestID(t *testing.T) {
	// nil ctx 不 panic
	if got := GetRequestID(nil); got != "" {
		t.Errorf("nil ctx 应返回空, got=%s", got)
	}

	// 普通 ctx 无值
	ctx := context.Background()
	if got := GetRequestID(ctx); got != "" {
		t.Errorf("空 ctx 应返回空, got=%s", got)
	}

	// 注入后再提取
	want := "abc123def456"
	ctx2 := SetRequestID(ctx, want)
	if got := GetRequestID(ctx2); got != want {
		t.Errorf("提取失败: got=%s want=%s", got, want)
	}

	// SetRequestID(nil ctx) 自动 fallback 到 Background
	ctx3 := SetRequestID(nil, want)
	if got := GetRequestID(ctx3); got != want {
		t.Errorf("nil ctx 注入失败: got=%s want=%s", got, want)
	}
}

// TestRequestIDMiddleware_NewRequest 测试新生成的 ID 流程。
func TestRequestIDMiddleware_NewRequest(t *testing.T) {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	var captured string
	r.GET("/test", func(c *gin.Context) {
		captured = c.GetString(string(RequestIDCtxKey))
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if captured == "" {
		t.Fatal("中间件未设置 request_id")
	}
	if len(captured) != requestIDLength*2 {
		t.Errorf("request_id 长度异常: got=%d want=%d", len(captured), requestIDLength*2)
	}
	if got := w.Header().Get(HeaderRequestID); got != captured {
		t.Errorf("响应 header 不一致: got=%s want=%s", got, captured)
	}
}

// TestRequestIDMiddleware_PropagateHeader 测试从 header 透传上游 ID。
func TestRequestIDMiddleware_PropagateHeader(t *testing.T) {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	var captured string
	r.GET("/test", func(c *gin.Context) {
		captured = GetRequestID(c.Request.Context())
		c.Status(http.StatusOK)
	})

	const upstream = "upstream-trace-abc123"
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(HeaderRequestID, upstream)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if captured != upstream {
		t.Errorf("应沿用上游 ID: got=%s want=%s", captured, upstream)
	}
	if got := w.Header().Get(HeaderRequestID); got != upstream {
		t.Errorf("响应 header 未透传: got=%s want=%s", got, upstream)
	}
}

// TestRequestIDMiddleware_ContextExtraction 测试 ctx 提取函数。
func TestRequestIDMiddleware_ContextExtraction(t *testing.T) {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	var ctxID string
	r.GET("/test", func(c *gin.Context) {
		ctxID = GetRequestID(c.Request.Context())
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(HeaderRequestID, "ctx-test-id")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if ctxID != "ctx-test-id" {
		t.Errorf("ctx 提取失败: got=%s", ctxID)
	}
}
