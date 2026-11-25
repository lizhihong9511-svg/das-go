package service

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/errcode"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/FalkorDB/falkordb-go/v2"
)

// TopoAnalysisService 拓扑分析服务接口。
//
// 提供孤岛识别、电源追溯、供电范围着色、运行模式等高级分析能力。
type TopoAnalysisService interface {
	// IslandColor 识别图中所有连通区域（孤岛）并返回着色数据。
	IslandColor(ctx context.Context, graphId string) ([]*api.IslandDTO, error)

	// GetPSRTypeMap 获取 PSR 类型映射（PSRType → 元数据）。
	GetPSRTypeMap(ctx context.Context) (map[string]*api.PSRTypeDTO, error)

	// GetEquipmentContainerMap 获取设备容器映射（用于拓扑分组）。
	GetEquipmentContainerMap(ctx context.Context) (map[string]map[string]string, error)

	// QueryNode 按 label 标签查询图中节点原始属性。
	QueryNode(ctx context.Context, graphId string, label string) ([]map[string]string, error)

	// PowerTrace 从指定节点向上追溯所有电源路径（电源点为终点）。
	PowerTrace(ctx context.Context, id string, graphId string) ([]*api.NodeDTO, error)

	// GetSubstationList 获取指定图所属的变电站列表。
	GetSubstationList(ctx context.Context, fileName string) ([]*api.NodeDTO, error)

	// GetFeederSupplyRangeColorByDeviceId 查询设备所在馈线供电范围的着色节点。
	GetFeederSupplyRangeColorByDeviceId(ctx context.Context, deviceId string) ([]*api.NodeDTO, error)

	// GetPowerSupplyRangeColor 查询变电站供电范围的着色节点。
	GetPowerSupplyRangeColor(ctx context.Context, graphId string, stationId string) ([]*api.NodeDTO, error)

	// LinkGraphIslandColorSimulation 联络图开关状态着色仿真。
	//
	// 与 IslandColor 的区别：本方法不做电气岛连通分量划分，
	// 仅按指定设备的实时开关状态（SwitchPos 遥信）逐个着色：
	//   - 开关节点且处于断开状态 → IslandNo=-1, ElectricEnum=NOT_ELECTRIC
	//   - 其余设备              → IslandNo=1,  ElectricEnum=ELECTRIC
	//
	// 用于联络图转供/负荷转移方案预演时，快速预览一批开关的通断着色。
	//
	// ids: 待仿真的设备id列表；为空时返回空列表
	// 返回: 按 ElectricEnum 排序后的着色结果
	LinkGraphIslandColorSimulation(ctx context.Context, ids []string) ([]*api.IslandDTO, error)

	// QueryOutputSwitchByFeeder 查询馈线对应的出线开关。
	QueryOutputSwitchByFeeder(ctx context.Context, feederId string) (*api.NodeDTO, error)

	// GetRunMode 获取图运行模式（实时/研究/测试等）。
	GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error)

	// QueryAllOutputSwitchBusbarSectionPairMap 查询所有出线开关与母线段配对映射。
	QueryAllOutputSwitchBusbarSectionPairMap(ctx context.Context) (*api.OutputSwitchBusbarSectionPair, error)

	// QueryAllOutputSwitchList 查询所有出线开关列表。
	QueryAllOutputSwitchList(ctx context.Context) ([]*api.SwitchDTO, error)

	// QueryFeederByOutputSwitchId 通过出线开关 ID 反查所属馈线。
	QueryFeederByOutputSwitchId(ctx context.Context, switchId string) (*api.FeederDTO, error)

	// AnalysisCloseRing 合环分析：查找图中所有当前处于合环运行状态的馈线对及其环路径节点。
	//
	// 从每个出线开关（电源点）出发，沿闭合开关深搜至对侧出线开关（成环），
	// 收集全部合环路径上的节点（按节点 id 去重，ConnectivityNode 不返回），
	// 供前端对合环设备进行着色。
	//
	// 对应 Java ColorServiceImpl.analysisCloseRing(status, graphId)。
	// 差异说明：Java 版多一个 status 参数用于查询研究态图形快照；
	// Go 当前图查询（QueryGraphById）仅支持实时图库，该参数暂未承接。
	AnalysisCloseRing(ctx context.Context, graphId string) ([]*api.CloseRingNodeDTO, error)

	// FaultColor 故障着色：定位故障点并划分上游/下游着色节点集合。
	//
	// 从变电站母线段出发 DFS，找到故障点即停：
	//   - FaultPoint：故障点节点（图中未命中该 ID 时为空，不报错）；
	//   - FaultUpstream：到达故障点之前已访问的节点（不含故障点）；
	//   - FaultDownstream：同图其余节点（含故障点，与 Java 行为一致）。
	//
	// 对应 Java ColorServiceImpl.faultColor(fileName, id)。
	// 差异说明：Java 版另有 status/snapName 断面参数；
	// Go 当前图查询（QueryGraphById）仅支持实时图库，该参数暂未承接。
	FaultColor(ctx context.Context, fileName string, id string) (*api.FaultColorRespDTO, error)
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

