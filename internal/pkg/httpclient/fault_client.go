// File: internal/pkg/httpclient/fault_client.go
//
// das-fault-server HTTP 客户端（go 内部服务间调用）。
//
// 端点：
//   - POST /faultRecoveryRecord/queryFaultRecoveryRecordPage
//   - GET  /faultRecoveryRecord/queryExecutingRecoveryRecordList
//   - POST /basic/section/getYxData                   （断面遥信查询）
//   - POST /basic/section/updateYxData                （断面遥信修改）
//   - POST /basic/section/getSectionDeviceHangTagList （断面设备挂牌查询）
//
// 用途：das-config-server 调 fault 服务的故障自愈记录（实现 SOE 统一查询的第三源）；
//       das-basic-server 调 fault 服务运行操作断面数据（断面遥信置位 simulateControlWithSnap）。
//
// 对照：dasclient/topo.go（das-graph-server 客户端）；yfkclient/yfk.go（yfk-config-server 客户端）。
//
// 与 das-fault-server 的契约：
//   请求：api.FaultRecoveryRecordPageReqDTO（JSON body，pageIndex/pageSize 必填）
//   响应：das_response.DasResponse{Data: WrapDasResponsePage(rows=[FaultRecoveryRecordDTO], total=...), Code=200}
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/pkg/auth"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
)

// FaultClient das-fault-server HTTP 客户端。
type FaultClient interface {
	FaultRecoveryRecordService() FaultRecoveryRecordService
	SectionSnapService() SectionSnapService
}

// SectionSnapService 运行操作断面数据服务（与 das-fault-server 的
// controller/basic/basic_section_controller 端点对齐，供 das-basic-server
// 断面遥信置位 simulateControlWithSnap 调用）。
type SectionSnapService interface {
	// GetYxData 查询遥信断面数据。
	//
	// 端点：POST /basic/section/getYxData（对齐Java SectionYxDataController#getYxData）
	//
	// 返回：
	//   - data: 遥信断面数据；服务端业务报错（多条/未找到等）时返回 error
	GetYxData(ctx context.Context, req *api.SectionYxDataDTO) (*api.SectionYxData, error)
	// UpdateYxData 修改遥信断面值/质量码。
	//
	// 端点：POST /basic/section/updateYxData（对齐Java SectionYxDataController#updateYxData）
	UpdateYxData(ctx context.Context, req *api.SectionYxDataDTO) (bool, error)
	// GetSectionDeviceHangTagList 按断面id+设备mrid查询断面挂牌列表。
	//
	// 端点：POST /basic/section/getSectionDeviceHangTagList（对齐Java SectionDeviceHangTagController#getSectionDeviceHangTagList）
	GetSectionDeviceHangTagList(ctx context.Context, req *api.DeviceHangTagDTO) ([]*api.SectionDeviceHangTag, error)
}

// FaultRecoveryRecordService 故障自愈记录服务（与 das-fault-server.controller.fault_recovery_record_controller 端点对齐）。
type FaultRecoveryRecordService interface {
	// QueryFaultRecoveryRecordPage 分页查询故障自愈记录。
	//
	// 端点：POST /faultRecoveryRecord/queryFaultRecoveryRecordPage
	//
	// 参数：
	//   - dto: 查询条件（pageIndex/pageSize 必填；faultRecoveryTypeEnum=REAL_FAULT 表真实故障）
	//   - region: 区域 ID（HTTP Header: region）
	//
	// 返回：
	//   - rows: []*api.FaultRecoveryRecordDTO
	//   - total: 总条数
	//   - err: HTTP / JSON 解析错误
	QueryFaultRecoveryRecordPage(ctx context.Context, dto *api.FaultRecoveryRecordPageReqDTO, region string) ([]*api.FaultRecoveryRecordDTO, int, error)
}

type faultClient struct {
	addr       string
	httpClient *http.Client
}

