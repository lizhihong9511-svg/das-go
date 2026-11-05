package yuntuclient

import (
	"bytes"
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
	"io"
	"net/http"
	"time"
)

type baseClient struct {
	addr       string
	httpClient *http.Client
}

func newBaseClient() *baseClient {
	log.Debugf("yuntuHttpclient.addr: %s", viper.GetString("client.yuntu-server.http.base-path"))
	return &baseClient{
		addr: viper.GetString("client.yuntu-server.http.base-path"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100, // 最大空闲连接数
				MaxIdleConnsPerHost: 10,  // 每个主机的最大空闲连接
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

type yuntuHTTPClient struct {
	*baseClient
}

func NewYunTuHttpClient() httpclient.YuntuHttpClient {
	return &yuntuHTTPClient{
		baseClient: newBaseClient(),
	}
}

func (c *yuntuHTTPClient) RebindAnalogsToUsf(ctx context.Context, data *api.RebindAnalogsDTO) (*api.RebindAnalogsVO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/autoDraw/rebindAnlogsToUsf", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	respData, err := executeHttpRequest[*api.RebindAnalogsVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return respData, nil
}
func (c *yuntuHTTPClient) DrawLowVoltageAreas(ctx context.Context, data []*api.DrawLowVoltageAreas) ([]*api.DrawLowVoltageAreasVO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/autoDraw/drawLowVoltageAreas", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	respData, err := executeHttpRequest[[]*api.DrawLowVoltageAreasVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return respData, nil
}

func (c *yuntuHTTPClient) GenerateCim(ctx context.Context, reqBody *api.UsfConvertRequest) (*api.UsfConvertData, error) {
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/cimTrans/v2/generateCim", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[*api.UsfConvertData](c.httpClient, req)
	return data, err
}
func (c *yuntuHTTPClient) DrawBatch(ctx context.Context, args []*api.DrawBatchReq) ([]*api.DrawBatchResp, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(args)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/autoDraw/drawBatch", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[[]*api.DrawBatchResp](c.httpClient, req)
	return data, err
}

func (c *yuntuHTTPClient) AutoDrawForActiveBalance(ctx context.Context, args *api.AutoDrawForActiveBalanceReq) (string, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(args)
	if err != nil {
		return "", errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/autoDraw/autoDrawForActiveBalance", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errors.WithStack(err)
	}
	data, err := executeHttpRequest[string](c.httpClient, req)
	return data, err
}
func (c *yuntuHTTPClient) UsfGraphCheck(ctx context.Context, fileContent string) ([]*api.UsfGraphCheckResult, error) {
	var params = map[string]interface{}{
		"usfData":        fileContent,
		"selectedChecks": []string{"厂站名称有效性检查", "设备CimId唯一性检查", "设备CimId空值检查"},
	}
	// 序列化为 JSON
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/graphicsserver/drawTool/usfGraphCheck", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[[]*api.UsfGraphCheckResult](c.httpClient, req)
	return data, err
}

// yuntuResponse 通用响应结构体
type yuntuResponse[T any] struct {
	// Code 业务错误码
	Code int `json:"code"`

	// Msg 对外展示的
	Msg string `json:"msg"`

	// Data 数据
	Data    T    `json:"data"`
	Success bool `json:"success"`
}

// executeHttpRequest 发送HTTP请求并根据泛型类型序列化响应数据
func executeHttpRequest[T any](c *http.Client, req *http.Request) (T, error) {
	var result T
	locale.PrepareInternalRequest(req)
	// 发送请求
	if contentType := req.Header.Get("Content-Type"); contentType == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	// 透传 request_id（若 req.Context() 中存在）：支持跨服务追踪
	if rid := dasmiddleware.GetRequestID(req.Context()); rid != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, rid)
	}
	req.Header.Set("tenantcode", "hb")
	resp, err := c.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// Keep the existing HTTP failure rule even when a body claims success.
		remoteCode := 1 // Preserve the legacy unknown business code when no envelope exists.
		message := "http request failed with status: " + resp.Status
		localFallback := true
		var failure struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&failure) == nil {
			// Do not let a contradictory success code become a successful envelope
			// when an intermediate service writes this transport failure back out.
			if failure.Code != 0 && failure.Code != http.StatusOK {
				remoteCode = failure.Code
			}
			if failure.Msg != "" {
				message = failure.Msg
				localFallback = false
			}
		}
		remote := bizerr.NewRemote(resp, req, remoteCode, message, "yuntu-server", false)
		if localFallback {
			remote.Language = locale.English
		}
		return result, remote
	}
	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	var responseData yuntuResponse[T]

	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return result, err
	}
	if responseData.Code != 200 {
		errMsg := responseData.Msg
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		remote := bizerr.NewRemote(resp, req, responseData.Code, errMsg, "yuntu-server", false)
		if responseData.Msg == "" {
			// The fallback text is generated here, independently of downstream metadata.
			remote.Language = locale.Chinese
		}
		return result, remote
	}
	return responseData.Data, nil
}
