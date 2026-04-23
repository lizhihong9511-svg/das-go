package yfk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/spf13/viper"
)

// client YFK客户端实现
type client struct {
	httpClient *http.Client
}

// NewClient 创建YFK客户端实例
func NewClient() Client {
	return &client{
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

type yfkHTTPClient struct {
	*client
}

func (c *client) ConfigDataService() ConfigDataService {
	return &configDataService{
		httpClient: c.httpClient,
		addr:       viper.GetString("client.yfk-config-service.http.base-path"),
	}
}

func (c *client) DataQueryService() DataQueryService {
	return &dataQueryService{
		httpClient: c.httpClient,
		addr:       viper.GetString("client.yfk-dataquery-service.http.base-path"),
	}
}

func (c *client) TopoService() TopoService {
	return &topoService{
		httpClient: c.httpClient,
		addr:       viper.GetString("client.das-topo-service.http.base-path"),
	}
}

// response YFK通用响应结构
type response[T any] struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	Data    T      `json:"data"`
	Success bool   `json:"success"`
	Pages   int    `json:"pages"`
	Total   int    `json:"total"`
}

// executeRequest 执行HTTP请求并解析响应
func executeRequest[T any](httpClient *http.Client, req *http.Request) (T, error) {
	var result T

	if contentType := req.Header.Get("Content-Type"); contentType == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	var responseData response[T]
	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return result, err
	}

	if responseData.Code != 200 {
		errMsg := responseData.Msg
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		return result, errors.New(errMsg)
	}

	return responseData.Data, nil
}

// parseFloat32 将字符串解析为 *float32
func parseFloat32(s string) *float32 {
	if s == "" {
		return nil
	}
	var f float64
	if _, err := fmt.Sscanf(s, "%f", &f); err != nil {
		return nil
	}
	v := float32(f)
	return &v
}