// AnalysisCloseRing 合环分析。
// 实现逻辑见 collectCloseRingNodes；此处负责加载二级图（含联络关联图）并记录耗时。
// 对应 Java ColorServiceImpl.analysisCloseRing(status, graphId)，
// status（研究态快照）参数在 Go 侧暂未承接，当前固定读实时图库。
func (t *topoAnalysisService) AnalysisCloseRing(ctx context.Context, graphId string) ([]*api.CloseRingNodeDTO, error) {
	start := time.Now()
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		dasmiddleware.ErrorfCtx(ctx, "[合环分析] 查询图形失败 graphId=%s err=%v", graphId, err)
		return nil, err
	}
	result := collectCloseRingNodes(graph)
	dasmiddleware.InfofCtx(ctx, "[合环分析] 完成 graphId=%s nodeCount=%d elapsed=%dms",
		graphId, len(result), time.Since(start).Milliseconds())
	return result, nil
}

// collectCloseRingNodes 合环分析核心逻辑（纯函数，不依赖外部资源，便于单测）。
//
// 遍历图中所有出线开关（电源点），沿闭合开关深搜至对侧出线开关（成环）：
//   - 排除条件：从出线开关出发第 3 个节点若是电源母线/对侧出线开关，
//     说明走的是"开关→自身站内母线"的反方向，整枝剪掉；断开的开关不可穿越。
//   - 终止条件：到达对侧出线开关，按 "id###startId" 归一化键去重
//     （同一条环从两侧各搜一次，只收一次），记录整条路径。
//
// 收集所有合环路径节点并按节点 id 去重；ConnectivityNode 类型不对外返回。
// 与 Java 版差异：出线开关遍历顺序与结果顺序固定按 id 排序（Java 为 HashMap 无序）。
func collectCloseRingNodes(graph *model.Graph) []*api.CloseRingNodeDTO {
	if graph == nil {
		return []*api.CloseRingNodeDTO{}
	}
	// 找出所有的电源点（出线开关）
	outputSwitchIDs := make([]string, 0, len(graph.GraphNodes))
	for id, node := range graph.GraphNodes {
		if node.IsOutputSwitch() {
			outputSwitchIDs = append(outputSwitchIDs, id)
		}
	}
	sort.Strings(outputSwitchIDs)

	// A###B / B###A 双向键去重：避免同一条环路径被两侧起点各收一次
	keySet := make(map[string]struct{})
	result := make(map[string]*api.CloseRingNodeDTO)

	for _, startID := range outputSwitchIDs {
		paths := graph.FindPaths(
			startID,
			// 排除条件（对应 Java breakCondition）
			func(n *model.GraphNode, p []*model.GraphNode) bool {
				// 阻止出现"开关→自身站内母线"的方向
				if len(p) >= 3 && (p[2].IsPowerSource() || p[2].IsOutputSwitch()) {
					return true
				}
				return !n.IsClosed()
			},
			// 终止条件（对应 Java endCondition）：到达对侧出线开关即成环
			func(n *model.GraphNode, p []*model.GraphNode) bool {
				if n.IsOutputSwitch() && n.ID != startID {
					k1 := n.ID + "###" + startID
					k2 := startID + "###" + n.ID
					if _, seen := keySet[k1]; !seen {
						if _, seen2 := keySet[k2]; !seen2 {
							keySet[k1] = struct{}{}
							keySet[k2] = struct{}{}
							return true
						}
					}
				}
				return false
			},
			100, -1)
		for _, p := range paths {
			names := make([]string, 0, len(p))
			for _, node := range p {
				names = append(names, node.Name)
			}
			log.Infof("查找的合环路径: %s", strings.Join(names, "->"))
			for _, node := range p {
				graphID := node.GetProperty("graphId")
				if graphID == "" {
					graphID = node.GetProperty("fileName")
				}
				result[node.ID] = &api.CloseRingNodeDTO{
					ID:                      node.ID,
					Name:                    node.Name,
					Type:                    node.Type,
					EquipmentContainer:      node.GetProperty("EquipmentContainer"),
					EquipmentBelongtoFeeder: node.GetProperty("EquipmentBelongtoFeeder"),
					MRID:                    node.GetProperty("mRID"),
					GraphID:                 graphID,
				}
			}
		}
	}

	// map → slice，过滤 ConnectivityNode（图建模辅助节点，不对外返回），按 id 排序保证输出稳定
	nodes := make([]*api.CloseRingNodeDTO, 0, len(result))
	for _, dto := range result {
		if dto.Type == "ConnectivityNode" {
			continue
		}
		nodes = append(nodes, dto)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	return nodes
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
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[拓扑分析] 开始 IslandColor graphId=%s", graphId)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[拓扑分析] 结束 IslandColor graphId=%s elapsed=%dms", graphId, time.Since(start).Milliseconds())
	}()
	// 获取完整的图结构
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	islands := t.performDfsPartition(graph)
	if len(islands) == 0 {
		dasmiddleware.WarnfCtx(ctx, "[拓扑分析] IslandColor 着色结果为空 graphId=%s", graphId)
	}
	result := t.assignElectricalProperties(islands)
	dasmiddleware.InfofCtx(ctx, "[拓扑分析] IslandColor 完成 graphId=%s islandCount=%d", graphId, len(result))
	return result, nil
}

