package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/FalkorDB/falkordb-go/v2"
	"sort"
	"strings"
)

type TopoAnalysisService interface {
	IslandColor(ctx context.Context, graphId string) ([]*api.IslandDTO, error)
	GetPSRTypeMap(ctx context.Context) (map[string]*api.PSRTypeDTO, error)
	GetEquipmentContainerMap(ctx context.Context) (map[string]map[string]string, error)
	QueryNode(ctx context.Context, graphId string, label string) ([]map[string]string, error)
	PowerTrace(ctx context.Context, id string, graphId string) ([]*api.NodeDTO, error)
	GetSubstationList(ctx context.Context, fileName string) ([]*api.NodeDTO, error)
	GetFeederSupplyRangeColorByDeviceId(ctx context.Context, deviceId string) ([]*api.NodeDTO, error)
	GetPowerSupplyRangeColor(ctx context.Context, graphId string, stationId string) ([]*api.NodeDTO, error)
	QueryOutputSwitchByFeeder(ctx context.Context, feederId string) (*api.NodeDTO, error)
	GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error)
	QueryAllOutputSwitchBusbarSectionPairMap(ctx context.Context) (*api.OutputSwitchBusbarSectionPair, error)
	QueryAllOutputSwitchList(ctx context.Context) ([]*api.SwitchDTO, error)
	// QueryBreakerByGraphId 根据图形ID查询所有断路器节点
	QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error)
	// QueryRelationshipOfSwitchByGraphId 根据图形ID查询开关的上下游关系
	QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) ([]*api.SwitchRelationship, error)
	// SearchFaultUpstreamBreakerById 根据故障开关ID查找上游断路器
	SearchFaultUpstreamBreakerById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error)
	// QueryLowVoltageSwitchByFaultAreaSwitchId 根据故障区域开关ID查找低压进线侧开关
	QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, switchId, graphId string) ([]*api.SwitchDTO, error)
	// QuerySingleNode 根据属性查询单个节点
	QuerySingleNode(ctx context.Context, graphId string, propertyMap map[string]string) (*api.NodeDTO, error)
}

// TopoAnalysisService 拓扑分析服务
type topoAnalysisService struct {
	srv *Service
}

func (t *topoAnalysisService) QueryAllOutputSwitchList(ctx context.Context) ([]*api.SwitchDTO, error) {
	query := "MATCH (n:Switch{type:'Breaker',PSRType:'PD_30500000'}) WHERE n.EquipmentContainer STARTS WITH 'PD_30000000_' RETURN n LIMIT 5000"
	queryResult, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.SwitchDTO, 0)
	for queryResult.Next() {
		record := queryResult.Record()
		nodeValue, _ := record.Get("n")
		node, _ := convertToGraphNode(nodeValue)
		result = append(result, &api.SwitchDTO{
			ID:                        node.ID,
			MRID:                      node.GetProperty("mRID"),
			Type:                      node.Type,
			Name:                      node.Name,
			GraphID:                   node.GetProperty("fileName"),
			IsOpen:                    false,
			PsrTypeID:                 node.GetProperty("PSRType"),
			EquipmentContainerID:      node.GetProperty("EquipmentContainer"),
			EquipmentBelongtoFeederID: node.GetProperty("EquipmentBelongtoFeeder"),
			PointID:                   node.GetProperty("PointID"),
			PointTypeID:               node.GetProperty("PointTypeID"),
			IsNormalOpen:              node.GetProperty("normalOpen") == "true",
			Properties:                node.Properties,
		})
	}
	return result, nil
}

func (t *topoAnalysisService) QueryAllOutputSwitchBusbarSectionPairMap(ctx context.Context) (*api.OutputSwitchBusbarSectionPair, error) {
	_ = ctx
	query := "MATCH (n:Switch{type:'Breaker',PSRType:'PD_30500000'})-[:Connect]->(:ConnectivityNode)-[:Connect]->(m:BusbarSection) \n" +
		" WHERE n.EquipmentContainer STARTS WITH 'PD_30000000_' AND m.EquipmentContainer STARTS WITH 'PD_30000000_' RETURN n,m"
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}
	var outputSwitchBusbarSectionPair = &api.OutputSwitchBusbarSectionPair{
		Relationship: make(map[string]string),
		Nodes:        make(map[string]*api.NodeDTO),
	}
	for result.Next() {
		record := result.Record()
		nNodeValue, _ := record.Get("n")
		mNodeValue, _ := record.Get("m")
		n, _ := convertToGraphNode(nNodeValue)
		m, _ := convertToGraphNode(mNodeValue)
		outputSwitchBusbarSectionPair.Relationship[n.ID] = m.ID
		outputSwitchBusbarSectionPair.Nodes[n.ID] = &api.NodeDTO{ID: n.ID, Name: n.Name, Type: n.Type}
		outputSwitchBusbarSectionPair.Nodes[m.ID] = &api.NodeDTO{ID: m.ID, Name: m.Name, Type: m.Type}
	}
	return outputSwitchBusbarSectionPair, nil
}

// NewTopoAnalysisService 创建拓扑分析服务实例
func newTopoAnalysisService(srv *Service) TopoAnalysisService {
	return &topoAnalysisService{srv: srv}
}
func getStringValue(val interface{}, exists bool) string {
	if !exists || val == nil {
		return ""
	}
	if str, ok := val.(string); ok {
		return str
	}
	return fmt.Sprintf("%v", val)
}

