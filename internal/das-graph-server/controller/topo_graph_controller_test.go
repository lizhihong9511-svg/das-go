package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// ===========================================================================
// Sprint 4.1 — controller 层行为级单元测试（httptest）
// ----------------------------------------------------------------------------
// 目标：把 Sprint 3 补 swag 注解的 5 个 handler 从"注释级保护"升级为"行为级保护"。
//
// 策略：
//   - 通过 mockTopoGraphService 满足 service.TopoGraphService 接口
//   - 通过 httptest.NewRecorder + gin.Default() 构造完整 HTTP 调用链路
//   - 验证：入参绑定、业务成功、业务错误（ErrBusinessCode 走 200/success=false，
//           其他错误码走 coder.HTTPStatus()）
//
// 注：本测试只针对 Sprint 3 补 swag 的 5 个 handler，验证：
//   1. swag 注解标注的入参、出参真的能跑通
//   2. 错误响应符合 response.WriteDasResponse 约定
// ===========================================================================

func init() {
	gin.SetMode(gin.TestMode)
}

// mockTopoGraphService 满足 service.TopoGraphService 接口，仅实现 5 个目标方法。
// 其他方法 panic 强制提醒"测试未覆盖"——避免 mock 默认行为掩盖业务 Bug。
type mockTopoGraphService struct {
	service.TopoGraphService // 嵌入未实现接口，其它方法调用会 panic

	// 可由测试设置的"返回值"槽位
	queryGraphInfoByFeederFn       func(ctx context.Context, feederId string, name string) (*api.TopoGraphVOTree, error)
	bindUsfFileToLedgerFn          func(ctx context.Context, req *api.BindUsfFileToLedgerReq) error
	generateDedicatedAreaDiagramFn func(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) error
	generateFeederBalanceDiagramFn func(ctx context.Context, req *api.GenerateFeederBalanceDiagramReq) error
	getByIdsFn                     func(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error)
}

func (m *mockTopoGraphService) QueryGraphInfoByFeeder(ctx context.Context, feederId string, name string) (*api.TopoGraphVOTree, error) {
	if m.queryGraphInfoByFeederFn == nil {
		panic("mockTopoGraphService.QueryGraphInfoByFeeder 未设置")
	}
	return m.queryGraphInfoByFeederFn(ctx, feederId, name)
}

func (m *mockTopoGraphService) BindUsfFileToLedger(ctx context.Context, req *api.BindUsfFileToLedgerReq) error {
	if m.bindUsfFileToLedgerFn == nil {
		panic("mockTopoGraphService.BindUsfFileToLedger 未设置")
	}
	return m.bindUsfFileToLedgerFn(ctx, req)
}

func (m *mockTopoGraphService) GenerateDedicatedAreaDiagram(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) error {
	if m.generateDedicatedAreaDiagramFn == nil {
		panic("mockTopoGraphService.GenerateDedicatedAreaDiagram 未设置")
	}
	return m.generateDedicatedAreaDiagramFn(ctx, req)
}

func (m *mockTopoGraphService) GenerateFeederBalanceDiagram(ctx context.Context, req *api.GenerateFeederBalanceDiagramReq) error {
	if m.generateFeederBalanceDiagramFn == nil {
		panic("mockTopoGraphService.GenerateFeederBalanceDiagram 未设置")
	}
	return m.generateFeederBalanceDiagramFn(ctx, req)
}

func (m *mockTopoGraphService) GetByIds(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error) {
	if m.getByIdsFn == nil {
		panic("mockTopoGraphService.GetByIds 未设置")
	}
	return m.getByIdsFn(ctx, ids)
}

// newTestRouter 构造一个 gin.Engine，注册 5 个目标路由，注入 mock。
func newTestRouter(mock service.TopoGraphService) *gin.Engine {
	r := gin.New()
	ctrl := &TopoGraphController{topoGraphService: mock, srv: nil}

	g := r.Group("/topoGraph")
	g.POST("/queryGraphInfoByFeeder", ctrl.queryGraphInfoByFeeder)
	g.POST("/bindUsfFileToLedger", ctrl.bindUsfFileToLedger)
	g.POST("/generateDedicatedAreaDiagram", ctrl.generateDedicatedAreaDiagram)
	g.POST("/generateFeederBalanceDiagram", ctrl.generateFeederBalanceDiagram)
	g.GET("/getGraphInfoByGraphId", ctrl.getGraphInfoByGraphId)
	return r
}

