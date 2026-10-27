package yfkclient

import (
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"io"
	"net/http"
	"time"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	baseerrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
)

type baseClient struct {
	addr       string
	httpClient *http.Client
}

func newBaseClient() *baseClient {
	log.Debugf("yfkHttpclient.addr: %s", viper.GetString("client.das-config-server.http.base-path"))
	return &baseClient{
		addr: viper.GetString("client.das-config-server.http.base-path"),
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

type yfkHTTPClient struct {
	*baseClient
}

func NewYfkHttpClient() *yfkHTTPClient {
	return &yfkHTTPClient{
		baseClient: newBaseClient(),
	}
}
func (c *yfkHTTPClient) BaseElectricityUserService() httpclient.BaseElectricityUserService {
	return newBaseElectricityUser(c.baseClient)
}

func (c *yfkHTTPClient) EquipmentService() httpclient.EquipmentService {
	return newEquipment(c.baseClient)
}

func (c *yfkHTTPClient) QueryEquipmentService() httpclient.QueryEquipmentService {
	return &queryEquipment{
		baseClient: newBaseClient(),
	}
}

func (c *yfkHTTPClient) SettingService() httpclient.SettingService {
	return newSettingClient(c.baseClient)
}

func (c *yfkHTTPClient) BaseEquipmentTypeService() httpclient.BaseEquipmentTypeService {
	return newBaseEquipmentType(c.baseClient)
}

func (c *yfkHTTPClient) BaseRadioAreaService() httpclient.BaseRadioAreaClient {
	return newBaseRadioArea(c.baseClient)
}

func (c *yfkHTTPClient) BaseFeederService() httpclient.BaseFeederService {
	return newBaseFeeder(c.baseClient)
}

func (c *yfkHTTPClient) BasePowerAreaService() httpclient.BasePowerAreaClient {
	return newBasePowerArea(c.baseClient)
}

func (c *yfkHTTPClient) GraphConfigService() httpclient.GraphConfigService {
	return newGraphConfig(c.baseClient)
}

func (c *yfkHTTPClient) BaseStationService() httpclient.BaseStationService {
	return newBaseStation(c.baseClient)
}

func (c *yfkHTTPClient) RealtimeDataQueryService() httpclient.RealtimeDataQueryService {
	return newRealtimeDataQuery(c.baseClient)
}

func (c *yfkHTTPClient) BaseSubregionService() httpclient.BaseSubregionService {
	return newSubregionConfig(c.baseClient)
}
func (c *yfkHTTPClient) ScadaYkService() httpclient.ScadaYkService {
	return newScadaYk(c.baseClient)
}
func (c *yfkHTTPClient) ScadaYxService() httpclient.ScadaYxService {
	return newScadaYx(c.baseClient)
}
func (c *yfkHTTPClient) RemoteControlService() httpclient.RemoteControlService {
	return newRemoteControl(c.baseClient)
}

func (c *yfkHTTPClient) BaseTagService() httpclient.BaseTagService {
	return newBaseTag(c.baseClient)
}

func (c *yfkHTTPClient) NewTagService() httpclient.NewTagService {
	return newNewTag(c.baseClient)
}

func (c *yfkHTTPClient) TopoToolboxService() httpclient.TopoToolboxService {
	return newTopoToolbox(c.baseClient)
}

func (c *yfkHTTPClient) TopoGraphService() httpclient.TopoGraphService {
	return newTopoGraph(c.baseClient)
}

// yfkResponse 通用响应结构体
type yfkResponse[T any] struct {
	// Code 业务错误码
	Code int `json:"code"`

	// Msg 对外展示的信息
	Msg string `json:"msg"`

	// Data 数据
	Data    T    `json:"data"`
	Success bool `json:"success"`
	Pages   int  `json:"pages"`
	Total   int  `json:"total"`
}

// executeHttpRequest 发送HTTP请求并根据泛型类型序列化响应数据
func executeHttpRequest[T any](c *http.Client, req *http.Request) (T, error) {
	var result T
	prepareInternalRequest(req)
	// 发送请求
	if contentType := req.Header.Get("Content-Type"); contentType == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	var responseData yfkResponse[T]

	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return result, err
	}
	if responseData.Code != 200 {
		errMsg := responseData.Msg
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		remote := bizerr.NewRemote(resp, req, responseData.Code, errMsg, "das-config-server", responseData.Code == code.ErrBusinessCode)
		if responseData.Msg == "" {
			// The fallback text is generated here, independently of downstream metadata.
			remote.Language = locale.Chinese
		}
		if responseData.Code == code.ErrBusinessCode {
			// Retain the legacy top-level coded error used by the response policy;
			// the cause carries remote metadata without formatting message content.
			return result, baseerrors.WrapC(remote, code.ErrBusinessCode, "%s", errMsg)
		}
		return result, remote
	}
	return responseData.Data, nil
}

// prepareInternalRequest also serves the clients that bypass the generic executor.
func prepareInternalRequest(req *http.Request) {
	locale.PrepareInternalRequest(req)
	if rid := dasmiddleware.GetRequestID(req.Context()); rid != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, rid)
	}
}