// IslandColor 电气岛着色
func (t *topoAnalysisService) IslandColor(ctx context.Context, graphId string) ([]*api.IslandDTO, error) {
	// 获取完整的图结构
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	islands := t.performDfsPartition(graph)
	return t.assignElectricalProperties(islands), nil
}

// performDfsPartition 根据节点的连通性进行电气岛编号分组
// performDfsPartition 根据节点的连通性进行电气岛编号分组
func (t *topoAnalysisService) performDfsPartition(graph *model.Graph) map[int][]*model.GraphNode {
	if graph == nil || len(graph.GraphNodes) == 0 || len(graph.AdjacencyList) == 0 {
		return make(map[int][]*model.GraphNode)
	}

	// 1. 构建有效的邻接表：严格切断断开开关的连通性
	// 规则：只有当 u 和 v 都是闭合状态 (IsClosed() == true) 时，才建立双向边。
	// 只要任意一端是断开开关，该边直接丢弃，从而实现物理隔离。
	connectedGraph := make(map[*model.GraphNode][]*model.GraphNode)
	for nodeID, neighbors := range graph.AdjacencyList {
		node := graph.GraphNodes[nodeID]
		if node == nil {
			continue
		}

		validNeighbors := make([]*model.GraphNode, 0)
		for neighborID := range neighbors {
			neighborNode := graph.GraphNodes[neighborID]
			if neighborNode == nil || neighborNode == node {
				continue
			}
			// 【关键逻辑】：只有两端都闭合，才视为连通。
			// 如果 node 是断开开关，或者 neighborNode 是断开开关，条件不成立，边被丢弃。
			// 这确保了断开开关成为连通性的边界，BFS 无法跨越。
			if node.IsClosed() && neighborNode.IsClosed() {
				validNeighbors = append(validNeighbors, neighborNode)
			}
		}
		connectedGraph[node] = validNeighbors
	}

	// 2. 执行标准的连通分量分组 (BFS)
	nodeToIsland := make(map[*model.GraphNode]int)
	visited := make(map[*model.GraphNode]bool)
	currentIslandId := 0

	// 2.1 优先从 Breaker 开始遍历
	breakerList := make([]*model.GraphNode, 0)
	for _, node := range graph.GraphNodes {
		if node.Type == "Breaker" {
			breakerList = append(breakerList, node)
		}
	}

	for _, startNode := range breakerList {
		if !visited[startNode] {
			currentIslandId++
			t.bfsTraverse(startNode, connectedGraph, visited, nodeToIsland, currentIslandId)
		}
	}

	// 2.2 补全遍历：处理不含 Breaker 的孤立子网
	for _, node := range graph.GraphNodes {
		if !visited[node] {
			currentIslandId++
			t.bfsTraverse(node, connectedGraph, visited, nodeToIsland, currentIslandId)
		}
	}

	// 3. 后处理：将断开的开关标记为 -1
	// 由于在步骤 1 中已经切断了它们的连边，此时它们在 nodeToIsland 中要么是自己单独一个岛，
	// 要么是依附于其他未闭合逻辑的孤立点。
	// 现在统一将符合 "Switch" 且 "!IsClosed" 的节点 ID 强制设为 -1。
	for node := range nodeToIsland {
		if node.HasLabel("Switch") && !node.IsClosed() {
			nodeToIsland[node] = -1
		}
	}

	// 4. 分组输出
	result := make(map[int][]*model.GraphNode)
	for node, islandID := range nodeToIsland {
		result[islandID] = append(result[islandID], node)
	}

	return result
}

// bfsTraverse 执行广度优先搜索遍历
func (t *topoAnalysisService) bfsTraverse(startNode *model.GraphNode,
	graph map[*model.GraphNode][]*model.GraphNode,
	visited map[*model.GraphNode]bool,
	nodeToIsland map[*model.GraphNode]int,
	islandID int) {

	queue := []*model.GraphNode{startNode}
	visited[startNode] = true
	nodeToIsland[startNode] = islandID

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		neighbors, exists := graph[currentNode]
		if !exists {
			continue
		}

		for _, neighbor := range neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				nodeToIsland[neighbor] = islandID
				queue = append(queue, neighbor)
			}
		}
	}
}

