package service

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/errcode"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/collection"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// FaultRecoveryService 故障定位/恢复服务接口。
//
// 用于故障区域识别、上游/下游开关定位、馈线影响范围分析等故障处理业务。
type FaultRecoveryService interface {
	// QueryBreakerByGraphId 查询指定图中所有断路器（按 MRID 分组）。
	QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)

	// QueryRelationshipOfSwitchByGraphId 查询指定图中开关之间的拓扑关系。
	QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) (*api.TopoRelationshipDTO, error)

	// SearchFaultUpstreamBreakerByIdV2 根据节点 ID 查找上游故障断路器（仅返回第一个）。
	SearchFaultUpstreamBreakerByIdV2(ctx context.Context, id string) (*api.SwitchDTO, error)

	// SearchFaultUpstreamBreakerById 根据图 ID + 节点 ID 查找上游故障断路器列表。
	SearchFaultUpstreamBreakerById(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error)

	// QueryLowVoltageSwitchByFaultAreaSwitchId 查询故障区域开关下的低压开关列表。
	QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, graphId string, switchId string) ([]*api.SwitchDTO, error)

	// QueryNodeByIds 根据节点 ID 集合批量查询节点 DTO。
	QueryNodeByIds(ctx context.Context, ids []string) ([]*api.NodeDTO, error)

	// SearchFaultDownstreamLinkSwitchById 查找下游联络开关（单 ID 入口）。
	SearchFaultDownstreamLinkSwitchById(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error)

	// QuerySwitchByGraphId 查询图中所有开关（按 MRID 分组）。
	QuerySwitchByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)

	// SearchFaultUpstreamOpenSwitchById 查找上游常开开关列表。
	SearchFaultUpstreamOpenSwitchById(ctx context.Context, id string) ([]*api.SwitchDTO, error)

	// SearchFaultAreaSwitchBySwitchId 查找故障区域内的所有开关。
	SearchFaultAreaSwitchBySwitchId(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error)

	// SearchFaultDownstreamLinkSwitchMapBySwitchDTOList 批量查找下游联络开关及其与原开关的映射关系。
	// TODO(S2.3): 当前实现是循环 Cypher（N+1），需评估 UNWIND 改造的业务等价性。
	SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string, ids []string) (*api.TopoRelationshipDTO, error)

	// QuerySingleNode 查询单个节点。
	QuerySingleNode(ctx context.Context, id string) (*api.NodeDTO, error)

	// QueryBusbarSectionPathBySwitchId 查询从指定开关到母线的所有路径。
	QueryBusbarSectionPathBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.NodeDTO, error)

	// QueryAdjacentFaGraphAndFeederTopology 查询馈线相邻的 FA 图与馈线拓扑映射。
	QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error)

	// QueryRelatedOpenSwitchBySwitchId 查找与指定开关相关的所有常开开关路径。
	QueryRelatedOpenSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.SwitchDTO, error)

	// QueryOneFeedRelatedBySwitchId 查询单条馈线与开关的关联拓扑数据。
	QueryOneFeedRelatedBySwitchId(ctx context.Context, feederId string, switchId string) (*api.GraphFaData, error)

	// QueryAllFeedRelatedBySwitchId 查询所有馈线与开关的关联拓扑数据。
	QueryAllFeedRelatedBySwitchId(ctx context.Context, feedId string, switchId string) (*api.GraphFaData, error)

	// GetDeviceElectricSides 获取设备电气侧（电气方向识别）。
	GetDeviceElectricSides(ctx context.Context, graphId string, switchId string) ([]*api.DeviceElectricSide, error)

	// SearchFaultUpstreamSwitchListById 查找上游开关列表（不过滤路径闭合状态，返回路径上全部开关）。
	SearchFaultUpstreamSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error)

	// SearchFaultAreaSwitchListById 查找故障区域开关列表（无需图ID，按同图约束定位）。
	SearchFaultAreaSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error)

	// SearchFaultDownstreamLinkSwitchListById 查找下游联络开关列表（无需图ID，按同图约束定位，返回全部）。
	SearchFaultDownstreamLinkSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error)

	// SearchAroundSwitchById 搜索指定设备周边的开关。
	//
	// 从目标设备出发沿拓扑连接 BFS 扩散：碰到开关节点即收进结果且不再穿过它继续
	// 扩散（开关截停分支）；起点自身是开关时结果只有起点。
	// 对应 Java FaultServiceImpl.searchAroundSwitchById。
	SearchAroundSwitchById(ctx context.Context, id string) ([]*api.SwitchDTO, error)

	// QueryDownStreamACLineSegmentBySwitchId 查询指定开关下游的交流线段（终端）。
	// 对应Java: GraphOperationServiceImpl.queryDownStreamACLineSegmentBySwitchId
	QueryDownStreamACLineSegmentBySwitchId(ctx context.Context, graphId, switchId string) (*api.NodeDTO, error)
}

// faultRecoveryServiceImpl 故障恢复服务实现
type faultRecoveryServiceImpl struct {
	srv *Service
}

