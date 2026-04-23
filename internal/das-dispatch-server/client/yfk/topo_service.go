package yfk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// topoService 拓扑服务实现
type topoService struct {
	httpClient *http.Client
	addr       string
}

// QueryOutputSwitchByFeederId 根据馈线ID查询出线开关
func (s *topoService) QueryOutputSwitchByFeederId(feederId string) (*api.SwitchDTO, error) {
	reqBody := map[string]string{
		"feederId": feederId,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/fault/queryOutputSwitchByFeederId", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[*api.SwitchDTO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryRelationShipByGraphId 根据图形ID查询关系
func (s *topoService) QueryRelationShipByGraphId(graphId, snapName string) (*api.TreeNodeDTO, error) {
	// 构造请求参数
	params := url.Values{}
	params.Set("graphId", graphId)
	if snapName != "" {
		params.Set("snapName", snapName)
	}

	fullURL := fmt.Sprintf("%s/topo/queryRelationShipByGraphId?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[*api.TreeNodeDTO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryRelatedSwitchByTransformerId 根据变压器查找直接关联的开关
func (s *topoService) QueryRelatedSwitchByTransformerId(transformerId string) (*api.SwitchDTO, error) {
	// 构造请求参数
	params := url.Values{}
	params.Set("transformerId", transformerId)

	fullURL := fmt.Sprintf("%s/topo/queryRelatedSwitchByTransformerId?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[*api.SwitchDTO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