// assignElectricalProperties 根据岛内的设备属性赋予电气属性
func (t *topoAnalysisService) assignElectricalProperties(islands map[int][]*model.GraphNode) []*api.IslandDTO {
	islandNodes := make(map[string]*api.IslandDTO)
	electricIslandNoSet := make(map[int]bool)
	groundDisconnecterIslandNoSet := make(map[int]bool)

	for islandNo, nodes := range islands {
		for _, node := range nodes {
			// 跳过连接节点和终端
			if node.Type == "ConnectivityNode" || node.Type == "Terminal" {
				continue
			}
			// 创建IslandDTO
			islandNode := &api.IslandDTO{
				IslandNo:    islandNo,
				ID:          node.ID,
				MRID:        node.GetProperty("mRID"),
				BaseVoltage: node.GetProperty("BaseVoltage"),
				Type:        node.Type,
				Name:        node.Name,
			}
			islandNodes[node.ID] = islandNode

			// 站内母线或发电机
			if node.IsPowerSource() || node.Type == "SynchronousMachine" {
				electricIslandNoSet[islandNo] = true
			}
			// 兼容变电站模型
			if node.ID != "" && strings.HasPrefix(node.ID, "BD") &&
				node.Type == "BusbarSection" &&
				node.GetProperty("BaseVoltage") == "BD_BaseVoltage_32" {
				electricIslandNoSet[islandNo] = true
			}
			// 接地刀闸是闭合的，将该接地刀闸所在的岛标号也标记为接地状态
			if node.Type == "GroundDisconnector" && node.IsClosed() {
				groundDisconnecterIslandNoSet[islandNo] = true
			}
		}
	}
	var result = make([]*api.IslandDTO, 0)
	for _, node := range islandNodes {
		no := node.IslandNo
		// 岛内存在一个节点设备，电气岛接地
		isGround := groundDisconnecterIslandNoSet[no]
		// 如果本身就是接地刀闸，那具有接地属性
		if node.Type == "GroundDisconnector" {
			isGround = true
		}
		// 岛内存在一个电源点，电气岛带电
		isElectric := electricIslandNoSet[no]
		if isElectric {
			if isGround {
				// 带电接地
				node.ElectricEnum = "ELECTRIC_GROUND"
			} else {
				// 带电不接地
				node.ElectricEnum = "ELECTRIC"
			}
		} else {
			if isGround {
				// 不带电接地
				node.ElectricEnum = "NOT_ELECTRIC_GROUND"
			} else {
				// 不带电不接地
				node.ElectricEnum = "NOT_ELECTRIC"
			}
		}
		result = append(result, node)
	}
	return t.sortIslandDTOs(result)
}

// SortIslandDTOs 对岛屿DTO列表进行排序
func (t *topoAnalysisService) sortIslandDTOs(islandDTOs []*api.IslandDTO) []*api.IslandDTO {
	// 定义ElectricEnum的排序优先级
	electricEnumPriority := map[string]int{
		"NOT_ELECTRIC_GROUND": 0, // 不带电接地
		"NOT_ELECTRIC":        1, // 不带电
		"ELECTRIC":            2, // 带电
		"ELECTRIC_GROUND":     3, // 带电接地
	}

	sort.Slice(islandDTOs, func(i, j int) bool {
		priorityI := electricEnumPriority[islandDTOs[i].ElectricEnum]
		priorityJ := electricEnumPriority[islandDTOs[j].ElectricEnum]
		return priorityI < priorityJ
	})

	return islandDTOs
}

func (t *topoAnalysisService) GetPSRTypeMap(ctx context.Context) (map[string]*api.PSRTypeDTO, error) {
	query := "MATCH(n:PSRType) RETURN n.id,n.name,n.type ORDER BY n.id DESC"
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		log.Errorf("查询PSRType失败: %v", err)
		return nil, err
	}
	var psrTypes = make(map[string]*api.PSRTypeDTO)
	for result.Next() {
		record := result.Record()
		name, _ := record.Get("n.name")
		id, _ := record.Get("n.id")
		psrType, _ := record.Get("n.type")
		psrTypeDTO := &api.PSRTypeDTO{
			Name: name.(string),
			ID:   id.(string),
			Type: psrType.(string),
		}
		psrTypes[id.(string)] = psrTypeDTO
	}

	return psrTypes, nil
}

func (t *topoAnalysisService) GetEquipmentContainerMap(ctx context.Context) (map[string]map[string]string, error) {
	query := "MATCH(n:EquipmentContainer) RETURN n.id,n.name,n.type ORDER BY n.id DESC"
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		log.Errorf("查询EquipmentContainer失败: %v", err)
		return nil, err
	}
	containers := make(map[string]map[string]string)
	for result.Next() {
		record := result.Record()
		id := getStringValue(record.Get("n.id"))
		name := getStringValue(record.Get("n.name"))
		containerType := getStringValue(record.Get("n.type"))

		containerDTO := make(map[string]string)
		containerDTO["id"] = id
		containerDTO["name"] = name
		containerDTO["type"] = containerType
		containers[id] = containerDTO
	}
	return containers, nil
}

func (t *topoAnalysisService) QueryNode(ctx context.Context, graphId string, label string) ([]map[string]string, error) {
	query := "MATCH(f:FILE {id: $graphId}) WITH f as f \n" +
		"MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f) \n" +
		"WHERE n:" + label + "\n" +
		"RETURN n ORDER BY n.id DESC"
	params := map[string]interface{}{"graphId": graphId}
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		return nil, err
	}

	var nodes []map[string]string
	for result.Next() {
		record := result.Record()
		nodeValue, exists := record.Get("n")
		if !exists {
			continue
		}
		node := nodeValue.(*falkordb.Node)
		nodeMap := make(map[string]string)
		for key, value := range node.Properties {
			if strValue, ok := value.(string); ok {
				nodeMap[key] = strValue
			} else {
				nodeMap[key] = fmt.Sprintf("%v", value)
			}
		}
		nodes = append(nodes, nodeMap)
	}
	return nodes, nil
}