// NewFaultRecoveryService 创建新的故障恢复服务实例
func NewFaultRecoveryService(srv *Service) FaultRecoveryService {
	return &faultRecoveryServiceImpl{
		srv: srv,
	}
}
func (f *faultRecoveryServiceImpl) GetDeviceElectricSides(ctx context.Context, graphId string, switchId string) ([]*api.DeviceElectricSide, error) {
	return f.srv.TopoToolbox().GetDeviceElectricSides(ctx, graphId, switchId)
}

// QueryBreakerByGraphId 根据图ID查询断路器节点
func (f *faultRecoveryServiceImpl) QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error) {
	var result = make(map[string]map[string]string)
	query := "MATCH(n:Breaker)-[:FILE_TO]->(:FILE {id: $graphId}) RETURN n LIMIT 5000"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId}, nil)
	if err != nil {
		return nil, err
	}
	for queryResult.Next() {
		record := queryResult.Record()
		n, _ := record.Get("n")
		node, _ := convertToGraphNode(n)
		result[node.ID] = node.Properties
	}
	return result, nil
}
func (f *faultRecoveryServiceImpl) QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) (*api.TopoRelationshipDTO, error) {
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "graphId不能为空")
	}
	graph, err := f.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	var breakerNodes = make(map[string]*model.GraphNode)
	// 查找出出线开关
	for _, node := range graph.GraphNodes {
		// 对应Java过滤逻辑
		if node.Properties["type"] == "Breaker" &&
			node.Properties["PSRType"] == "PD_30500000" &&
			node.Properties["EquipmentContainer"] != "" &&
			strings.HasPrefix(node.Properties["EquipmentContainer"], "PD_30000000_") {
			breakerNodes[node.ID] = node
		}
	}
	if len(breakerNodes) == 0 {
		return &api.TopoRelationshipDTO{}, nil
	}
	var tmpResult = make(map[string]map[string]bool)
	for _, breakerNode := range breakerNodes {
		stack := collection.NewStack[string]()
		nodeToPreSwitchIdMap := make(map[string]string)
		stack.Push(breakerNode.ID)
		visited := make(map[string]struct{})
		for !stack.IsEmpty() {
			currentNodeId, _ := stack.Pop()
			currentNode := graph.GraphNodes[currentNodeId]
			currentPreSwitchNodeId := nodeToPreSwitchIdMap[currentNodeId]
			if _, exists := visited[currentNodeId]; !exists {
				visited[currentNodeId] = struct{}{}
				if currentNode.Type == "Breaker" || currentNode.Type == "LoadBreakSwitch" {
					// 排除出线开关自身
					if currentNode.ID != breakerNode.ID {
						if _, exists := tmpResult[currentPreSwitchNodeId]; !exists {
							tmpResult[currentPreSwitchNodeId] = map[string]bool{
								currentNode.ID: true,
							}
						} else {
							tmpResult[currentPreSwitchNodeId][currentNode.ID] = true
						}
					}
					if currentNode.GetProperty("normalOpen") == "true" {
						continue
					}
					currentPreSwitchNodeId = currentNodeId
				}
				for neighborId := range graph.AdjacencyList[currentNodeId] {
					if _, exists := visited[neighborId]; !exists {
						stack.Push(neighborId)
						nodeToPreSwitchIdMap[neighborId] = currentPreSwitchNodeId
					}

				}
			}
		}
	}
	nodes := make(map[string]*api.NodeDTO)
	for preSwitchNodeId, nodesIds := range tmpResult {
		preSwitchNode := graph.GraphNodes[preSwitchNodeId]
		nodes[preSwitchNode.ID] = &api.NodeDTO{
			ID:      preSwitchNode.ID,
			MRID:    preSwitchNode.Properties["mRID"],
			Name:    preSwitchNode.Name,
			Type:    preSwitchNode.Type,
			GraphID: graphId,
		}
		for nodeId := range nodesIds {
			node := graph.GraphNodes[nodeId]
			nodes[node.ID] = &api.NodeDTO{
				ID:      node.ID,
				MRID:    node.Properties["mRID"],
				Name:    node.Name,
				Type:    node.Type,
				GraphID: graphId,
			}
		}
	}
	return &api.TopoRelationshipDTO{Nodes: nodes, Relationship: tmpResult}, nil
}

func (f *faultRecoveryServiceImpl) SearchFaultUpstreamBreakerByIdV2(ctx context.Context, id string) (*api.SwitchDTO, error) {
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[故障定位] 开始 SearchFaultUpstreamBreakerByIdV2 id=%s", id)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[故障定位] 结束 SearchFaultUpstreamBreakerByIdV2 id=%s elapsed=%dms", id, time.Since(start).Milliseconds())
	}()
	query := "MATCH path = (a {id: $id})-[:Connect*]->(b:Breaker {PSRType:'PD_30500000'})\n" +
		"WHERE a.fileName=b.fileName AND ALL(node IN nodes(path) WHERE NOT EXISTS(node.normalOpen) OR (EXISTS(node.normalOpen) AND node.normalOpen = 'false'))\n" +
		"RETURN b"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
	if err != nil {
		return nil, err
	}
	if queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("b")
		node, _ := convertToGraphNode(b)
		return (&api.SwitchDTO{}).FromMap(node.Properties), nil
	}
	dasmiddleware.WarnfCtx(ctx, "[故障定位] 未找到上游断路器 id=%s", id)
	return nil, errors.WithCode(code.ErrBusinessCode, "未找到上游断路器")
}