// LinkGraphIslandColorSimulation 联络图开关状态着色仿真。
//
// 对应 Java ColorServiceImpl.linkGraphIslandColorSimulation。
// 注意：Java 版本不做电气岛连通分量划分，仅按开关通断状态逐个着色，
// 因此全部设备默认归属 islandNo=1，断开开关单独标记为 -1。
func (t *topoAnalysisService) LinkGraphIslandColorSimulation(ctx context.Context, ids []string) ([]*api.IslandDTO, error) {
	// 与 Java CollectionUtil.isEmpty 保持一致：空列表直接返回空结果，不报错
	if len(ids) == 0 {
		return []*api.IslandDTO{}, nil
	}

	// 1. 查询这些设备的 SwitchPos 遥信数据
	deviceIds := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) != "" {
			deviceIds[id] = struct{}{}
		}
	}
	if len(deviceIds) == 0 {
		return []*api.IslandDTO{}, nil
	}

	toolbox, ok := t.srv.TopoToolbox().(*topoToolBoxSrv)
	if !ok {
		return nil, errors.WithCode(code.ErrBusinessCode, "拓扑工具集不可用")
	}
	yxData, err := toolbox.batchQueryDeviceYxData(ctx, deviceIds, ":SwitchPos")
	if err != nil {
		dasmiddleware.ErrorfCtx(ctx, "[拓扑分析] LinkGraphIslandColorSimulation 查询遥信失败 err=%v", err)
		return nil, err
	}

	// 2. 查询这些设备的图节点属性
	nodes, err := toolbox.GetGraphNodeByIds(ctx, ids)
	if err != nil {
		dasmiddleware.ErrorfCtx(ctx, "[拓扑分析] LinkGraphIslandColorSimulation 查询节点失败 err=%v", err)
		return nil, err
	}

	// 3. 逐个着色
	result := make([]*api.IslandDTO, 0, len(nodes))
	for _, node := range nodes {
		if node == nil {
			continue
		}
		// 注入实时遥信，使 IsClosed() 按 SwitchPos 判定
		if yx, ok := yxData[node.ID+":SwitchPos"]; ok {
			node.SetYxPropValue("SwitchPos", yx)
		}

		dto := &api.IslandDTO{
			IslandNo:     1,
			ID:           node.ID,
			MRID:         node.GetProperty("mRID"),
			Type:         node.Type,
			Name:         node.Name,
			GraphID:      node.GetProperty("fileName"),
			BaseVoltage:  node.GetProperty("BaseVoltage"),
			ElectricEnum: "ELECTRIC",
		}

		// 开关节点且断开 → 单独标记
		if node.HasLabel("Switch") && !node.IsClosed() {
			dto.IslandNo = -1
			dto.ElectricEnum = "NOT_ELECTRIC"
		}
		result = append(result, dto)
	}

	// 4. 按 ElectricEnum 排序（复用 IslandColor 的排序规则）
	result = t.sortIslandDTOs(result)

	dasmiddleware.InfofCtx(ctx, "[拓扑分析] LinkGraphIslandColorSimulation 完成 idCount=%d resultCount=%d",
		len(ids), len(result))
	return result, nil
}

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
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[拓扑分析] 开始 PowerTrace id=%s graphId=%s", id, graphId)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[拓扑分析] 结束 PowerTrace id=%s graphId=%s elapsed=%dms", id, graphId, time.Since(start).Milliseconds())
	}()
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	startNode, exists := graph.GraphNodes[id]
	if !exists {
		dasmiddleware.WarnfCtx(ctx, "[拓扑分析] 模型中不存在设备 ID id=%s graphId=%s", id, graphId)
		return nil, errcode.New(errcode.GraphErrDeviceNotFound,
			bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false},
			bizerr.Params{"DeviceID": id})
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
		dasmiddleware.WarnfCtx(ctx, "[拓扑分析] PowerTrace 未找到供电路径 id=%s graphId=%s", id, graphId)
		return nil, errcode.New(errcode.GraphErrDeviceNotEnergized,
			bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false},
			bizerr.Params{"DeviceName": startNode.Name})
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

	dasmiddleware.InfofCtx(ctx, "[拓扑分析] PowerTrace 完成 id=%s graphId=%s pathCount=%d", id, graphId, len(result))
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

