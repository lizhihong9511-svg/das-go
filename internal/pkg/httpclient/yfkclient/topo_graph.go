package yfkclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/spf13/viper"
)

type topoGraphClient struct {
	*baseClient
	addr string
}

func newTopoGraph(c *baseClient) httpclient.TopoGraphService {
	return &topoGraphClient{
		baseClient: c,
		addr:       viper.GetString("client.das-graph-server.http.base-path"),
	}
}

func (c *topoGraphClient) GetGraphInfoByGraphId(ctx context.Context, graphId string) (*api.TopoGraphVO, error) {
	fullURL := fmt.Sprintf("%s/topoGraph/getGraphInfoByGraphId?graphId=%s", c.addr, graphId)
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	prepareInternalRequest(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	var responseData struct {
		Code    int              `json:"statusCode"`
		Msg     string           `json:"message"`
		Data    *api.TopoGraphVO `json:"data"`
		Success bool             `json:"success"`
	}

	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return nil, errors.WithStack(err)
	}
	if responseData.Code != 200 {
		errMsg := responseData.Msg
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		remote := bizerr.NewRemote(resp, req, responseData.Code, errMsg, "das-graph-server", false)
		if responseData.Msg == "" {
			// The fallback text is generated here, independently of downstream metadata.
			remote.Language = locale.Chinese
		}
		return nil, remote
	}
	return responseData.Data, nil
}