// NewFaultClient 构造 das-fault-server 客户端。
//
// 配置：client.das-fault-server.http.base-path（如 http://192.168.59.164:41125）。
// 可通过环境变量 DAS_FAULT_SERVER 覆盖默认地址 http://localhost:41125。
//
// 配置缺失时：不会 panic，但会在首次构造时打 Warn 日志；后续 HTTP 调用会失败并把
// 错误冒泡到 caller（unifiedHistoryService 会降级为"故障源为空"，不会阻塞 SOE）。
func NewFaultClient() FaultClient {
	addr := viper.GetString("client.das-fault-server.http.base-path")
	if addr == "" {
		log.Warnf("NewFaultClient: client.das-fault-server.http.base-path is empty, " +
			"das-fault-server 调用将会失败。请检查 configs/das-config-server.yaml 中 client.das-fault-server 配置，" +
			"或通过环境变量 DAS_FAULT_SERVER 指定。")
	} else {
		log.Debugf("NewFaultClient.addr: %s", addr)
	}
	return &faultClient{
		addr: addr,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

func (c *faultClient) FaultRecoveryRecordService() FaultRecoveryRecordService {
	return &faultRecoveryRecordService{client: c}
}

func (c *faultClient) SectionSnapService() SectionSnapService {
	return &sectionSnapService{client: c}
}

// faultRecoveryRecordService 故障自愈记录服务实现。
type faultRecoveryRecordService struct {
	client *faultClient
}

// QueryFaultRecoveryRecordPage 调 das-fault-server POST /faultRecoveryRecord/queryFaultRecoveryRecordPage。
//
// 响应解析：
//   {
//     "statusCode": 200,
//     "message": "成功",
//     "success": true,
//     "data": {
//       "rows": [...FaultRecoveryRecordDTO],
//       "total": int,
//       "pageIndex": int, "pageSize": int, "pageCount": int
//     }
//   }
func (s *faultRecoveryRecordService) QueryFaultRecoveryRecordPage(
	ctx context.Context,
	dto *api.FaultRecoveryRecordPageReqDTO,
	region string,
) ([]*api.FaultRecoveryRecordDTO, int, error) {
	if dto == nil {
		return nil, 0, errors.New("fault: dto is nil")
	}

	// 1. 序列化请求 body
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, 0, errors.Wrapf(err, "fault: marshal dto")
	}

	// 2. 构造 POST 请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		s.client.addr+"/faultRecoveryRecord/queryFaultRecoveryRecordPage",
		bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, 0, errors.Wrapf(err, "fault: build request")
	}
	req.Header.Set("Content-Type", "application/json")
	if region != "" {
		req.Header.Set("region", region)
	}
	// 服务间调用附加永久 token（fault-client 不走 locale 统一出口，需单独注入）
	auth.ApplyServiceToken(req)

	// 3. 发送
	resp, err := s.client.httpClient.Do(req)
	if err != nil {
		return nil, 0, errors.Wrapf(err, "fault: http do")
	}
	defer resp.Body.Close()

	// 4. 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, errors.Wrapf(err, "fault: read body")
	}

	// 5. 解析 das-response 通用结构
	var dasResp dasFaultResponse
	if err := json.Unmarshal(respBody, &dasResp); err != nil {
		return nil, 0, errors.Wrapf(err, "fault: unmarshal response: %s", string(respBody))
	}
	// 判定成功：das-fault-server 的 DasResponse 用 statusCode / message 作为字段名
	// （见 internal/pkg/response.DasResponse），所以必须取 StatusCode 而不是 Code。
	// 兼容两种命名（部分服务用 code）：两者都取，任一为 200 视为成功。
	if !dasResp.Success || (dasResp.StatusCode != 200 && dasResp.Code != 200) {
		return nil, 0, errors.Errorf("fault: response statusCode=%d code=%d success=%v msg=%q",
			dasResp.StatusCode, dasResp.Code, dasResp.Success, firstNonEmpty(dasResp.Message, dasResp.Msg))
	}

	// 6. 解析 data 内层（分页结构）
	dataBytes, err := json.Marshal(dasResp.Data)
	if err != nil {
		return nil, 0, errors.Wrapf(err, "fault: marshal data")
	}
	var pageData faultRecoveryRecordPageData
	if err := json.Unmarshal(dataBytes, &pageData); err != nil {
		return nil, 0, errors.Wrapf(err, "fault: unmarshal data: %s", string(dataBytes))
	}

	return pageData.Rows, pageData.Total, nil
}