func (t *topoAnalysisService) PowerTrace(ctx context.Context, id string, graphId string) ([]*api.NodeDTO, error) {
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	startNode, exists := graph.GraphNodes[id]
	if !exists {
		return nil, errors.WithCode(code.ErrBusinessCode, "模型中不存在ID为[%s]的设备", id)
	}
	path := graph.FindShortestPath(
		id,
		func(node *model.GraphNode, path []*model.GraphNode) bool {
			return !node.IsClosed()
		},
		func(node *model.GraphNode, path []*model.GraphNode) bool {
			return node.IsPowerSource()
		},
		converter.IntPtr(200),
	)

	if path == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备[%s]不带电", startNode.Name)
	}

	resultSet := make(map[*model.GraphNode]bool)

	// 查找目标节点到变电站母线之间的最短路径
	// 要求路径上的开关节点开关必须是闭合状态
	// 由于设备节点与设备节点之间的相连是通过 ConnectivityNode 节点相连的，一个 ConnectivityNode 可能会连接多个设备节点
	// 导致求最短路径的时候会直接通过 ConnectivityNode 去求，从而省略了路径上的母线、出线等类型的节点
	// 查找满足条件路径上的 ConnectivityNode 节点，将与 ConnectivityNode
	// 相连的母线节点（BusbarSection）、出线开关（Junction）补充上去
	for _, node := range path {
		if node.Type != "ConnectivityNode" {
			resultSet[node] = true
		}
	}

	for _, node := range path {
		if node.Type != "ConnectivityNode" {
			continue
		}
		neighbors, exists := graph.AdjacencyList[node.ID]
		if !exists {
			continue
		}
		for neighborID := range neighbors {
			neighborNode, exists := graph.GraphNodes[neighborID]
			if !exists {
				continue
			}
			if neighborNode.Type == "BusbarSection" || neighborNode.Type == "Junction" {
				resultSet[neighborNode] = true
			}
		}

	}

	var result []*api.NodeDTO
	for node := range resultSet {
		dto := &api.NodeDTO{
			ID:   node.ID,
			Name: node.Name,
			Type: node.Type,

			MRID: node.GetProperty("mRID"),
		}
		result = append(result, dto)
	}

	return result, nil
}

func (t *topoAnalysisService) GetSubstationList(ctx context.Context, fileName string) ([]*api.NodeDTO, error) {
	query := "MATCH(f:FILE {id: $fileName}) WITH f as f \n" +
		"MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f) \n" +
		"WHERE n:Substation AND n.PSRType = 'PD_30000000' OR n.id STARTS WITH 'PD_30000000_' \n" +
		"RETURN n ORDER BY n.id DESC"
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"fileName": fileName}, nil)
	if err != nil {
		return nil, err
	}
	var nodes []*api.NodeDTO
	for result.Next() {
		n, _ := result.Record().Get("n")
		node, err := convertToGraphNode(n)
		if err != nil {
			return nil, err
		}
		nodeDTO := &api.NodeDTO{
			ID:   node.ID,
			Name: node.Name,
			Type: node.Type,
			MRID: node.GetProperty("mRID"),
		}
		nodes = append(nodes, nodeDTO)
	}
	return nodes, nil
}

// 根据设备id查找馈线id
func (t *topoAnalysisService) resolveFeederByDeviceId(ctx context.Context, deviceId string) (string, error) {
	nodes, err := t.srv.TopoToolbox().GetGraphNodeByIds(ctx, []string{deviceId})
	if err != nil {
		return "", err
	}
	if nodes[deviceId] == nil {
		return "", errors.WithCode(code.ErrBusinessCode, "模型中找不到id为%s的设备", deviceId)
	}
	node := nodes[deviceId]
	feederId := node.GetProperty("EquipmentBelongtoFeeder")
	if feederId == "" {
		// 校验上级单元是不是馈线类型
		feederId = node.GetProperty("EquipmentContainer")
		nodes, err = t.srv.TopoToolbox().GetGraphNodeByIds(ctx, []string{feederId})
		if err != nil {
			return "", err
		}
		if nodes[feederId] == nil || nodes[feederId].Type != "Feeder" {
			return "", errors.WithCode(code.ErrBusinessCode, "设备[%s]的上级单元[%s]不是馈线(Feeder)类型", deviceId, feederId)
		}
	}
	if feederId == "" {
		return "", errors.WithCode(code.ErrBusinessCode, "设备[%s]无上级馈线单元(EquipmentBelongtoFeeder 或 EquipmentContainer)", deviceId)
	}
	return feederId, nil
}
func (t *topoAnalysisService) GetFeederSupplyRangeColorByDeviceId(ctx context.Context, deviceId string) ([]*api.NodeDTO, error) {
	var result = make([]*api.NodeDTO, 0)
	feederId, err := t.resolveFeederByDeviceId(ctx, deviceId)
	if err != nil {
		return nil, err
	}
	graph, err := t.srv.TopoToolbox().QueryFeederConnectionTopology(ctx, feederId)
	if err != nil {
		return nil, err
	}
	// 3. 获取出线开关
	var outputSwitch *model.GraphNode
	for _, node := range graph.GraphNodes {
		if node.IsOutputSwitch() {
			outputSwitch = node
			break
		}
	}
	if outputSwitch == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "馈线%s无出线开关", feederId)
	}
	// 连通性判断：从出线开关开始BFS，遇到断开的开关停止
	visited := make(map[*model.GraphNode]bool)
	var queue []*model.GraphNode

	// 初始化队列
	if outputSwitch.IsClosed() {
		queue = append(queue, outputSwitch)
		visited[outputSwitch] = true
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// 获取当前节点的邻居节点
		neighbors, exists := graph.AdjacencyList[current.ID]
		if !exists || len(neighbors) == 0 {
			continue
		}

		for neighborId := range neighbors {
			neighborNode := graph.GraphNodes[neighborId]
			if neighborNode == nil {
				continue
			}

			// 如果已经访问过，跳过
			if visited[neighborNode] {
				continue
			}

			// 关键逻辑：如果邻居节点是断开的开关，则不加入队列（停止传播）
			if !neighborNode.IsClosed() {
				continue
			}

			// 如果邻居是闭合的，加入队列和访问集合
			visited[neighborNode] = true
			queue = append(queue, neighborNode)
		}
	}

	// 【补充站内母线节点】
	// 从 graph 中获取所有节点，筛选出是电源点（站内母线）的节点，加入 visited 集合
	for _, node := range graph.GraphNodes {
		if node.IsPowerSource() {
			visited[node] = true
		}
	}

	// 转换为 DTO 并返回
	for node := range visited {
		dto := &api.NodeDTO{
			ID:   node.ID,
			Name: node.Name,
			Type: node.Type,
			MRID: node.GetProperty("mRID"),
		}
		result = append(result, dto)
	}
	return result, nil
}