// doRequest 发送 HTTP 请求并解析为 dasResponse（参见 response/das_response.go）
func doRequest(t *testing.T, r *gin.Engine, method, path string, body interface{}) (*httptest.ResponseRecorder, map[string]interface{}) {
	t.Helper()
	var bodyReader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal 失败: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	respBody := map[string]interface{}{}
	if w.Code != http.StatusInternalServerError {
		_ = json.Unmarshal(w.Body.Bytes(), &respBody)
	}
	return w, respBody
}

// doMultipartRequest 发送 multipart/form-data 请求（用于 bindUsfFileToLedger 等）
func doMultipartRequest(t *testing.T, r *gin.Engine, method, path string, fields map[string]string, fileField, fileName, fileContent string) (*httptest.ResponseRecorder, map[string]interface{}) {
	t.Helper()
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if fileField != "" {
		w, err := mw.CreateFormFile(fileField, fileName)
		if err != nil {
			t.Fatalf("CreateFormFile 失败: %v", err)
		}
		_, _ = w.Write([]byte(fileContent))
	}
	_ = mw.Close()

	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	respBody := map[string]interface{}{}
	_ = json.Unmarshal(w.Body.Bytes(), &respBody)
	return w, respBody
}

// ===========================================================================
// queryGraphInfoByFeeder 测试
// ===========================================================================

func TestQueryGraphInfoByFeeder_Success(t *testing.T) {
	expectedTree := &api.TopoGraphVOTree{GraphId: "T1", Name: "test"}
	mock := &mockTopoGraphService{
		queryGraphInfoByFeederFn: func(ctx context.Context, feederId string, name string) (*api.TopoGraphVOTree, error) {
			if feederId != "F1" || name != "test" {
				t.Errorf("feederId/name 参数透传错误: feederId=%q name=%q", feederId, name)
			}
			return expectedTree, nil
		},
	}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "POST", "/topoGraph/queryGraphInfoByFeeder",
		map[string]string{"feederId": "F1", "name": "test"})

	if w.Code != http.StatusOK {
		t.Fatalf("HTTP 状态 = %d, want 200", w.Code)
	}
	if success, _ := body["success"].(bool); !success {
		t.Errorf("success 字段应该为 true，实际 %v", body["success"])
	}
}

func TestQueryGraphInfoByFeeder_BindError(t *testing.T) {
	// 故意发送畸形 JSON，触发 ShouldBindBodyWithJSON 失败
	mock := &mockTopoGraphService{}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "POST", "/topoGraph/queryGraphInfoByFeeder", "{invalid json")

	// response.WriteDasResponse 对 ErrBind (100003) 走 HTTP 400
	if w.Code != http.StatusBadRequest {
		t.Fatalf("绑定失败应走 HTTP 400，实际 %d", w.Code)
	}
	// 错误信息应在 message 字段（response.DasResponse schema）
	if msg, _ := body["message"].(string); msg == "" {
		t.Errorf("message 不应为空，实际 %v", body)
	}
}

// ===========================================================================
// bindUsfFileToLedger 测试
// ===========================================================================

func TestBindUsfFileToLedger_SuccessAndDefaultUpdateBy(t *testing.T) {
	mock := &mockTopoGraphService{
		bindUsfFileToLedgerFn: func(ctx context.Context, req *api.BindUsfFileToLedgerReq) error {
			if req.UpdateBy != "System" {
				t.Errorf("UpdateBy 应被默认填充为 System，实际 %q", req.UpdateBy)
			}
			if req.Mrid != "F1" || req.DrawType != "FEEDER" {
				t.Errorf("Mrid/DrawType 透传错误: Mrid=%q DrawType=%q", req.Mrid, req.DrawType)
			}
			if req.File == nil {
				t.Errorf("File multipart 应被绑定")
			}
			return nil
		},
	}
	r := newTestRouter(mock)

	w, body := doMultipartRequest(t, r, "POST", "/topoGraph/bindUsfFileToLedger",
		map[string]string{
			"mrid":     "F1",
			"drawType": "FEEDER",
			// 故意省略 updateBy，验证默认值
		}, "file", "test.usf", "fake usf content")

	if w.Code != http.StatusOK {
		t.Fatalf("HTTP 状态 = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	if success, _ := body["success"].(bool); !success {
		t.Errorf("success 应为 true，实际 %v (body=%v)", body["success"], body)
	}
}

func TestBindUsfFileToLedger_BusinessError(t *testing.T) {
	mock := &mockTopoGraphService{
		bindUsfFileToLedgerFn: func(ctx context.Context, req *api.BindUsfFileToLedgerReq) error {
			return errors.WithCode(code.ErrBusinessCode, "USF文件不存在")
		},
	}
	r := newTestRouter(mock)

	w, body := doMultipartRequest(t, r, "POST", "/topoGraph/bindUsfFileToLedger",
		map[string]string{"mrid": "F1", "drawType": "FEEDER"},
		"file", "test.usf", "fake usf content")

	// ErrBusinessCode 在 response.WriteDasResponse 中走 HTTP 200 + success=false
	if w.Code != http.StatusOK {
		t.Fatalf("业务错误应返回 HTTP 200，实际 %d", w.Code)
	}
	if success, _ := body["success"].(bool); success {
		t.Errorf("业务错误时 success 应为 false，实际 %v", body["success"])
	}
	if msg, _ := body["message"].(string); msg != "USF文件不存在" {
		t.Errorf("message 应透传业务错误描述，实际 %q", msg)
	}
}

// ===========================================================================
// generateDedicatedAreaDiagram 测试
// ===========================================================================

func TestGenerateDedicatedAreaDiagram_Success(t *testing.T) {
	mock := &mockTopoGraphService{
		generateDedicatedAreaDiagramFn: func(ctx context.Context, req *api.GenerateDedicatedAreaDiagramReq) error {
			return nil
		},
	}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "POST", "/topoGraph/generateDedicatedAreaDiagram",
		map[string]interface{}{"feederMrid": "F1"})

	if w.Code != http.StatusOK {
		t.Fatalf("HTTP 状态 = %d, want 200", w.Code)
	}
	if success, _ := body["success"].(bool); !success {
		t.Errorf("success 应为 true，实际 %v", body["success"])
	}
	if data, _ := body["data"].(bool); !data {
		t.Errorf("data 应为 true（生成成功），实际 %v", body["data"])
	}
}

