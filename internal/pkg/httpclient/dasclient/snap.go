package dasclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// SnapService 拓扑快照服务客户端（对应Java snapDubbo，服务提供方为拓扑图形服务）
// ExportSnapGraphToFile 下游约定路径 /snap/exportSnapGraphToFile，待下游服务补齐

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