// FaultColor 故障着色（对应 Java ColorServiceImpl.faultColor(fileName, id)）。
//
// 以变电站母线段为上游起点，沿拓扑连接 DFS 定位故障点并划分着色范围，
// 详见 TopoAnalysisService.FaultColor 注释。
func (t *topoAnalysisService) FaultColor(ctx context.Context, fileName string, id string) (*api.FaultColorRespDTO, error) {
	if fileName == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "文件名为空")
	}
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "Id为空")
	}
	// 1) 变电站列表（复用 GetSubstationList，等价 Java getSubstationList）
	substations, err := t.GetSubstationList(ctx, fileName)
	if err != nil {
		return nil, err
	}
	if len(substations) == 0 {
		return nil, errcode.New(errcode.GraphErrNoSubstation,
			bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false})
	}
	// 2) 变电站下母线段（等价 Java (n:BusbarSection)-[:EquipmentContainer]->(m:Substation{id}) 取第一条）
	busbarID, err := t.querySubstationBusbarID(ctx, substations[0].ID)
	if err != nil {
		return nil, err
	}
	// 3) 本图全量邻接（等价 Java queryRelationship(:Connect, fileName=X)），DFS 划分上/下游
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, fileName, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	return partitionFaultColor(graph, busbarID, id), nil
}

// querySubstationBusbarID 查询变电站下的母线段 ID（取第一条）。
func (t *topoAnalysisService) querySubstationBusbarID(ctx context.Context, substationID string) (string, error) {
	query := "MATCH (n:BusbarSection)-[:EquipmentContainer]->(m:Substation {id: $substationId}) RETURN n"
	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, map[string]interface{}{"substationId": substationID}, nil)
	if err != nil {
		return "", err
	}
	if !result.Next() {
		return "", errcode.New(errcode.GraphErrSubstationNoBusbar,
			bizerr.ResponsePolicy{HTTPStatus: http.StatusOK, Success: false},
			bizerr.Params{"SubstationID": substationID})
	}
	n, _ := result.Record().Get("n")
	node, err := convertToGraphNode(n)
	if err != nil {
		return "", err
	}
	return node.ID, nil
}

// partitionFaultColor 在图邻接上从母线段出发 DFS 定位故障点并划分上/下游（纯图算法，便于单测）。
//
// 对齐 Java ColorServiceImpl.faultColor 的遍历语义：
//   - DFS 找到故障点即停，故障点自身不进已访问集合（对齐 Java break 时机）；
//   - FaultUpstream = 已访问集合中的非 ConnectivityNode 节点；
//   - FaultDownstream = 邻接表全部键（等价 Java map.keySet()）减已访问集合，
//     再滤掉 ConnectivityNode——故障点自身会出现在下游中（与 Java 行为一致）；
//   - 故障点未命中时 FaultPoint 为空，上游为全部可达节点。
//
// 邻居按 ID 排序入栈，保证结果可复现（Java 依赖图库返回顺序，不保证稳定）。
func partitionFaultColor(graph *model.Graph, busbarID, faultID string) *api.FaultColorRespDTO {
	resp := &api.FaultColorRespDTO{
		FaultUpstream:   make([]*api.NodeDTO, 0),
		FaultDownstream: make([]*api.NodeDTO, 0),
	}
	visited := make(map[string]struct{})
	stack := []string{busbarID}
	for len(stack) > 0 {
		currentID := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if currentID == faultID {
			if node := graph.GraphNodes[currentID]; node != nil {
				resp.FaultPoint = graphNodeToNodeDTO(node)
			}
			break // 故障点不进 visited（对齐 Java break 时机）
		}
		visited[currentID] = struct{}{}
		for _, neighborID := range sortedAdjIDs(graph, currentID) {
			if _, seen := visited[neighborID]; !seen {
				stack = append(stack, neighborID)
			}
		}
	}
	// 上游：已访问集合中的非 ConnectivityNode
	for _, nodeID := range sortedSetIDs(visited) {
		node := graph.GraphNodes[nodeID]
		if node == nil || node.Type == "ConnectivityNode" {
			continue
		}
		resp.FaultUpstream = append(resp.FaultUpstream, graphNodeToNodeDTO(node))
	}
	// 下游：邻接表全部键（等价 Java map.keySet()）减已访问集合，滤掉 ConnectivityNode
	for _, nodeID := range sortedAdjKeys(graph) {
		if _, seen := visited[nodeID]; seen {
			continue
		}
		node := graph.GraphNodes[nodeID]
		if node == nil || node.Type == "ConnectivityNode" {
			continue
		}
		resp.FaultDownstream = append(resp.FaultDownstream, graphNodeToNodeDTO(node))
	}
	return resp
}

