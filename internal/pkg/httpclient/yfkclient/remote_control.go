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

type remoteControlClient struct {
	*baseClient
	addr string
}

func newRemoteControl(c *baseClient) httpclient.RemoteControlService {
	return &remoteControlClient{
		baseClient: c,
		addr:       c.addr + "/config/gxjc/control",
	}
}

func (c *remoteControlClient) SendYkCmd(ctx context.Context, ctrlReqInfo *model.CtrlReqInfo) (string, error) {
	jsonData, err := json.Marshal(ctrlReqInfo)
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/sendYkCmd", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return data, nil
}

func (c *remoteControlClient) SendPwYkCmd(ctx context.Context, ctrlReqInfo *model.CtrlReqInfo) (string, error) {
	jsonData, err := json.Marshal(ctrlReqInfo)
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/sendPwYkCmd", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return data, nil
}

func (c *remoteControlClient) SendPwParamCmd(ctx context.Context, paramReqInfo *model.PWParamReqInfo) (string, error) {
	jsonData, err := json.Marshal(paramReqInfo)
	if err != nil {
		return "", errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/sendPWParamCmd", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return data, nil
}