// SearchFaultUpstreamBreakerById 根据图ID和开关ID查找上游故障断路器列表。
//
// 从目标开关出发查找通往变电站母线（BusbarSection 且 EquipmentContainer 以 PD_30000000_ 开头）
// 的最短路径，要求路径上所有节点均闭合（normalOpen 不存在或为 'false'），
// 返回路径上类型为 Breaker/LoadBreakSwitch 的开关（按节点 ID 去重，保持路径顺序）。
func (f *faultRecoveryServiceImpl) SearchFaultUpstreamBreakerById(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error) {
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "graphId不能为空")
	}
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	query := "MATCH (a {id: $id}), (b:BusbarSection)\n" +
		"WHERE a.fileName CONTAINS $graphId AND b.fileName CONTAINS $graphId AND b.EquipmentContainer STARTS WITH 'PD_30000000_'\n" +
		"WITH shortestPath((a)-[:Connect*1..200]->(b)) as path\n" +
		"WHERE ALL(node IN nodes(path) WHERE NOT EXISTS(node.normalOpen) OR (EXISTS(node.normalOpen) AND node.normalOpen = 'false'))\n" +
		"WITH nodes(path) AS pathNodes WITH [node IN pathNodes WHERE 'Switch' IN labels(node)] AS switchNodes RETURN switchNodes"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "id": id}, nil)
	if err != nil {
		return nil, err
	}
	result := make([]*api.SwitchDTO, 0)
	seen := make(map[string]struct{})
	if queryResult.Next() {
		record := queryResult.Record()
		switchNodes, _ := record.Get("switchNodes")
		nodeArr, ok := switchNodes.([]interface{})
		if !ok {
			return result, nil
		}
		for _, item := range nodeArr {
			node, err := convertToGraphNode(item)
			if err != nil {
				continue
			}
			if node.Type != "Breaker" && node.Type != "LoadBreakSwitch" {
				continue
			}
			if _, exists := seen[node.ID]; exists {
				continue
			}
			seen[node.ID] = struct{}{}
			result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
		}
	}
	return result, nil
}
func (f *faultRecoveryServiceImpl) QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, graphId string, switchId string) ([]*api.SwitchDTO, error) {
	query := "MATCH (a:Breaker {PSRType: 'PD_30500000'}),(b:EnergySource) WHERE a.fileName CONTAINS $graphId AND b.fileName CONTAINS $graphId \n" +
		" WITH shortestPath((a)-[:Connect*]->(b)) AS path WITH nodes(path) AS nodes WHERE any(node in nodes WHERE node.type='Breaker' AND node.id=$switchId) AND any(node IN nodes WHERE node.type='Breaker' AND node.BaseVoltage<>'PD_BaseVoltage_22')\n" +
		" RETURN DISTINCT last([node IN nodes WHERE node.type='Breaker' AND node.BaseVoltage<>'PD_BaseVoltage_22']) AS lowLevelBreaker"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"switchId": switchId, "graphId": graphId}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	if queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("lowLevelBreaker")
		node, _ := convertToGraphNode(b)
		result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) QuerySingleNode(ctx context.Context, id string) (*api.NodeDTO, error) {
	nodes, err := f.srv.TopoToolbox().GetGraphNodeByIds(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	if len(nodes) != 1 {
		return nil, errors.WithCode(code.ErrBusinessCode, "节点不存在")
	}
	node := nodes[id]
	return &api.NodeDTO{
		ID:      id,
		MRID:    node.Properties["mRID"],
		Name:    node.Name,
		Type:    node.Type,
		GraphID: node.GetProperty("fileName"),
	}, nil
}

func (f *faultRecoveryServiceImpl) QueryBusbarSectionPathBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.NodeDTO, error) {

	_ = ctx
	// 参数校验 等价 Assert.notBlank
	if switchId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关ID不能为空")
	}
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID不能为空")
	}

	cypher := `MATCH (n:Switch{id:$switchId}),(m:BusbarSection)
			WHERE m.EquipmentContainer STARTS WITH 'PD_30000000_' AND m.fileName CONTAINS $graphId
			WITH SHORTESTPATH((n)-[:Connect*1..200]->(m)) AS p
			WHERE p IS NOT NULL AND ALL(i IN range(1,length(p)) WHERE NOT exists(nodes(p)[i].open) OR nodes(p)[i].open='false')
			RETURN [n in nodes(p) WHERE n.type <> 'ConnectivityNode' | n] AS nodeList`

	params := map[string]interface{}{
		"switchId": switchId,
		"graphId":  graphId,
	}
	result, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(cypher, params, nil)
	if err != nil {
		return nil, err
	}

	var pathResult [][]*api.NodeDTO

	for result.Next() {
		record := result.Record()
		nodeListVal, exists := record.Get("nodeList")
		if !exists {
			continue
		}

		// 转换为图节点数组
		nodeArr, ok := nodeListVal.([]interface{})
		if !ok {
			log.Warnf("路径节点数据格式异常，跳过当前路径")
			continue
		}

		var dtoList []*api.NodeDTO
		for _, item := range nodeArr {
			node, err := convertToGraphNode(item)
			if err != nil {
				log.Errorf("路径中节点转换失败: %v", err)
				continue
			}
			dto := &api.NodeDTO{
				ID:      node.ID,
				Name:    node.Name,
				Type:    node.Type,
				MRID:    node.GetProperty("mRID"),
				GraphID: node.GetProperty("fileName"),
			}
			dtoList = append(dtoList, dto)
		}

		pathResult = append(pathResult, dtoList)
	}
	return pathResult, nil

}

