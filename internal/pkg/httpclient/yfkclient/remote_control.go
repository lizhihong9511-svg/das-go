package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

/**
 * @author wangshuo1
 * @time 2026/6/17 15:56
 * @desc
 * @version 1.0
 */

type remoteControl struct {
	*baseClient
	addr string
}

func newRemoteControl(c *baseClient) httpclient.RemoteControlService {
	return &remoteControl{
		baseClient: c,
		addr:       c.addr + "/config/gxjc/control",
	}
}

func (c *remoteControl) SendPwYkCmd(ctx context.Context, ctrlReqInfo *model.CtrlReqInfo) (string, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(ctrlReqInfo)
	if err != nil {
		return "发送遥控请求命令失败", err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/sendPwYkCmd", bytes.NewBuffer(jsonData))
	if err != nil {
		return "发送遥控请求命令失败", err
	}
	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "发送遥控请求命令失败", errors.WithStack(err)
	}
	return data, nil
}

// SendPwParamCmd 发送配网参数设置命令
func (c *remoteControl) SendPwParamCmd(ctx context.Context, paramReqInfo *model.PWParamReqInfo) (string, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(paramReqInfo)
	if err != nil {
		return "发送参数设置请求命令失败", err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/sendPWParamCmd", bytes.NewBuffer(jsonData))
	if err != nil {
		return "发送参数设置请求命令失败", err
	}
	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "发送参数设置请求命令失败", errors.WithStack(err)
	}
	return data, nil
}