// graphNodeToNodeDTO 图节点 → NodeDTO（对齐 Java NodeConverter.nodeToNodeDTO：id/mRID/type/name/graphId）。
func graphNodeToNodeDTO(node *model.GraphNode) *api.NodeDTO {
	return &api.NodeDTO{
		ID:      node.ID,
		MRID:    node.GetProperty("mRID"),
		Type:    node.Type,
		Name:    node.Name,
		GraphID: node.GetProperty("fileName"),
	}
}

// sortedSetIDs 返回集合元素的有序切片。
func sortedSetIDs(set map[string]struct{}) []string {
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// sortedAdjKeys 返回邻接表全部键的有序切片（等价 Java queryRelationship 结果的 map.keySet()）。
func sortedAdjKeys(graph *model.Graph) []string {
	ids := make([]string, 0, len(graph.AdjacencyList))
	for id := range graph.AdjacencyList {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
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
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[拓扑分析] 开始 GetPowerSupplyRangeColor graphId=%s stationId=%s", graphId, stationId)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[拓扑分析] 结束 GetPowerSupplyRangeColor graphId=%s stationId=%s elapsed=%dms", graphId, stationId, time.Since(start).Milliseconds())
	}()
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

func (t *topoAnalysisService) QueryFeederByOutputSwitchId(ctx context.Context, outputSwitchId string) (*api.FeederDTO, error) {

	_ = ctx
	if outputSwitchId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "开关id不能为空")
	}
	query := `MATCH (c:Feeder)<-[:EquipmentContainer]-(a:ACLineSegment)-[:Connect]->(:ConnectivityNode)-[:Connect]->(b:Breaker{PSRType:'PD_30500000'})
WHERE b.id = $outputSwitchId AND b.EquipmentContainer STARTS WITH 'PD_30000000_' RETURN c`

	params := map[string]interface{}{
		"outputSwitchId": outputSwitchId,
	}

	result, err := t.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		return nil, err
	}
	for result.Next() {
		record := result.Record()
		nodeVal, exists := record.Get("c")
		if !exists {
			continue
		}

		node, err := convertToGraphNode(nodeVal)
		if err != nil {
			log.Errorf("转换馈线节点数据失败: %v", err)
			continue
		}

		// 转换为FeederDTO
		feederDTO := &api.FeederDTO{
			MainFeederGraphId: node.GetProperty("mainFeederGraphId"),
			NodeDTO: api.NodeDTO{
				ID:      node.ID,
				MRID:    node.GetProperty("mRID"),
				Type:    node.Type,
				Name:    node.Name,
				GraphID: node.GetProperty("fileName"),
			},
		}
		return feederDTO, nil
	}
	dasmiddleware.WarnfCtx(ctx, "[拓扑分析] 未找到开关所属的馈线 outputSwitchId=%s", outputSwitchId)
	return nil, errors.WithCode(code.ErrBusinessCode, "未找到%s开关所属的馈线", outputSwitchId)
}

func (t *topoAnalysisService) GetRunMode(ctx context.Context, graphId string) (*api.RunModeDTO, error) {
	graph, err := t.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	// 找出所有的电源点
	powerNodes := make([]*model.GraphNode, 0)
	for _, node := range graph.GraphNodes {
		if node.Type == "SynchronousMachine" || node.IsLinkedSwitch() {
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
	xlgd := t.calculateLinePowerSupply(ctx, allPowerPaths, orderedSwitchIds)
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
func (t *topoAnalysisService) calculateLinePowerSupply(ctx context.Context, allPowerPaths [][]*model.GraphNode, orderedSwitchIds []string) []*api.LinePowerSupply {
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
	nodes, err := t.srv.TopoToolbox().GetGraphNodeByIds(ctx, ids)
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