// QueryDownStreamACLineSegmentBySwitchId 查询指定开关下游的交流线段（终端）。
// 对应Java: MATCH (a:BusbarSction), (b:ACLineSegment) WHERE a.fileName CONTAINS graphId
// AND a.fileName STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS graphId
// WITH SHORTESTPATH((a)-[:Connect*1..N]->(b)) AS path,b
// WHERE nodes(path)[LENGTH(path)-2].id=switchId RETURN b LIMIT 1
// 说明：Java侧母线标签写作 BusbarSction（疑似拼写笔误），Go侧图库统一使用 BusbarSection。
// 搜索深度对齐代码库中既有 SHORTESTPATH 用法，固定 200（对应Java ParamProvider.getSearchLength()）。
func (f *faultRecoveryServiceImpl) QueryDownStreamACLineSegmentBySwitchId(ctx context.Context, graphId, switchId string) (*api.NodeDTO, error) {
	_ = ctx
	if switchId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关ID不能为空")
	}
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID不能为空")
	}
	query := "MATCH (a:BusbarSection), (b:ACLineSegment)\n" +
		"WHERE a.fileName CONTAINS $graphId AND a.fileName STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS $graphId\n" +
		"WITH SHORTESTPATH((a)-[:Connect*1..200]->(b)) AS path,b\n" +
		"WHERE path IS NOT NULL AND nodes(path)[LENGTH(path)-2].id=$switchId\n" +
		"RETURN b LIMIT 1"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "switchId": switchId}, nil)
	if err != nil {
		return nil, err
	}
	if !queryResult.Next() {
		return nil, nil
	}
	record := queryResult.Record()
	b, _ := record.Get("b")
	node, err := convertToGraphNode(b)
	if err != nil {
		return nil, err
	}
	return &api.NodeDTO{
		ID:      node.ID,
		Name:    node.Name,
		Type:    node.Type,
		MRID:    node.GetProperty("mRID"),
		GraphID: node.GetProperty("fileName"),
	}, nil
}