func (t *topoAnalysisService) GetPowerSupplyRangeColor(ctx context.Context, graphId string, stationId string) ([]*api.NodeDTO, error) {
	var result = make([]*api.NodeDTO, 0)
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	var busbarIds = make(map[string]struct{})
	for _, node := range graph.GraphNodes {
		if node.IsPowerSource() && node.GetProperty("EquipmentContainer") == stationId {
			busbarIds[node.ID] = struct{}{}
		}
	}
	visited := make(map[*model.GraphNode]bool)
	for id := range busbarIds {
		startNode := graph.GraphNodes[id]
		// 遍历图节点，找到所有与busbarIds相连的节点
		queue := []*model.GraphNode{startNode}
		visited[startNode] = true
		for len(queue) > 0 {
			currentNode := queue[0]
			queue = queue[1:]
			if !currentNode.IsClosed() {
				continue
			}
			result = append(result, &api.NodeDTO{
				ID:   currentNode.ID,
				Name: currentNode.Name,
				Type: currentNode.Type,
				MRID: currentNode.GetProperty("mRID"),
			})
			neighbors, exists := graph.AdjacencyList[currentNode.ID]
			if !exists {
				continue
			}
			for neighbor := range neighbors {
				neighborNode := graph.GraphNodes[neighbor]
				if !visited[neighborNode] {
					visited[neighborNode] = true
					queue = append(queue, neighborNode)
				}
			}
		}
	}
	return result, nil
}
func (t *topoAnalysisService) QueryOutputSwitchByFeeder(ctx context.Context, feederId string) (*api.NodeDTO, error) {
	_ = ctx
	query := "MATCH (a:ACLineSegment{EquipmentContainer:$feederId})-[:Connect]->(:ConnectivityNode)-[:Connect]->(b:Breaker{PSRType:'PD_30500000'})\n" +
		"WHERE b.EquipmentContainer STARTS WITH 'PD_30000000_' RETURN b"
	params := map[string]interface{}{"feederId": feederId}
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		return nil, err
	}

	for result.Next() {
		record := result.Record()
		nodeValue, exists := record.Get("b")
		if !exists {
			continue
		}

		node, err := convertToGraphNode(nodeValue)
		if err != nil {
			log.Errorf("转换节点数据失败: %v", err)
			continue
		}

		return &api.NodeDTO{
			ID:   node.ID,
			Name: node.Name,
			Type: node.Type,
			MRID: node.GetProperty("mRID"),
		}, nil
	}

	return nil, errors.WithCode(code.ErrBusinessCode, "未找到馈线%s的出线开关", feederId)
}

func (t *topoAnalysisService) GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error) {
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	// 找出所有的电源点
	powerNodes := make([]*model.GraphNode, 0)
	for _, node := range graph.GraphNodes {
		if node.Type == "SynchronousMachine" || node.IsPowerSource() || node.IsLinkedSwitch() {
			powerNodes = append(powerNodes, node)
		}
	}
	if len(powerNodes) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "图中无电源点")
	}
	// 从电源点开始进行最短路径搜索，直到遇到变压器(遇到台区了)
	var allPowerPaths [][]*model.GraphNode
	for _, startNode := range powerNodes {
		path := graph.FindShortestPath(
			startNode.ID,
			nil,
			func(node *model.GraphNode, path []*model.GraphNode) bool {
				return node.Type == "PowerTransformer"
			},
			converter.IntPtr(200),
		)
		if path != nil {
			// 路径上只留下Breaker节点
			var filteredPath []*model.GraphNode
			for _, node := range path {
				if node.Type == "Breaker" { // 只保留开关类设备
					filteredPath = append(filteredPath, node)
				}
			}

			// 打印路径信息用于调试
			log.Debugf("找到 %d 条供电路径:", len(allPowerPaths))
			pathInfo := make([]string, 0)
			for _, node := range path {
				if node.Type != "ConnectivityNode" {
					pathInfo = append(pathInfo, fmt.Sprintf("%s(%s)", node.Name, node.ID))
				}
			}
			log.Debugf("路径: %s", strings.Join(pathInfo, " -> "))

			allPowerPaths = append(allPowerPaths, filteredPath)
		}
	}
	// 罗列出所有路径上的开关集合
	switchSet := make(map[string]struct{})
	for _, path := range allPowerPaths {
		for _, node := range path {
			if node.Type == "Breaker" {
				switchSet[node.ID] = struct{}{}
			}
		}
	}
	// 创建一个有序的开关列表 ，从某一个电源点开始对图形进行BFS遍历，将遍历到的开关按顺序加入列表
	orderedSwitchIds := t.getBfsOrderedSwitches(graph, powerNodes[0], switchSet)
	kgs := make([]api.DevsDTO, 0)
	for _, id := range orderedSwitchIds {
		node := graph.GraphNodes[id]
		status := 0
		if node.IsClosed() {
			status = 1
		}
		kgs = append(kgs, api.DevsDTO{
			ID:     id,
			MRID:   node.GetProperty("mRID"),
			Name:   node.Name,
			Type:   node.Type,
			Status: status,
		})
	}
	// 每条路径上的最后一个开关一定是离台区最近的一个开关，独立运行的时候，需要保证所有的这类开关都断开
	var dlyx = make([]int, 0)
	// 创建一个集合来存放所有路径上最后一个开关的ID
	lastSwitchIds := make(map[string]bool)
	for _, path := range allPowerPaths {
		if len(path) > 0 {
			// 获取每条路径上的最后一个开关
			lastSwitch := path[len(path)-1]
			lastSwitchIds[lastSwitch.ID] = true
		}
	}

	// 根据orderedSwitchIds来复制开关状态
	for _, switchId := range orderedSwitchIds {
		node := graph.GraphNodes[switchId]
		// 如果当前开关ID在任意一条路径的最后一个开关中，则设置为断开状态(0)，否则设置为闭合状态(1)
		// 或者联络开关也需要断开
		if lastSwitchIds[switchId] || node.IsLinkedSwitch() {
			dlyx = append(dlyx, 0) // 路径上的最后一个开关，设置为断开
		} else {
			dlyx = append(dlyx, 1) // 其他开关，设置为闭合
		}
	}
	// 处理交流联网的场景
	xlgd := t.calculateLinePowerSupply(allPowerPaths, orderedSwitchIds)
	return &api.RunModeDTO{Dlyx: dlyx, Kgs: kgs, Xlgd: xlgd}, nil
}