// ===========================================================================
// generateFeederBalanceDiagram 测试
// ===========================================================================

func TestGenerateFeederBalanceDiagram_BindError(t *testing.T) {
	mock := &mockTopoGraphService{}
	r := newTestRouter(mock)

	// 缺必需字段 FeederMrid → ShouldBindBodyWithJSON 应失败
	w, body := doRequest(t, r, "POST", "/topoGraph/generateFeederBalanceDiagram",
		map[string]interface{}{})

	// response.WriteDasResponse 对 ErrBind (100003) 走 HTTP 400
	if w.Code != http.StatusBadRequest {
		t.Fatalf("绑定失败应走 HTTP 400，实际 %d", w.Code)
	}
	if msg, _ := body["message"].(string); msg == "" {
		t.Errorf("message 不应为空，实际 %v", body)
	}
}

// ===========================================================================
// getGraphInfoByGraphId 测试
// ===========================================================================

func TestGetGraphInfoByGraphId_MissingParam(t *testing.T) {
	mock := &mockTopoGraphService{}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "GET", "/topoGraph/getGraphInfoByGraphId", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("业务错误应返回 HTTP 200，实际 %d", w.Code)
	}
	if success, _ := body["success"].(bool); success {
		t.Errorf("缺参时 success 应为 false")
	}
}

func TestGetGraphInfoByGraphId_NotFound(t *testing.T) {
	mock := &mockTopoGraphService{
		getByIdsFn: func(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error) {
			return nil, nil // 空数组 → "图形不存在" 业务错误
		},
	}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "GET", "/topoGraph/getGraphInfoByGraphId?graphId=999", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("业务错误应返回 HTTP 200，实际 %d", w.Code)
	}
	if success, _ := body["success"].(bool); success {
		t.Errorf("图形不存在时 success 应为 false")
	}
}

func TestGetGraphInfoByGraphId_Success(t *testing.T) {
	expected := &api.TopoGraphVO{ID: "100", GraphName: "test_graph"}
	mock := &mockTopoGraphService{
		getByIdsFn: func(ctx context.Context, ids []string) ([]*api.TopoGraphVO, error) {
			if len(ids) != 1 || ids[0] != "100" {
				t.Errorf("ids 参数透传错误: %v", ids)
			}
			return []*api.TopoGraphVO{expected}, nil
		},
	}
	r := newTestRouter(mock)

	w, body := doRequest(t, r, "GET", "/topoGraph/getGraphInfoByGraphId?graphId=100", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("HTTP 状态 = %d, want 200", w.Code)
	}
	if success, _ := body["success"].(bool); !success {
		t.Errorf("success 应为 true，实际 %v", body["success"])
	}
	// 验证 data 字段透传了第一个元素（json tag 是 id 而非 ID）
	if data, ok := body["data"].(map[string]interface{}); ok {
		if id, _ := data["id"].(string); id != "100" {
			t.Errorf("data.id 应为 100，实际 %v", data["id"])
		}
	} else {
		t.Errorf("data 应为 map，实际 %T", body["data"])
	}
}