func (f *faultRecoveryServiceImpl) QueryNodeByIds(ctx context.Context, ids []string) ([]*api.NodeDTO, error) {
	nodes, err := f.srv.TopoToolbox().GetGraphNodeByIds(ctx, ids)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.NodeDTO, 0)
	for _, node := range nodes {
		result = append(result, &api.NodeDTO{
			ID:      node.ID,
			MRID:    node.Properties["mRID"],
			Name:    node.Name,
			Type:    node.Type,
			GraphID: node.GetProperty("fileName"),
		})
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) SearchFaultDownstreamLinkSwitchById(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error) {
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[故障定位] 开始 SearchFaultDownstreamLinkSwitchById graphId=%s id=%s", graphId, id)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[故障定位] 结束 SearchFaultDownstreamLinkSwitchById graphId=%s id=%s elapsed=%dms", graphId, id, time.Since(start).Milliseconds())
	}()
	query := "MATCH (a:BusbarSection), (b:Breaker {normalOpen:'true', open:'true'})\n" +
		"WHERE a.fileName CONTAINS $graphId AND a.EquipmentContainer STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS $graphId \n" +
		"WITH shortestPath((a)-[:Connect*1..200]->(b)) as path,b\n" +
		"WHERE path IS NOT NULL AND ANY(n IN nodes(path) WHERE n.id=$id) AND single(n IN nodes(path) WHERE n.type='Breaker' AND n.normalOpen IS NOT NULL AND n.normalOpen = 'true')\n" +
		"RETURN DISTINCT b ORDER BY LENGTH(path) ASC"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	if queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("b")
		node, _ := convertToGraphNode(b)
		result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
	}
	if len(result) == 0 {
		dasmiddleware.WarnfCtx(ctx, "[故障定位] 未找到下游联络开关 graphId=%s id=%s", graphId, id)
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) QuerySwitchByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error) {
	query := "MATCH(n:Switch)-[:FILE_TO]->(:FILE {id: $graphId}) RETURN n LIMIT 5000"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId}, nil)
	if err != nil {
		return nil, err
	}
	var result = make(map[string]map[string]string)
	for queryResult.Next() {
		record := queryResult.Record()
		n, _ := record.Get("n")
		node, _ := convertToGraphNode(n)
		result[node.ID] = node.Properties
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) SearchFaultUpstreamOpenSwitchById(ctx context.Context, id string) ([]*api.SwitchDTO, error) {
	query := "MATCH path = (a {id: $id})-[:Connect*]->(b:Breaker {PSRType:'PD_30500000'})\n" +
		"WHERE a.fileName=b.fileName AND ALL(node IN nodes(path) WHERE NOT EXISTS(node.normalOpen) OR (EXISTS(node.normalOpen) AND node.normalOpen = 'false'))\n" +
		"WITH nodes(path) AS pathNodes WITH [node IN pathNodes WHERE 'Switch' IN labels(node)] AS switchNodes RETURN switchNodes"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	if queryResult.Next() {
		record := queryResult.Record()
		switchNodes, _ := record.Get("switchNodes")
		for _, node := range switchNodes.([]interface{}) {
			n, _ := convertToGraphNode(node)
			result = append(result, (&api.SwitchDTO{}).FromMap(n.Properties))
		}
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) SearchFaultAreaSwitchBySwitchId(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error) {
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关ID为空")
	}
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[故障定位] 开始 SearchFaultAreaSwitchBySwitchId graphId=%s id=%s", graphId, id)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[故障定位] 结束 SearchFaultAreaSwitchBySwitchId graphId=%s id=%s elapsed=%dms", graphId, id, time.Since(start).Milliseconds())
	}()
	// 对齐 Java searchFaultAreaSwitchBySwitchId：query1 按 id 直查，query2 沿母线最短路径找相邻开关，两结果合并、按 BaseVoltage=PD_BaseVoltage_22 过滤去重
	query1 := "MATCH (b {id: $id}) RETURN b"
	query2 := "MATCH (a:BusbarSection), (b) WHERE a.fileName CONTAINS $graphId AND a.EquipmentContainer STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS $graphId AND (b.type='Breaker' OR b.type='LoadBreakSwitch')\n" +
		"WITH SHORTESTPATH((a)-[:Connect*1..200]->(b)) as path\n" +
		"WHERE path IS NOT NULL WITH nodes(path) AS pathNodes\n" +
		"WITH [node IN pathNodes WHERE 'Breaker'=node.type OR 'LoadBreakSwitch'=node.type] AS breakerNodes\n" +
		"WHERE none(n in breakerNodes WHERE n.normalOpen IS NOT NULL AND n.normalOpen = 'true' AND n <> last(breakerNodes)) UNWIND range(0, size(breakerNodes) - 2) AS i\n" +
		"WITH breakerNodes[i] AS currentBreaker, breakerNodes[i + 1] AS b WHERE currentBreaker.id = $id RETURN b"
	var result = make([]*api.SwitchDTO, 0)
	seen := make(map[string]struct{})
	for _, query := range []string{query1, query2} {
		queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "id": id}, nil)
		if err != nil {
			return nil, err
		}
		for queryResult.Next() {
			record := queryResult.Record()
			b, ok := record.Get("b")
			if !ok {
				continue
			}
			node, err := convertToGraphNode(b)
			if err != nil || node == nil {
				continue
			}
			if node.Properties["BaseVoltage"] != "PD_BaseVoltage_22" {
				continue
			}
			nodeId := node.Properties["id"]
			if _, dup := seen[nodeId]; dup {
				continue
			}
			seen[nodeId] = struct{}{}
			result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
		}
	}
	return result, nil
}

// SearchFaultUpstreamSwitchListById 查找上游开关列表（不过滤路径闭合状态）
func (f *faultRecoveryServiceImpl) SearchFaultUpstreamSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error) {
	query := "MATCH path = (a {id: $id})-[:Connect*]->(b:Breaker {PSRType:'PD_30500000'})\n" +
		"WHERE a.fileName=b.fileName\n" +
		"WITH nodes(path) AS pathNodes WITH [node IN pathNodes WHERE 'Switch' IN labels(node)] AS switchNodes RETURN switchNodes"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	if queryResult.Next() {
		record := queryResult.Record()
		switchNodes, _ := record.Get("switchNodes")
		for _, node := range switchNodes.([]interface{}) {
			n, _ := convertToGraphNode(node)
			result = append(result, (&api.SwitchDTO{}).FromMap(n.Properties))
		}
	}
	return result, nil
}

// SearchFaultAreaSwitchListById 查找故障区域开关列表（按同图约束定位，返回全部记录）
func (f *faultRecoveryServiceImpl) SearchFaultAreaSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error) {
	query := "MATCH (a:BusbarSection), (b) WHERE a.fileName = b.fileName AND a.EquipmentContainer STARTS WITH 'PD_30000000_' AND (b.type='Breaker' OR b.type='LoadBreakSwitch')\n" +
		"WITH SHORTESTPATH((a)-[:Connect*1..200]->(b)) as path\n" +
		"WHERE path IS NOT NULL WITH nodes(path) AS pathNodes\n" +
		"WITH [node IN pathNodes WHERE 'Breaker'=node.type OR 'LoadBreakSwitch'=node.type] AS breakerNodes\n" +
		"WHERE none(n in breakerNodes WHERE n.normalOpen IS NOT NULL AND n.normalOpen = 'true' AND n <> last(breakerNodes)) UNWIND range(0, size(breakerNodes) - 2) AS i\n" +
		"WITH breakerNodes[i] AS currentBreaker, breakerNodes[i + 1] AS b WHERE currentBreaker.id = $id RETURN b"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	for queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("b")
		node, _ := convertToGraphNode(b)
		result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
	}
	return result, nil
}