// getBfsOrderedSwitches 从指定电源点开始BFS遍历，返回switchSet中存在的开关的有序列表
func (t *topoAnalysisService) getBfsOrderedSwitches(graph *model.Graph, startNode *model.GraphNode, switchSet map[string]struct{}) []string {
	var orderedSwitchIds = make([]string, 0)
	visited := make(map[string]bool)
	queue := []*model.GraphNode{startNode}
	visited[startNode.ID] = true

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		// 如果当前节点在switchSet中存在，则将其ID添加到有序列表中
		if _, exists := switchSet[currentNode.ID]; exists {
			orderedSwitchIds = append(orderedSwitchIds, currentNode.ID)
		}

		// 获取当前节点的邻居节点
		neighbors, exists := graph.AdjacencyList[currentNode.ID]
		if !exists {
			continue
		}

		for neighborID := range neighbors {
			if !visited[neighborID] {
				visited[neighborID] = true
				neighborNode := graph.GraphNodes[neighborID]
				if neighborNode != nil {
					queue = append(queue, neighborNode)
				}
			}
		}
	}

	return orderedSwitchIds
}

// calculateLinePowerSupply 计算各线路供电时的开关状态
func (t *topoAnalysisService) calculateLinePowerSupply(allPowerPaths [][]*model.GraphNode, orderedSwitchIds []string) []*api.LinePowerSupply {
	var refMap = make(map[string]string)
	var refIds = make(map[string]struct{})
	for _, path := range allPowerPaths {
		for _, n := range path {
			containerId := n.GetProperty("EquipmentContainer")
			feederId := n.GetProperty("EquipmentBelongtoFeeder")
			refIds[feederId] = struct{}{}
			refIds[containerId] = struct{}{}
		}
	}
	var ids = make([]string, 0)
	for refId := range refIds {
		ids = append(ids, refId)
	}
	nodes, err := t.srv.TopoToolbox().GetGraphNodeByIds(context.Background(), ids)
	if err == nil {
		for _, node := range nodes {
			refMap[node.ID] = node.Name
		}
	} else {
		log.Errorf("获取引用节点数据失败: %v", err)
	}
	var xlgd []*api.LinePowerSupply
	for pathIdx, path := range allPowerPaths {
		// 初始化所有开关为闭合状态
		status := make([]int, len(orderedSwitchIds))
		for i := range status {
			status[i] = 1
		}
		// 为了保证该线路独立供电，需要断开其他路径的关键开关
		// 只断开那些会影响当前供电路径安全的关键开关
		for otherPathIdx, otherPath := range allPowerPaths {
			if otherPathIdx != pathIdx && len(otherPath) > 0 {
				// 从后往前找，找到第一个不在当前路径中的开关，这个开关就是需要断开的关键开关
				// 这样做是为了阻止其他路径的电流影响当前路径
				for i := len(otherPath) - 1; i >= 0; i-- {
					otherPathNode := otherPath[i]

					// 检查这个节点是否在当前路径中
					inCurrentPath := false
					for _, pathNode := range path {
						if pathNode.ID == otherPathNode.ID {
							inCurrentPath = true
							break
						}
					}

					// 如果这个节点不在当前路径中，那么它就是需要断开的开关
					if !inCurrentPath {
						for idx, switchId := range orderedSwitchIds {
							if switchId == otherPathNode.ID {
								status[idx] = 0
								break
							}
						}
						// 找到后就跳出循环，因为只需要断开一个开关来阻止该路径
						break
					}
				}
			}
		}
		// 线路名称优先获取EquipmentBelongtoFeeder，其次EquipmentContainer，最后获取节点名称
		lineName := refMap[path[0].GetProperty("EquipmentBelongtoFeeder")]
		if lineName == "" {
			lineName = refMap[path[0].GetProperty("EquipmentContainer")]
		}
		if lineName == "" {
			lineName = path[0].Name
		}
		line := api.LinePowerSupply{
			Line:   lineName,
			Status: status,
		}
		xlgd = append(xlgd, &line)
	}
	return xlgd
}

