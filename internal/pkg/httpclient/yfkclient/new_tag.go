package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/spf13/viper"
)

// apiResultResponse das-basic-server 的 ApiResult 响应结构
// 注意：das-basic-server /newTag/* 接口返回 ApiResult 协议（success/statusCode/message/data），
// 与 das-config-server 的 yfkResponse 协议（code/msg/data）不同，不能用 executeHttpRequest 解析
type apiResultResponse[T any] struct {
	// Success 请求处理是否成功
	Success bool `json:"success"`
	// StatusCode 服务处理结果编码
	StatusCode int `json:"statusCode"`
	// Message 编码对应的文本信息
	Message string `json:"message"`
	// Data 返回值
	Data T `json:"data"`
}

// executeApiResultRequest 发送HTTP请求并按 das-basic-server 的 ApiResult 协议解析响应
func executeApiResultRequest[T any](c *http.Client, req *http.Request) (T, error) {
	var result T
	prepareInternalRequest(req)
	if contentType := req.Header.Get("Content-Type"); contentType == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		return result, errors.WithStack(err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, errors.WithStack(err)
	}

	var responseData apiResultResponse[T]
	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return result, errors.WithStack(err)
	}
	if !responseData.Success || responseData.StatusCode != 200 {
		errMsg := responseData.Message
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		return result, errors.WithCode(code.ErrBusinessCode, "%s", errMsg)
	}
	return responseData.Data, nil
}

// newTagClient 设备挂牌查询客户端（对应Java faBaiscfunction.getDeviceTagsByDeviceIds）
// 服务提供方为 das-basic-server（路由 /newTag/queryTagsByDeviceId）
type newTagClient struct {
	*baseClient
	addr string
}

func newNewTag(c *baseClient) httpclient.NewTagService {
	return &newTagClient{
		baseClient: c,
		addr:       viper.GetString("client.das-basic-server.http.base-path") + "/newTag",
	}
}

// QueryTagsByDeviceId 查询设备的所有挂牌信息
// status: 断面状态（red=红线图，其他=实时图）
func (c *newTagClient) QueryTagsByDeviceId(ctx context.Context, status, deviceId string) ([]*api.TagDTO, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/queryTagsByDeviceId?deviceId=%s", c.addr, deviceId), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if status != "" {
		req.Header.Set("Status", status)
	}

	data, err := executeApiResultRequest[[]*api.TagDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryTagsByGraphId 查询监视图上的所有挂牌信息（对应Java newTagDubbo.queryTagsByGraphId，
// 服务提供方为 das-basic-server 路由 GET /newTag/queryTagsByGraphId）
func (c *newTagClient) QueryTagsByGraphId(ctx context.Context, graphId string) ([]*api.BaseTagDeviceDTO, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/queryTagsByGraphId?graphId=%s", c.addr, url.QueryEscape(graphId)), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeApiResultRequest[[]*api.BaseTagDeviceDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryTagsByDeviceIds 批量查询设备挂牌信息（对应das-basic-server /newTag/queryTagsByDeviceIds，
// 服务端内部已包含 getHangTagResult 逻辑，客户端无需再次调用判断）
// status: 断面状态（red=红线图，其他=实时图）
func (c *newTagClient) QueryTagsByDeviceIds(ctx context.Context, status string, deviceIds []string) ([]*api.BaseTagDeviceDTO, error) {
	if len(deviceIds) == 0 {
		return make([]*api.BaseTagDeviceDTO, 0), nil
	}

	reqBody := api.TagBatchQueryReqDTO{
		DeviceIds: deviceIds,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/queryTagsByDeviceIds", c.addr), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if status != "" {
		req.Header.Set("Status", status)
	}

	data, err := executeApiResultRequest[[]*api.BaseTagDeviceDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