// SearchFaultDownstreamLinkSwitchListById 查找下游联络开关列表（按同图约束定位，返回全部记录）
func (f *faultRecoveryServiceImpl) SearchFaultDownstreamLinkSwitchListById(ctx context.Context, id string) ([]*api.SwitchDTO, error) {
	query := "MATCH (a:BusbarSection), (b:Breaker {normalOpen:'true', open:'true'})\n" +
		"WHERE a.fileName = b.fileName AND a.EquipmentContainer STARTS WITH 'PD_30000000_'\n" +
		"WITH shortestPath((a)-[:Connect*1..200]->(b)) as path,b\n" +
		"WHERE path IS NOT NULL AND ANY(n IN nodes(path) WHERE n.id=$id) AND single(n IN nodes(path) WHERE n.type='Breaker' AND n.normalOpen IS NOT NULL AND n.normalOpen = 'true')\n" +
		"RETURN DISTINCT b ORDER BY LENGTH(path) ASC"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	for queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("b")
		node, _ := convertToGraphNode(b)
		result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
	}
	return result, nil
}

// SearchAroundSwitchById 搜索指定设备周边的开关（对齐 Java FaultServiceImpl.searchAroundSwitchById）。
func (f *faultRecoveryServiceImpl) SearchAroundSwitchById(ctx context.Context, id string) ([]*api.SwitchDTO, error) {
	// 查起点节点取 fileName（同图约束，等价 Java querySingleNode + node.get("fileName")）
	nodes, err := f.srv.TopoToolbox().GetGraphNodeByIds(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	startNode, exists := nodes[id]
	if !exists {
		return nil, errcode.New(errcode.GraphErrDeviceNotFound,
			bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false},
			bizerr.Params{"DeviceID": id})
	}
	// 本图全量邻接（等价 Java queryRelationship(:Connect, fileName=X)）
	graph, err := f.srv.TopoToolbox().QueryGraphById(ctx, startNode.GetProperty("fileName"), enums.LevelOne)
	if err != nil {
		return nil, err
	}
	return searchAroundSwitchesInGraph(graph, id), nil
}

// searchAroundSwitchesInGraph 在图邻接上 BFS 搜索起点周边的开关（纯图算法，便于单测）。
//
// 从 startID 出发扩散：碰到开关节点即收进结果且不再穿过它继续扩散（开关截停分支）。
// 起点不在邻接表中（无任何 Connect 连接）时返回空列表，
// 对齐 Java 的 map.containsKey(startNode) 判断（AdjacencyList 只含有连接关系的节点）。
// 邻居按 ID 排序扩散，保证结果顺序可复现（Java 依赖图库返回顺序，不保证稳定）。
func searchAroundSwitchesInGraph(graph *model.Graph, startID string) []*api.SwitchDTO {
	result := make([]*api.SwitchDTO, 0)
	if _, hasEdge := graph.AdjacencyList[startID]; !hasEdge {
		return result
	}
	visited := map[string]struct{}{startID: {}}
	queue := []string{startID}
	for len(queue) > 0 {
		currentID := queue[0]
		queue = queue[1:]
		if node := graph.GraphNodes[currentID]; node != nil && node.HasLabel("Switch") {
			result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
			continue // 开关截停，不继续扩散
		}
		for _, neighborID := range sortedAdjIDs(graph, currentID) {
			if _, seen := visited[neighborID]; seen {
				continue
			}
			visited[neighborID] = struct{}{}
			queue = append(queue, neighborID)
		}
	}
	return result
}

// sortedAdjIDs 返回节点邻接 ID 的有序切片（保证遍历顺序可复现）。
func sortedAdjIDs(graph *model.Graph, nodeID string) []string {
	neighbors, ok := graph.AdjacencyList[nodeID]
	if !ok {
		return nil
	}
	ids := make([]string, 0, len(neighbors))
	for id := range neighbors {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (f *faultRecoveryServiceImpl) SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string, ids []string) (*api.TopoRelationshipDTO, error) {
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[故障定位] 开始 SearchFaultDownstreamLinkSwitchMapBySwitchDTOList graphId=%s ids=%d", graphId, len(ids))
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[故障定位] 结束 SearchFaultDownstreamLinkSwitchMapBySwitchDTOList graphId=%s ids=%d elapsed=%dms", graphId, len(ids), time.Since(start).Milliseconds())
	}()
	var result = api.TopoRelationshipDTO{Nodes: make(map[string]*api.NodeDTO), Relationship: make(map[string]map[string]bool)}
	// TODO（S2.3 已知问题）：循环内 Cypher 是 N+1 模式。
	//   ids 长度决定 Cypher 调用次数。可改造为 UNWIND 一次查询，但 shortestPath + ANY 的 Cypher 改造
	//   需要仔细验证业务等价性（短路逻辑、最短路径选择可能因 id 顺序变化而变化）。
	//   暂不改，避免引入业务风险。如有性能问题建议优先做 benchmark 验证。
	for _, id := range ids {
		query := "MATCH (a:BusbarSection), (b:Breaker {normalOpen:'true', open:'true'})\n" +
			"WHERE a.fileName CONTAINS $graphId AND a.EquipmentContainer STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS $graphId\n" +
			"WITH shortestPath((a)-[:Connect*1..200]->(b)) as path,b\n" +
			"WHERE path IS NOT NULL AND ANY(n IN nodes(path) WHERE n.id=$id) AND single(n IN nodes(path) WHERE n.type='Breaker' AND n.normalOpen IS NOT NULL AND n.normalOpen = 'true')\n" +
			"RETURN DISTINCT b ORDER BY LENGTH(path) ASC"
		queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "id": id}, nil)
		if err != nil {
			return &api.TopoRelationshipDTO{}, err
		}
		if queryResult.Next() {
			record := queryResult.Record()
			b, _ := record.Get("b")
			node, _ := convertToGraphNode(b)
			result.Nodes[node.ID] = &api.NodeDTO{
				ID:      node.ID,
				MRID:    node.Properties["mRID"],
				Name:    node.Name,
				Type:    node.Type,
				GraphID: node.GetProperty("fileName"),
			}
			result.Relationship[node.ID] = make(map[string]bool)
			result.Relationship[node.ID][id] = true
		}
	}
	return &result, nil
}