// graphNodeToSwitchDTO 将GraphNode转换为SwitchDTO
func graphNodeToSwitchDTO(node *model.GraphNode) *api.SwitchDTO {
	if node == nil {
		return nil
	}
	pointTypeID := node.GetProperty("pointTypeID")
	return &api.SwitchDTO{
		ID:                        node.ID,
		MRID:                      node.GetProperty("mRID"),
		Type:                      node.Type,
		Name:                      node.Name,
		GraphID:                   node.GetProperty("fileName"),
		IsOpen:                    !node.IsClosed(),
		PsrTypeID:                 node.GetProperty("PSRType"),
		EquipmentContainerID:      node.GetProperty("EquipmentContainer"),
		PointID:                   node.GetProperty("pointID"),
		PointTypeID:               pointTypeID,
		IsNormalOpen:              node.GetProperty("normalOpen") == "true",
		EquipmentBelongtoFeederID: node.GetProperty("EquipmentBelongtoFeeder"),
		Properties:                node.Properties,
	}
}

// QueryBreakerByGraphId 根据图形ID查询所有断路器节点
func (t *topoAnalysisService) QueryBreakerByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, error) {
	_ = ctx
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	query := "MATCH (f:FILE {id: $graphId})<-[:FILE_TO]-(n:Breaker) RETURN n LIMIT 5000"
	params := map[string]interface{}{"graphId": graphId}
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		return nil, err
	}
	breakers := make(map[string]map[string]string)
	for result.Next() {
		record := result.Record()
		nodeValue, exists := record.Get("n")
		if !exists {
			continue
		}
		node, err := convertToGraphNode(nodeValue)
		if err != nil {
			continue
		}
		propMap := make(map[string]string)
		for key, value := range node.Properties {
			propMap[key] = value
		}
		propMap["id"] = node.ID
		propMap["name"] = node.Name
		propMap["type"] = node.Type
		breakers[node.ID] = propMap
	}
	return breakers, nil
}

// QueryRelationshipOfSwitchByGraphId 根据图形ID查询开关的上下游关系
func (t *topoAnalysisService) QueryRelationshipOfSwitchByGraphId(ctx context.Context, graphId string) ([]*api.SwitchRelationship, error) {
	_ = ctx
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	query := "MATCH (n)-[:Connect]->(m) WHERE n.fileName CONTAINS $graphId AND m.fileName CONTAINS $graphId RETURN n, m"
	params := map[string]interface{}{"graphId": graphId}
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		return nil, err
	}

	adjacencyMap := make(map[string][]string)
	nodeMap := make(map[string]*model.GraphNode)

	for result.Next() {
		record := result.Record()
		nValue, _ := record.Get("n")
		mValue, _ := record.Get("m")
		n, err1 := convertToGraphNode(nValue)
		m, err2 := convertToGraphNode(mValue)
		if err1 != nil || err2 != nil {
			continue
		}
		nodeMap[n.ID] = n
		nodeMap[m.ID] = m
		adjacencyMap[n.ID] = append(adjacencyMap[n.ID], m.ID)
	}

	// 找到所有出线开关
	var outputSwitchIds []string
	for _, node := range nodeMap {
		if node.Type != "Breaker" {
			continue
		}
		if node.GetProperty("PSRType") != "PD_30500000" {
			continue
		}
		equipmentContainer := node.GetProperty("EquipmentContainer")
		if !strings.HasPrefix(equipmentContainer, "PD_30000000_") {
			continue
		}
		outputSwitchIds = append(outputSwitchIds, node.ID)
	}

	if len(outputSwitchIds) == 0 {
		return []*api.SwitchRelationship{}, nil
	}

	// parent -> child set
	parentChildMap := make(map[string]map[string]bool)

	for _, breakerId := range outputSwitchIds {
		stack := []string{breakerId}
		nodeToPreSwitchMap := make(map[string]string)
		visited := make(map[string]bool)
		nodeToPreSwitchMap[breakerId] = breakerId

		for len(stack) > 0 {
			currentId := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			currentPreSwitchId := nodeToPreSwitchMap[currentId]

			if visited[currentId] {
				continue
			}
			visited[currentId] = true

			currentNode := nodeMap[currentId]
			if currentNode == nil {
				continue
			}

			if currentNode.Type == "Breaker" || currentNode.Type == "LoadBreakSwitch" {
				// 排除出线开关本身
				isOutputSwitch := currentNode.GetProperty("PSRType") == "PD_30500000" &&
					strings.HasPrefix(currentNode.GetProperty("EquipmentContainer"), "PD_30000000_")
				if !(isOutputSwitch && currentId == currentPreSwitchId) {
					if parentChildMap[currentPreSwitchId] == nil {
						parentChildMap[currentPreSwitchId] = make(map[string]bool)
					}
					parentChildMap[currentPreSwitchId][currentId] = true
				}
				if currentNode.GetProperty("normalOpen") == "true" {
					continue
				}
				currentPreSwitchId = currentId
			}

			for _, neighborId := range adjacencyMap[currentId] {
				if !visited[neighborId] {
					stack = append(stack, neighborId)
					nodeToPreSwitchMap[neighborId] = currentPreSwitchId
				}
			}
		}
	}

	// 转换为SwitchRelationship列表
	var relationships []*api.SwitchRelationship
	for parentId, childSet := range parentChildMap {
		parentNode := nodeMap[parentId]
		if parentNode == nil {
			continue
		}
		parentDTO := &api.NodeDTO{
			ID:   parentNode.ID,
			Name: parentNode.Name,
			Type: parentNode.Type,
			MRID: parentNode.GetProperty("mRID"),
		}
		var children []*api.NodeDTO
		for childId := range childSet {
			childNode := nodeMap[childId]
			if childNode == nil {
				continue
			}
			children = append(children, &api.NodeDTO{
				ID:   childNode.ID,
				Name: childNode.Name,
				Type: childNode.Type,
				MRID: childNode.GetProperty("mRID"),
			})
		}
		if len(children) > 0 {
			relationships = append(relationships, &api.SwitchRelationship{
				Parent:   parentDTO,
				Children: children,
			})
		}
	}

	return relationships, nil
}

