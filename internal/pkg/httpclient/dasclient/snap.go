package dasclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// SnapService 拓扑快照服务客户端（对应Java snapDubbo，服务提供方为拓扑图形服务）
// getSwitchIdsFromSnap/getSnapGraphFromFile/snapIslandColor 下游约定路径 /snap/*，待下游服务补齐

// SnapService 返回拓扑快照服务客户端
func (c *dasGraphClient) SnapService() httpclient.SnapService {
	return c
}

// ExportSnapGraphToFile 导出当前拓扑快照到文件
// graphId: 图ID
// 返回快照文件名（对应Java snapDubbo.exportSnapGraphToFile）
func (c *dasGraphClient) ExportSnapGraphToFile(ctx context.Context, graphId string) (string, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/snap/exportSnapGraphToFile?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[string](c.httpClient, req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return data, nil
}

// GetSwitchIdsFromSnap 获取快照中开关设备id列表（对应Java snapDubbo.getSwitchIdsFromSnap）
func (c *dasGraphClient) GetSwitchIdsFromSnap(ctx context.Context, snapName string) ([]string, error) {
	params := url.Values{}
	params.Set("snapName", snapName)
	fullURL := fmt.Sprintf("%s/snap/getSwitchIdsFromSnap?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetSnapGraphFromFile 读取快照图形（对应Java snapService.getSnapGraphFromFile）
func (c *dasGraphClient) GetSnapGraphFromFile(ctx context.Context, snapName string) (*api.SnapGraphDTO, error) {
	params := url.Values{}
	params.Set("snapName", snapName)
	fullURL := fmt.Sprintf("%s/snap/getSnapGraphFromFile?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.SnapGraphDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// SnapIslandColor 快照岛着色（对应Java colorDubbo.snapIslandColor）
func (c *dasGraphClient) SnapIslandColor(ctx context.Context, snapName string, yxData map[string]*api.DeviceYxData) ([]*api.IslandDTO, error) {
	reqBody := map[string]interface{}{
		"snapName": snapName,
		"yxData":   yxData,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/snap/snapIslandColor", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.IslandDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