func (f *faultRecoveryServiceImpl) QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error) {
	return f.srv.TopoToolbox().QueryAdjacentFaGraphAndFeederTopology(ctx, feederId)
}

func (f *faultRecoveryServiceImpl) QueryRelatedOpenSwitchBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.SwitchDTO, error) {
	graph, err := f.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询图数据失败(QueryGraphById): graphId=%s, err=%v", graphId, err)
	}
	graphTree := graph.ToGraphTree(nil)

	// 查找起始节点
	startNode := findNodeInTree(graphTree, switchId)
	if startNode == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到起始节点: switchId=%s", switchId)
	}
	// 获取所有路径
	allPaths := getAllPathsFromRootToLeaves(startNode)
	result := make([][]*api.SwitchDTO, 0, len(allPaths))

	// 遍历每条路径，类型转换
	for _, path := range allPaths {
		switchPath := make([]*api.SwitchDTO, 0, len(path))
		for _, node := range path {
			switchDTO := (&api.SwitchDTO{}).FromMap(node.Properties)
			switchPath = append(switchPath, switchDTO)
		}
		if len(switchPath) > 0 {
			result = append(result, switchPath)
		}
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) QueryOneFeedRelatedBySwitchId(ctx context.Context, feederId string, switchId string) (*api.GraphFaData, error) {
	graph, err := f.srv.TopoToolbox().QueryFeederConnectionTopology(ctx, feederId)
	if err != nil {
		return nil, err
	}
	graphTree := graph.ToGraphTree(nil)
	return f.buildGraphFaDataFromTree(graphTree, switchId)
}

func (f *faultRecoveryServiceImpl) QueryAllFeedRelatedBySwitchId(ctx context.Context, feederId string, switchId string) (*api.GraphFaData, error) {
	// 第一步：获取本馈线和所有关联馈线ID
	feeder, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(ctx, feederId)
	if err != nil {
		return nil, err
	}
	if feeder.MonitorGraph == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "当前馈线没有绑定馈线监视图")
	}
	adjacentFeeds, err := f.srv.TopoToolbox().QueryAdjacentFaGraphAndFeederTopology(ctx, feederId)
	if err != nil {
		return nil, err
	}
	allFeeders := make(map[string]struct{})
	allFeeders[feederId] = struct{}{}
	for _, feed := range adjacentFeeds {
		allFeeders[feed] = struct{}{}
	}
	// 第二步：使用queryAllFeederConnectionTopology一次性获取合并后的拓扑
	feederIdList := make([]string, 0, len(allFeeders))
	for fid := range allFeeders {
		feederIdList = append(feederIdList, fid)
	}
	//graph, err := f.srv.TopoToolbox().QueryAllFeederConnectionTopology(ctx, feederIdList)
	graph, err := f.srv.TopoToolbox().QueryGraphById(ctx, feeder.MonitorGraph, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	var nodeInFeeder = func(node *model.GraphNode) bool {
		fid := node.GetProperty("EquipmentBelongtoFeeder")
		if fid == "" {
			fid = node.GetProperty("EquipmentContainer")
		}
		if _, ok := allFeeders[fid]; ok {
			return true
		}
		return false
	}
	// 删除无效的连接关系
	var newAdjacencyList = make(map[string]map[string]struct{})
	for nodeId, neighborIds := range graph.AdjacencyList {
		node := graph.GraphNodes[nodeId]
		if node == nil {
			continue
		}
		// CN节点，母线，出线开关保留
		if node.Type == "ConnectivityNode" || node.IsOutputSwitch() || node.IsPowerSource() {
			newAdjacencyList[nodeId] = neighborIds
			continue
		}

		if nodeInFeeder(node) {
			newAdjacencyList[nodeId] = neighborIds
		}
	}
	graph.AdjacencyList = newAdjacencyList
	graphTree := graph.BuildTreeFromStartNode(switchId, nil)
	return f.buildGraphFaDataFromTree(graphTree, switchId)
}

// PrintTree 打印树的遍历结构（用于调试）
func PrintTree(tree []*model.GraphTreeNode) {
	if len(tree) == 0 {
		fmt.Println("树为空")
		return
	}

	fmt.Println("========== 树形结构 ==========")
	for i, rootNode := range tree {
		fmt.Printf("根节点 %d:\n", i+1)
		printTreeNode(rootNode, "", true)
	}
	fmt.Println("================================")
}