// SearchFaultUpstreamBreakerById 根据故障开关ID查找上游断路器
func (t *topoAnalysisService) SearchFaultUpstreamBreakerById(ctx context.Context, graphId, switchId string) ([]*api.SwitchDTO, error) {
	_ = ctx
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	if switchId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关ID为空")
	}
	query := fmt.Sprintf("MATCH (a {id: '%s'}), (b:BusbarSection) WHERE a.fileName CONTAINS '%s' AND b.fileName CONTAINS '%s' AND b.EquipmentContainer STARTS WITH 'PD_30000000_' WITH shortestPath((a)-[:Connect*1..200]->(b)) as path WHERE ALL(node IN nodes(path) WHERE NOT EXISTS(node.normalOpen) OR (EXISTS(node.normalOpen) AND node.normalOpen = 'false')) WITH nodes(path) AS pathNodes WITH [node IN pathNodes WHERE 'Switch' IN labels(node)] AS switchNodes RETURN switchNodes", switchId, graphId, graphId)
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}
	if !result.Next() {
		return []*api.SwitchDTO{}, nil
	}
	record := result.Record()
	switchNodesValue, exists := record.Get("switchNodes")
	if !exists {
		return []*api.SwitchDTO{}, nil
	}
	switchNodes, ok := switchNodesValue.([]interface{})
	if !ok {
		return []*api.SwitchDTO{}, nil
	}

	nodeSet := make(map[string]*model.GraphNode)
	for _, sn := range switchNodes {
		node, err := convertToGraphNode(sn)
		if err != nil {
			continue
		}
		nodeSet[node.ID] = node
	}

	var switchDTOs []*api.SwitchDTO
	for _, node := range nodeSet {
		if node.Type != "Breaker" && node.Type != "LoadBreakSwitch" {
			continue
		}
		switchDTOs = append(switchDTOs, graphNodeToSwitchDTO(node))
	}
	return switchDTOs, nil
}

// QueryLowVoltageSwitchByFaultAreaSwitchId 根据故障区域开关ID查找低压进线侧开关
func (t *topoAnalysisService) QueryLowVoltageSwitchByFaultAreaSwitchId(ctx context.Context, switchId, graphId string) ([]*api.SwitchDTO, error) {
	_ = ctx
	if switchId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关ID为空")
	}
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	query := fmt.Sprintf("MATCH (a:Breaker {PSRType: 'PD_30500000'}),(b:EnergySource) WHERE a.fileName CONTAINS '%s' AND b.fileName CONTAINS '%s' WITH shortestPath((a)-[:Connect*]->(b)) AS path WITH nodes(path) AS nodes WHERE any(node in nodes WHERE node.type='Breaker' AND node.id='%s') AND any(node IN nodes WHERE node.type='Breaker' AND node.BaseVoltage<>'PD_BaseVoltage_22') RETURN DISTINCT last([node IN nodes WHERE node.type='Breaker' AND node.BaseVoltage<>'PD_BaseVoltage_22']) AS lowLevelBreaker", graphId, graphId, switchId)
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}
	var switchDTOs []*api.SwitchDTO
	for result.Next() {
		record := result.Record()
		nodeValue, exists := record.Get("lowLevelBreaker")
		if !exists {
			continue
		}
		node, err := convertToGraphNode(nodeValue)
		if err != nil {
			continue
		}
		switchDTOs = append(switchDTOs, graphNodeToSwitchDTO(node))
	}
	return switchDTOs, nil
}

// QuerySingleNode 根据属性查询单个节点
func (t *topoAnalysisService) QuerySingleNode(ctx context.Context, graphId string, propertyMap map[string]string) (*api.NodeDTO, error) {
	_ = ctx
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "图形ID为空")
	}
	// 构建查询条件
	var conditions []string
	for key, value := range propertyMap {
		if key != "fileName" {
			conditions = append(conditions, fmt.Sprintf("n.%s = '%s'", key, value))
		}
	}
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " AND " + strings.Join(conditions, " AND ")
	}
	query := fmt.Sprintf("MATCH (n) WHERE n.fileName CONTAINS '%s'%s RETURN n LIMIT 1", graphId, whereClause)
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}
	if !result.Next() {
		return nil, nil
	}
	record := result.Record()
	nodeValue, exists := record.Get("n")
	if !exists {
		return nil, nil
	}
	node, err := convertToGraphNode(nodeValue)
	if err != nil {
		return nil, err
	}
	return &api.NodeDTO{
		ID:   node.ID,
		Name: node.Name,
		Type: node.Type,
		MRID: node.GetProperty("mRID"),
	}, nil
}
