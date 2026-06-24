package service

import (
	"context"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/collection"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

type FaultRecoveryService interface {
	QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)
	QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) (*api.TopoRelationshipDTO, error)
	SearchFaultUpstreamBreakerById(ctx context.Context, id string) (*api.SwitchDTO, error)
	QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, graphId string, switchId string) ([]*api.SwitchDTO, error)
	QueryNodeByIds(ctx context.Context, ids []string) ([]*api.NodeDTO, error)
	SearchFaultDownstreamLinkSwitchById(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error)
	QuerySwitchByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)
	SearchFaultUpstreamOpenSwitchById(ctx context.Context, id string) ([]*api.SwitchDTO, error)
	SearchFaultAreaSwitchBySwitchId(ctx context.Context, graphId string, id string) ([]*api.SwitchDTO, error)
	SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string, ids []string) (*api.TopoRelationshipDTO, error)
	QuerySingleNode(ctx context.Context, id string) (*api.NodeDTO, error)
	QueryBusbarSectionPathBySwitchId(ctx context.Context, graphId, switchId string) ([][]*api.NodeDTO, error)

	QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error)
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

func (f *faultRecoveryServiceImpl) SearchFaultUpstreamBreakerById(ctx context.Context, id string) (*api.SwitchDTO, error) {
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
	return nil, errors.WithCode(code.ErrBusinessCode, "未找到上游断路器")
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
	query := "MATCH (a:BusbarSection), (b) WHERE a.fileName CONTAINS $graphId AND a.EquipmentContainer STARTS WITH 'PD_30000000_' AND b.fileName CONTAINS $graphId AND (b.type='Breaker' OR b.type='LoadBreakSwitch')\n" +
		"WITH SHORTESTPATH((a)-[:Connect*1..200]->(b)) as path\n" +
		"WHERE path IS NOT NULL WITH nodes(path) AS pathNodes\n" +
		"WITH [node IN pathNodes WHERE 'Breaker'=node.type OR 'LoadBreakSwitch'=node.type] AS breakerNodes\n" +
		"WHERE none(n in breakerNodes WHERE n.normalOpen IS NOT NULL AND n.normalOpen = 'true' AND n <> last(breakerNodes)) UNWIND range(0, size(breakerNodes) - 2) AS i\n" +
		"WITH breakerNodes[i] AS currentBreaker, breakerNodes[i + 1] AS b WHERE currentBreaker.id = $id RETURN b"
	queryResult, err := f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"graphId": graphId, "id": id}, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	if queryResult.Empty() {
		query = "MATCH (b:GRAPH_NODE {id: $id}) RETURN b"
		queryResult, err = f.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"id": id}, nil)
		if err != nil {
			return nil, err
		}
	}
	if queryResult.Next() {
		record := queryResult.Record()
		b, _ := record.Get("b")
		node, _ := convertToGraphNode(b)
		result = append(result, (&api.SwitchDTO{}).FromMap(node.Properties))
	}
	return result, nil
}

func (f *faultRecoveryServiceImpl) SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx context.Context, graphId string, ids []string) (*api.TopoRelationshipDTO, error) {
	var result = api.TopoRelationshipDTO{Nodes: make(map[string]*api.NodeDTO), Relationship: make(map[string]map[string]bool)}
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
	feeder, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(feederId)
	if err != nil {
		return nil, err
	}
	if feeder.MonitorGraph == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "当前馈线没有绑定馈线监视图")
	}
	graph, err := f.srv.TopoToolbox().QueryGraphById(ctx, feeder.MonitorGraph, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	// 找出所有的联络开关
	linkNodes := make([]*model.GraphNode, 0)
	for _, node := range graph.GraphNodes {
		if node.IsLinkedSwitch() {
			linkNodes = append(linkNodes, node)
		}
	}
	// 找出联络开关量测的连接设备节点
	var feederIds = make(map[string]struct{}, 0)
	for _, linkNode := range linkNodes {
		paths := graph.FindShortestPaths(
			linkNode.ID,
			nil,
			func(*model.GraphNode, []*model.GraphNode) bool {
				return false
			},
			converter.IntPtr(3),
			converter.IntPtr(-1),
		)
		// 联络开关 -> CN节点 -> 设备节点
		for _, path := range paths {
			if len(path) != 3 {
				continue
			}
			node := path[2]
			if node.GetProperty("EquipmentBelongtoFeeder") != "" {
				feederIds[node.GetProperty("EquipmentBelongtoFeeder")] = struct{}{}
			} else if node.GetProperty("EquipmentContainer") != "" {
				feederIds[node.GetProperty("EquipmentContainer")] = struct{}{}
			}
		}
	}
	var feeders = make([]string, 0)
	for id := range feederIds {
		feeders = append(feeders, id)
	}
	feederNodes, err := f.srv.TopoToolbox().GetGraphNodeByIds(ctx, feeders)
	if err != nil {
		return nil, err
	}
	var result = make(map[string]string, 0)
	for _, feederNode := range feederNodes {
		if feeder.MonitorGraph == feederNode.GetProperty("mainFeederGraphId") {
			continue
		}
		if feederNode.GetProperty("mainFeederGraphId") == "" {
			continue
		}
		result[feederNode.GetProperty("mainFeederGraphId")] = feederNode.ID
	}
	return result, nil
}
