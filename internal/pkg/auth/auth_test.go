package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const testToken = "unit-test-token"

// setupToken 设置 DAS_SERVICE_TOKEN 并切换 gin 测试模式。
// token 传空串即置空（模拟未设置）。t.Setenv 在测试结束自动恢复原值。
func setupToken(t *testing.T, token string) {
	t.Helper()
	t.Setenv(EnvServiceToken, token)
	gin.SetMode(gin.TestMode)
}

// newAuthEngine 构造带鉴权中间件的测试路由。
func newAuthEngine() *gin.Engine {
	g := gin.New()
	g.POST("/auth/login", LoginHandler())
	g.Use(Middleware())
	g.GET("/biz/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return g
}

func doReq(g *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set(HeaderAuth, token)
	}
	w := httptest.NewRecorder()
	g.ServeHTTP(w, req)
	return w
}

func TestMiddleware_EnvUnset_Passthrough(t *testing.T) {
	setupToken(t, "")

	g := newAuthEngine()
	if w := doReq(g, http.MethodGet, "/biz/ping", "", ""); w.Code != http.StatusOK {
		t.Fatalf("环境变量未设置时应放行, got %d", w.Code)
	}
}

func TestMiddleware_MissingToken_Rejected(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	w := doReq(g, http.MethodGet, "/biz/ping", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("响应应为 JSON: %v", err)
	}
	if success, ok := resp["success"].(bool); !ok || success {
		t.Fatalf("success 应为 false, got %v", resp["success"])
	}
}

func TestMiddleware_WrongToken_Rejected(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	if w := doReq(g, http.MethodGet, "/biz/ping", "wrong-token", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("错误 token 应 401, got %d", w.Code)
	}
}

func TestMiddleware_CorrectToken_Passthrough(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	if w := doReq(g, http.MethodGet, "/biz/ping", testToken, ""); w.Code != http.StatusOK {
		t.Fatalf("正确 token 应放行, got %d", w.Code)
	}
}

func TestMiddleware_TrimmedEnvValue(t *testing.T) {
	setupToken(t, "  "+testToken+"  ")

	g := newAuthEngine()
	if w := doReq(g, http.MethodGet, "/biz/ping", testToken, ""); w.Code != http.StatusOK {
		t.Fatalf("环境变量值两侧空白应被裁剪后比对, got %d", w.Code)
	}
}

func TestMiddleware_SkipPrefixes(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	g.GET("/readyz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	g.GET("/swagger/index.html", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	for _, path := range []string{"/readyz", "/swagger/index.html"} {
		if w := doReq(g, http.MethodGet, path, "", ""); w.Code != http.StatusOK {
			t.Fatalf("免鉴权前缀 %s 应放行, got %d", path, w.Code)
		}
	}
}

func TestLoginHandler_Success(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	w := doReq(g, http.MethodPost, "/auth/login", "",
		`{"username":"admin","password":"yuntu2020"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("正确账号应 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	if !resp.Success || resp.Data.Token != testToken {
		t.Fatalf("应返回环境变量里的 token, got %+v", resp)
	}
}

func TestLoginHandler_WrongCredentials(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	for _, body := range []string{
		`{"username":"admin","password":"bad"}`,
		`{"username":"root","password":"yuntu2020"}`,
		`{}`,
	} {
		w := doReq(g, http.MethodPost, "/auth/login", "", body)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("错误凭据应 401, body=%s got %d", body, w.Code)
		}
	}
}

func TestLoginHandler_MalformedBody(t *testing.T) {
	setupToken(t, testToken)

	g := newAuthEngine()
	w := doReq(g, http.MethodPost, "/auth/login", "", `not-json`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("非法 JSON 应 400, got %d", w.Code)
	}
}

func TestLoginHandler_EnvUnset(t *testing.T) {
	setupToken(t, "")

	g := newAuthEngine()
	w := doReq(g, http.MethodPost, "/auth/login", "",
		`{"username":"admin","password":"yuntu2020"}`)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("环境变量未设置应 500, got %d", w.Code)
	}
}

func TestApplyServiceToken(t *testing.T) {
	setupToken(t, testToken)

	// 未带 token 时自动附加
	req := httptest.NewRequest(http.MethodGet, "http://svc/api", nil)
	ApplyServiceToken(req)
	if got := req.Header.Get(HeaderAuth); got != testToken {
		t.Fatalf("应附加 service-token, got %q", got)
	}

	// 已带 token 时不覆盖
	req2 := httptest.NewRequest(http.MethodGet, "http://svc/api", nil)
	req2.Header.Set(HeaderAuth, "custom")
	ApplyServiceToken(req2)
	if got := req2.Header.Get(HeaderAuth); got != "custom" {
		t.Fatalf("已有 token 不应覆盖, got %q", got)
	}

	// 环境变量未设置时静默跳过
	t.Setenv(EnvServiceToken, "")
	req3 := httptest.NewRequest(http.MethodGet, "http://svc/api", nil)
	ApplyServiceToken(req3)
	if got := req3.Header.Get(HeaderAuth); got != "" {
		t.Fatalf("未设置时不应附加, got %q", got)
	}

	// nil 请求安全
	ApplyServiceToken(nil)
}
