package dasclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/spf13/viper"
)

type dasGraphClient struct {
	addr       string
	httpClient *http.Client
}

func NewDasGraphHttpClient() httpclient.DasGraphClient {
	log.Debugf("NewDasGraphHttpClient.addr: %s", viper.GetString("client.das-graph-server.http.base-path"))
	return &dasGraphClient{
		addr: viper.GetString("client.das-graph-server.http.base-path"),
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

func (c *dasGraphClient) TopoAnalysisService() httpclient.TopoAnalysisService {
	return c
}

func (c *dasGraphClient) GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/gda/getRunMode?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.RunModeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
func (c *dasGraphClient) QueryOutputSwitchByFeederId(ctx context.Context, feederId string) (*api.NodeDTO, error) {
	params := url.Values{}
	params.Set("feederId", feederId)
	fullURL := fmt.Sprintf("%s/fault/queryOutputSwitchByFeederId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryAllOutputSwitchBusbarSectionPairMap(ctx context.Context) (*api.OutputSwitchBusbarSectionPair, error) {
	fullURL := fmt.Sprintf("%s/fault/queryAllOutputSwitchBusbarSectionPairMap", c.addr)
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.OutputSwitchBusbarSectionPair](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
func (c *dasGraphClient) QueryAllOutputSwitchList(ctx context.Context) ([]*api.SwitchDTO, error) {
	fullURL := fmt.Sprintf("%s/fault/queryAllOutputSwitchList", c.addr)
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryRelationShipByGraphId(ctx context.Context, graphId, outputBreakerId string) (*api.TreeNodeDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	if outputBreakerId != "" {
		params.Set("outputBreakerId", outputBreakerId)
	}
	fullURL := fmt.Sprintf("%s/balance/queryRelationShipByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.TreeNodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryAssetKindMapByGraphId(ctx context.Context, graphId string) (map[string]string, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/balance/queryAssetKindMapByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[map[string]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryRelationShipMapByGraphId(ctx context.Context, graphId string) (map[string][]map[string]string, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/balance/queryRelationShipMapByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[map[string][]map[string]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryBreakerByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[map[string]map[string]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) ([]*api.SwitchRelationship, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryRelationshipOfSwitchByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	topoData, err := executeHttpRequest[*api.TopoRelationshipDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if topoData == nil || len(topoData.Relationship) == 0 {
		return nil, nil
	}
	var result []*api.SwitchRelationship
	for parentId, childrenMap := range topoData.Relationship {
		parent := topoData.Nodes[parentId]
		if parent == nil {
			continue
		}
		var children []*api.NodeDTO
		for childId := range childrenMap {
			if child := topoData.Nodes[childId]; child != nil {
				children = append(children, child)
			}
		}
		result = append(result, &api.SwitchRelationship{
			Parent:   parent,
			Children: children,
		})
	}
	return result, nil
}

func (c *dasGraphClient) SearchFaultUpstreamBreakerById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("id", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/searchFaultUpstreamBreakerById?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, switchId, graphId string) ([]*api.SwitchDTO, error) {
	params := url.Values{}
	params.Set("switchId", switchId)
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryLowVoltageSwitchByFaultAreaSwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QuerySingleNode(ctx context.Context, id string) (*api.NodeDTO, error) {
	params := url.Values{}
	params.Set("id", id)
	fullURL := fmt.Sprintf("%s/faultRecovery/querySingleNode?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) SearchFaultAreaSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/searchFaultAreaSwitchBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) SearchFaultDownstreamLinkSwitchById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("id", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/searchFaultDownstreamLinkSwitchById?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string, switchDTOList []api.SwitchDTO) (map[*api.SwitchDTO][]*api.SwitchDTO, error) {
	ids := make([]string, len(switchDTOList))
	for i, s := range switchDTOList {
		ids[i] = s.ID
	}
	body := map[string]interface{}{
		"ids":     ids,
		"graphId": graphId,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	fullURL := fmt.Sprintf("%s/faultRecovery/searchFaultDownstreamLinkSwitchMapBySwitchDTOList", c.addr)
	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	topoData, err := executeHttpRequest[*api.TopoRelationshipDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if topoData == nil || len(topoData.Relationship) == 0 {
		return nil, nil
	}
	queriedMap := make(map[string]*api.SwitchDTO, len(switchDTOList))
	for i := range switchDTOList {
		queriedMap[switchDTOList[i].ID] = &switchDTOList[i]
	}

	linkMap := make(map[string]*api.SwitchDTO, len(topoData.Nodes))
	for id, node := range topoData.Nodes {
		if node != nil {
			linkMap[id] = &api.SwitchDTO{
				ID:   node.ID,
				Name: node.Name,
				Type: node.Type,
				MRID: node.MRID,
			}
		}
	}

	result := make(map[*api.SwitchDTO][]*api.SwitchDTO)
	for linkId, queriedIds := range topoData.Relationship {
		link := linkMap[linkId]
		if link == nil {
			continue
		}
		for queriedId := range queriedIds {
			parent := queriedMap[queriedId]
			if parent == nil {
				continue
			}
			result[parent] = append(result[parent], link)
		}
	}
	return result, nil
}

func (c *dasGraphClient) SearchFaultUpstreamOpenSwitchById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error) {
	_ = graphId
	params := url.Values{}
	params.Set("id", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/searchFaultUpstreamOpenSwitchById?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QuerySwitchByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/faultRecovery/querySwitchByGraphId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[map[string]map[string]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryRelatedOpenSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.SwitchDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryRelatedOpenSwitchBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[][]*api.SwitchDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryBusbarSectionPathBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.NodeDTO, error) {

	params := url.Values{}
	params.Set("switchId", switchId)
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryBusbarSectionPathBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[][]*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryOneFeedRelatedBySwitchId(ctx context.Context, feederId, switchId string) (*api.GraphFaData, error) {
	params := url.Values{}
	params.Set("feederId", feederId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryOneFeedRelatedBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.GraphFaData](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryAllFeedRelatedBySwitchId(ctx context.Context, feederId, switchId string) (*api.GraphFaData, error) {
	params := url.Values{}
	params.Set("feederId", feederId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryAllFeedRelatedBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.GraphFaData](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryFeederByOutputSwitchId(ctx context.Context, outputSwitchId string) (*api.FeederDTO, error) {
	params := url.Values{}
	params.Set("outputSwitchId", outputSwitchId)
	fullURL := fmt.Sprintf("%s/fault/queryFeederByOutputSwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.FeederDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil

}
func (c *dasGraphClient) QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error) {
	params := url.Values{}
	params.Set("feederId", feederId)
	fullURL := fmt.Sprintf("%s/fault/queryAdjacentFaGraphAndFeederTopology?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[map[string]string](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) QueryNodeMapByIds(ctx context.Context, ids []string) (map[string]*api.NodeDTO, error) {
	body := map[string]interface{}{
		"ids": ids,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	fullURL := fmt.Sprintf("%s/faultRecovery/queryNodeByIds", c.addr)
	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	result := make(map[string]*api.NodeDTO)
	for _, node := range data {
		if node != nil {
			result[node.ID] = node
		}
	}
	return result, nil
}

func (c *dasGraphClient) GetDeviceElectricSides(ctx context.Context, graphId, switchId string) ([]*api.DeviceElectricSide, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/getDeviceElectricSides?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.DeviceElectricSide](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
func (c *dasGraphClient) QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) ([]*api.NodeDTO, error) {
	params := url.Values{}
	params.Set("transformerId", transformerId)
	fullURL := fmt.Sprintf("%s/balance/queryRelatedSwitchByTransformerId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *dasGraphClient) OrderNearestTransformerList(ctx context.Context, deviceId string, transformerIds []string) ([]*api.BalanceRespDTO, error) {
	body := map[string]interface{}{
		"deviceId":       deviceId,
		"transformerIds": transformerIds,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	fullURL := fmt.Sprintf("%s/balance/orderNearestTransformerList", c.addr)
	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.BalanceRespDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryDownStreamACLineSegmentBySwitchId 查询指定开关下游的交流线段（终端）
// 对应Java: GraphOperationServiceImpl.queryDownStreamACLineSegmentBySwitchId
func (c *dasGraphClient) QueryDownStreamACLineSegmentBySwitchId(ctx context.Context, graphId, switchId string) (*api.NodeDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	params.Set("switchId", switchId)
	fullURL := fmt.Sprintf("%s/faultRecovery/queryDownStreamACLineSegmentBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.NodeDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryOutputSwitchTopoTree 查询出线开关拓扑树
func (c *dasGraphClient) QueryOutputSwitchTopoTree(ctx context.Context, graphId string) (*api.TopoTreeResponseDTO, error) {
	params := url.Values{}
	params.Set("graphId", graphId)
	fullURL := fmt.Sprintf("%s/topoTree/queryDownStreamACLineSegmentBySwitchId?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[*api.TopoTreeResponseDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// executeHttpRequest 发送HTTP请求并根据泛型类型序列化响应数据
// 使用 json.Decoder 流式解析，减少大 JSON 的内存占用
func executeHttpRequest[T any](c *http.Client, req *http.Request) (T, error) {
	var result T
	locale.PrepareInternalRequest(req)
	if rid := dasmiddleware.GetRequestID(req.Context()); rid != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, rid)
	}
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

	var responseData struct {
		Code    int    `json:"statusCode"`
		Msg     string `json:"message"`
		Data    T      `json:"data"`
		Success bool   `json:"success"`
	}

	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return result, err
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
		return result, remote
	}
	return responseData.Data, nil
}
