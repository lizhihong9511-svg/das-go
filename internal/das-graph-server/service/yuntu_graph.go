package service

import (
	"bytes"
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"io"
	"net/http"
	"time"
)

// 构造请求参数
type usfConvertRequest struct {
	Compress         bool   `json:"compress"`
	GzipAndBase64Usf string `json:"gzipAndBase64Usf"`
	ReturnCim        bool   `json:"returnCim"`
	ReturnSvg        bool   `json:"returnSvg"`
}
type usfConvertData struct {
	CimStr string `json:"cimStr"`
	SvgStr string `json:"svgStr"`
}

// 调用 USF 转换 API
func callUSFConvertAPI(reqBody *usfConvertRequest) (*usfConvertData, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", "http://192.168.52.184:30110/graphicsserver/cimTrans/v2/generateCim", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("tenantcode", "hb")
	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// USFConvertResponse 外部响应结构
	respStruct := struct {
		Code     int            `json:"code"`
		Data     usfConvertData `json:"data"`
		DateTime string         `json:"dateTime"`
		DevMsg   string         `json:"devMsg"`
		Msg      string         `json:"msg"`
		Success  bool           `json:"success"`
	}{}

	if err := json.Unmarshal(body, &respStruct); err != nil {
		return nil, err
	}
	if respStruct.Code != 200 {
		return nil, errors.New(respStruct.Msg)
	}
	return &respStruct.Data, nil
}
func callYunTuDrawBatchAPI(args []*api.DrawBatchReq) ([]*api.DrawBatchResp, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(args)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", "http://192.168.52.184:30110/graphicsserver/autoDraw/drawBatch", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("tenantcode", "hb")
	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	respStruct := struct {
		Code     int                  `json:"code"`
		Data     []*api.DrawBatchResp `json:"data"`
		DateTime string               `json:"dateTime"`
		DevMsg   string               `json:"devMsg"`
		Msg      string               `json:"msg"`
		Success  bool                 `json:"success"`
	}{}
	if err := json.Unmarshal(body, &respStruct); err != nil {
		return nil, errors.WithStack(err)
	}
	if respStruct.Code != 200 {
		return nil, errors.New(respStruct.Msg)
	}
	return respStruct.Data, nil
}