// dasFaultResponse das-fault-server 通用响应结构（与 internal/pkg/response.DasResponse 一致）。
//
// das-fault-server 的 DasResponse 定义（见 internal/pkg/response/das_response.go）：
//
//	type DasResponse struct {
//	    Code int    `json:"statusCode"` // ← 注意 tag 是 statusCode，不是 code！
//	    Msg  string `json:"message"`
//	    Data interface{} `json:"data"`
//	    Success bool   `json:"success"`
//	}
//
// 因此 StatusCode 才是主字段（das-fault-server 真实返回）；Code 保留兼容其他服务的 code 命名。
// Message/Msg 同理双名兼容。
type dasFaultResponse struct {
	StatusCode int         `json:"statusCode"` // DasResponse.Code 的真实 tag（主字段）
	Code       int         `json:"code"`       // 兼容其他服务的 code 命名
	Message    string      `json:"message"`
	Msg        string      `json:"msg"` // 兼容其他服务的 msg 命名
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
}

// faultRecoveryRecordPageData 分页数据结构（与 internal/pkg/response.WrapDasResponsePage 一致）。
type faultRecoveryRecordPageData struct {
	Rows      []*api.FaultRecoveryRecordDTO `json:"rows"`
	Total     int                           `json:"total"`
	PageIndex int                           `json:"pageIndex"`
	PageSize  int                           `json:"pageSize"`
	PageCount int                           `json:"pageCount"`
}

// firstNonEmpty 返回第一个非空字符串（用于兼容 DasResponse 的 message / msg 双字段）。
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// sectionSnapService 运行操作断面数据服务实现。
type sectionSnapService struct {
	client *faultClient
}

// postDas 向 das-fault-server 发送 POST 请求，解析 das 通用响应并把 data 内层反序列化到 out。
func (c *faultClient) postDas(ctx context.Context, path string, reqBody interface{}, out interface{}) error {
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return errors.Wrapf(err, "fault: marshal request body")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.addr+path, bytes.NewBuffer(jsonData))
	if err != nil {
		return errors.Wrapf(err, "fault: build request")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.Wrapf(err, "fault: http do")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Wrapf(err, "fault: read body")
	}

	var dasResp dasFaultResponse
	if err := json.Unmarshal(respBody, &dasResp); err != nil {
		return errors.Wrapf(err, "fault: unmarshal response: %s", string(respBody))
	}
	if !dasResp.Success || (dasResp.StatusCode != 200 && dasResp.Code != 200) {
		return errors.Errorf("fault: response statusCode=%d code=%d success=%v msg=%q",
			dasResp.StatusCode, dasResp.Code, dasResp.Success, firstNonEmpty(dasResp.Message, dasResp.Msg))
	}

	dataBytes, err := json.Marshal(dasResp.Data)
	if err != nil {
		return errors.Wrapf(err, "fault: marshal data")
	}
	if err := json.Unmarshal(dataBytes, out); err != nil {
		return errors.Wrapf(err, "fault: unmarshal data: %s", string(dataBytes))
	}
	return nil
}

// GetYxData 调 das-fault-server POST /basic/section/getYxData 查询遥信断面数据。
func (s *sectionSnapService) GetYxData(ctx context.Context, req *api.SectionYxDataDTO) (*api.SectionYxData, error) {
	if req == nil {
		return nil, errors.New("fault: req is nil")
	}
	var data *api.SectionYxData
	if err := s.client.postDas(ctx, "/basic/section/getYxData", req, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// UpdateYxData 调 das-fault-server POST /basic/section/updateYxData 修改遥信断面值/质量码。
func (s *sectionSnapService) UpdateYxData(ctx context.Context, req *api.SectionYxDataDTO) (bool, error) {
	if req == nil {
		return false, errors.New("fault: req is nil")
	}
	var data bool
	if err := s.client.postDas(ctx, "/basic/section/updateYxData", req, &data); err != nil {
		return false, err
	}
	return data, nil
}

// GetSectionDeviceHangTagList 调 das-fault-server POST /basic/section/getSectionDeviceHangTagList 查询断面挂牌列表。
func (s *sectionSnapService) GetSectionDeviceHangTagList(ctx context.Context, req *api.DeviceHangTagDTO) ([]*api.SectionDeviceHangTag, error) {
	if req == nil {
		return nil, errors.New("fault: req is nil")
	}
	var data []*api.SectionDeviceHangTag
	if err := s.client.postDas(ctx, "/basic/section/getSectionDeviceHangTagList", req, &data); err != nil {
		return nil, err
	}
	return data, nil
}