// printTreeNode 递归打印树节点
func printTreeNode(node *model.GraphTreeNode, prefix string, isLast bool) {
	if node == nil {
		return
	}

	// 构建当前节点的显示前缀
	connector := "├── "
	if isLast {
		connector = "└── "
	}

	// 打印当前节点信息
	nodeInfo := fmt.Sprintf("[%s] %s (ID: %s)", node.Type, node.Name, node.ID)
	fmt.Printf("%s%s%s\n", prefix, connector, nodeInfo)

	// 构建子节点的前缀
	childPrefix := prefix
	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}

	// 递归打印子节点
	for i, child := range node.Children {
		isLastChild := (i == len(node.Children)-1)
		printTreeNode(child, childPrefix, isLastChild)
	}
}

// buildGraphFaDataFromTree 根据树形结构和开关ID构建GraphFaData
func (f *faultRecoveryServiceImpl) buildGraphFaDataFromTree(treeStructure []*model.GraphTreeNode, switchId string) (*api.GraphFaData, error) {
	// 查找起始节点
	startNode := findNodeInTree(treeStructure, switchId)
	if startNode == nil {
		return nil, nil
	}

	// 获取所有路径
	allPaths := getAllPathsFromRootToLeaves(startNode)

	// 转换为SwitchDTO列表
	var result [][]*api.SwitchDTO
	for _, path := range allPaths {
		var switchPath []*api.SwitchDTO
		for _, nodeTreeDTO := range path {
			switchDTO := (&api.SwitchDTO{}).FromMap(nodeTreeDTO.Properties)
			switchPath = append(switchPath, switchDTO)
		}
		if len(switchPath) > 0 {
			result = append(result, switchPath)
		}
	}

	// 构建邻接表和父节点映射
	adjacencyMap := make(map[*api.SwitchDTO]map[*api.SwitchDTO]struct{})
	parentMap := make(map[*api.SwitchDTO]*api.SwitchDTO)

	for _, list := range result {
		if list == nil || len(list) < 2 {
			continue
		}

		for i := 0; i < len(list)-1; i++ {
			current := list[i]
			next := list[i+1]

			// 填充邻接表（子节点列表）
			if _, exists := adjacencyMap[current]; !exists {
				adjacencyMap[current] = make(map[*api.SwitchDTO]struct{})
			}
			adjacencyMap[current][next] = struct{}{}

			// 填充父节点映射（子节点 -> 父节点）
			parentMap[next] = current
		}
	}
	var nodes = make(map[string]*api.SwitchDTO)
	adjacencyIdMap := make(map[string]map[string]struct{})
	for node, neighbors := range adjacencyMap {
		nodes[node.ID] = node
		if _, exists := adjacencyIdMap[node.ID]; !exists {
			adjacencyIdMap[node.ID] = make(map[string]struct{})
		}
		for neighbor := range neighbors {
			adjacencyIdMap[node.ID][neighbor.ID] = struct{}{}
			nodes[neighbor.ID] = neighbor
		}
	}
	parentIdMap := make(map[string]string)
	for node, parent := range parentMap {
		parentIdMap[node.ID] = parent.ID
		nodes[node.ID] = node
		nodes[parent.ID] = parent
	}
	data := &api.GraphFaData{
		Nodes:        nodes,
		AdjacencyMap: adjacencyIdMap,
		ParentMap:    parentIdMap,
	}
	return data, nil
}

// findNodeInTree 在树中查找节点
func findNodeInTree(tree []*model.GraphTreeNode, nodeId string) *model.GraphTreeNode {
	for _, node := range tree {
		if node.ID == nodeId {
			return node
		}

		// 递归在子节点中查找
		found := findNodeInTree(node.Children, nodeId)
		if found != nil {
			return found
		}
	}
	return nil
}

// getAllPathsFromRootToLeaves 获取从根节点到叶子节点的所有路径
func getAllPathsFromRootToLeaves(startNode *model.GraphTreeNode) [][]*model.GraphTreeNode {
	if startNode == nil {
		return nil
	}

	var allPaths [][]*model.GraphTreeNode
	var currentPath []*model.GraphTreeNode

	dfsFindPaths(startNode, &allPaths, &currentPath)

	return allPaths
}

// dfsFindPaths 使用深度优先搜索查找所有路径
func dfsFindPaths(currentNode *model.GraphTreeNode, allPaths *[][]*model.GraphTreeNode, currentPath *[]*model.GraphTreeNode) {
	// 将当前节点添加到路径
	*currentPath = append(*currentPath, currentNode)

	// 如果是叶子节点，将当前路径复制到结果中
	if len(currentNode.Children) == 0 {
		pathCopy := make([]*model.GraphTreeNode, len(*currentPath))
		copy(pathCopy, *currentPath)
		*allPaths = append(*allPaths, pathCopy)
	} else {
		// 递归处理子节点
		for _, child := range currentNode.Children {
			dfsFindPaths(child, allPaths, currentPath)
		}
	}

	// 回溯，移除当前节点
	*currentPath = (*currentPath)[:len(*currentPath)-1]
}
