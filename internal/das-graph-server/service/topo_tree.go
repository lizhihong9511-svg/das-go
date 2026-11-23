package service

import (
	"context"
	"sort"
	"strings"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// TopoTreeService 拓扑树查询服务接口。
//
// 真实图结构（Cypher 推断）：
//
//	母线(BusbarSection) ↔ CN(ConnectivityNode) ↔ 出线开关(Breaker) ↔ CN ↔ ACLineSegment ↔ Feeder
//	  ^站内                ^透明                  ^站内(本服务的根)         ^透明    ^馈线
//
// EquipmentContainer 前缀规则：
//   - 以 "PD_30000000_" 开头 = 站内设备（母线、出线开关、站内其他开关）
//   - 为空 = ConnectivityNode（CN）
//   - 其他 = 馈线设备（ACLineSegment 等）
//
// DFS 方向规则（核心）：
//   - 站内设备（isIndoor）任何深度都跳过 —— 它是上游方向
//   - 馈线设备进 children，递归
//   - 与 Java 版一致：CN 透明化逻辑未启用，CN 作为普通子节点进入 children
type TopoTreeService interface {
	// QueryOutputSwitchTopoTree 查询图中全部出线开关的下游拓扑树。
	//
	// 每个出线开关对应一棵树，树只展开下游（馈线侧）；站内母线侧被跳过。
	// 业务上只查实时断面（一级图、深度上限 50，与 Java 版硬编码默认值一致）。
	QueryOutputSwitchTopoTree(ctx context.Context, graphId string) (*api.TopoTreeResponseDTO, error)
}

// topoTreeService TopoTreeService 默认实现
type topoTreeService struct {
	srv *Service
}

func newTopoTreeService(srv *Service) TopoTreeService {
	return &topoTreeService{srv: srv}
}

// indoorContainerPrefix 站内设备容器前缀（母线/出线开关/站内其他开关）
const indoorContainerPrefix = "PD_30000000_"

// aclineSegmentType 交流线段类型（CIM 模型）
const aclineSegmentType = "ACLineSegment"

// defaultTreeMaxDepth 树的最大深度默认值，防止异常图数据导致递归过深
const defaultTreeMaxDepth = 50

// QueryOutputSwitchTopoTree 查询图中全部出线开关的下游拓扑树。
//
// Java 原版注意点：assetKindMap 在 Java 里是实例字段（this.assetKindMap），
// Go 侧改为方法内局部变量传递，消除共享可变状态。
func (s *topoTreeService) QueryOutputSwitchTopoTree(ctx context.Context, graphId string) (*api.TopoTreeResponseDTO, error) {
	if strings.TrimSpace(graphId) == "" {
		return nil, errors.New("graphId 不能为空")
	}

	// 硬编码默认值：一级图、深度上限 50。
	// 注意：业务上只查实时断面（实时态为默认状态，无需显式设态）。
	maxDepth := defaultTreeMaxDepth

	// 预加载资产类型映射：ACLineSegment 的 Assets → ProductAssetModel 名称（用于 kind 字段）
	assetKindMap, err := s.srv.BalanceService().QueryAssetKindMapByGraphId(ctx, graphId)
	if err != nil {
		return nil, err
	}
	if assetKindMap == nil {
		assetKindMap = map[string]string{}
	}

	graph, err := s.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	if graph == nil || len(graph.AdjacencyList) == 0 {
		// 与 Java 版一致：空图返回空树列表（trees 非 nil，序列化为 []）
		return &api.TopoTreeResponseDTO{
			GraphID: graphId,
			Trees:   make([]*api.TreeNodeDTO, 0),
		}, nil
	}

	// 邻接表：节点 ID → 邻居节点列表（图查询已保证双向，邻居按 ID 排序保证输出稳定）
	adj := make(map[string][]*model.GraphNode, len(graph.AdjacencyList))
	for nodeId, refs := range graph.AdjacencyList {
		neighbors := make([]*model.GraphNode, 0, len(refs))
		for refId := range refs {
			nb, ok := graph.GraphNodes[refId]
			if !ok {
				continue
			}
			neighbors = append(neighbors, nb)
		}
		sort.Slice(neighbors, func(i, j int) bool { return neighbors[i].ID < neighbors[j].ID })
		adj[nodeId] = neighbors
	}

	// 对每个出线开关做 DFS，构建一棵下游树（根按 ID 排序；Java 版 HashMap 遍历无序）
	rootIds := make([]string, 0)
	for id, node := range graph.GraphNodes {
		if node.IsOutputSwitch() {
			rootIds = append(rootIds, id)
		}
	}
	sort.Strings(rootIds)

	trees := make([]*api.TreeNodeDTO, 0, len(rootIds))
	for _, rootId := range rootIds {
		root := graph.GraphNodes[rootId]
		visited := map[string]bool{root.ID: true}
		treeRoot := &api.TreeNodeDTO{
			ID:         root.ID,
			Attributes: toTreeAttributes(root, assetKindMap),
			Children:   make([]*api.TreeNodeDTO, 0),
		}
		dfsDownstream(root.ID, adj, visited, 0, maxDepth, treeRoot, assetKindMap)
		trees = append(trees, treeRoot)
	}

	// debug: 打印每棵树的实际深度 + 节点数（方便排查拓扑树规模）
	for i, tree := range trees {
		log.Debugf("[TopoTree] graphId=%s, tree=%d/%d, rootId=%s, maxDepth=%d, nodeCount=%d",
			graphId, i+1, len(trees), tree.ID, calculateTreeMaxDepth(tree), countTreeNodes(tree))
	}
	log.Debugf("[TopoTree] graphId=%s summary: treeCount=%d", graphId, len(trees))

	return &api.TopoTreeResponseDTO{
		GraphID:   graphId,
		TreeCount: len(trees),
		Trees:     trees,
	}, nil
}

// dfsDownstream 从 nodeID 出发向下游 DFS 展开，结果写入 parent.Children。
//
// 三类邻居的处理：
//   - 站内设备（isIndoorNode）→ 跳过（任何深度都是上游方向）
//   - 馈线设备 → 进 children 后递归
//
// 与 Java 版一致：CN 透明化逻辑未启用（Java 源码中该段被注释），CN 作为普通子节点处理。
func dfsDownstream(nodeID string, adj map[string][]*model.GraphNode, visited map[string]bool,
	depth, maxDepth int, parent *api.TreeNodeDTO, assetKindMap map[string]string) {
	if depth >= maxDepth {
		return
	}
	for _, nb := range adj[nodeID] {
		// 1) 站内设备（上游）任何深度都跳过
		if isIndoorNode(nb) {
			continue
		}
		// 2) 馈线设备：进 children（visited 防回环）
		if visited[nb.ID] {
			continue
		}
		visited[nb.ID] = true
		child := &api.TreeNodeDTO{
			ID:         nb.ID,
			ParentID:   parent.ID,
			Attributes: toTreeAttributes(nb, assetKindMap),
			Children:   make([]*api.TreeNodeDTO, 0),
		}
		parent.Children = append(parent.Children, child)
		dfsDownstream(nb.ID, adj, visited, depth+1, maxDepth, child, assetKindMap)
	}
}

// isIndoorNode 判断节点是否是站内设备（EquipmentContainer 以 PD_30000000_ 开头）
func isIndoorNode(node *model.GraphNode) bool {
	if node == nil {
		return false
	}
	container := node.GetProperty("EquipmentContainer")
	return container != "" && strings.HasPrefix(container, indoorContainerPrefix)
}

// toTreeAttributes 把节点业务属性平铺成 Map，便于前端直接读取。
//
// 遍历节点全部 CIM 属性，除 fileName/file 外全部塞入 attributes。
// ACLineSegment 的 kind 不在 properties 里（来自资产映射），单独塞。
func toTreeAttributes(node *model.GraphNode, assetKindMap map[string]string) map[string]string {
	attrs := make(map[string]string, len(node.Properties)+1)
	// 1) properties 里除 fileName/file 外的所有字段直接塞进 attrs
	for key, value := range node.Properties {
		if key == "fileName" || key == "file" {
			continue
		}
		attrs[key] = value
	}
	// 2) ACLineSegment 的 kind 不在 properties 里（来自资产映射），单独塞
	if aclineSegmentType == node.Type {
		assets := node.GetProperty("Assets")
		kind, ok := assetKindMap[assets]
		if !ok {
			kind = ""
		}
		attrs["kind"] = kind
	}
	return attrs
}

// calculateTreeMaxDepth 计算树的最大深度（根节点算第 1 层；空 children 算 1）
func calculateTreeMaxDepth(node *api.TreeNodeDTO) int {
	if node == nil {
		return 0
	}
	if len(node.Children) == 0 {
		return 1
	}
	maxChild := 0
	for _, child := range node.Children {
		if d := calculateTreeMaxDepth(child); d > maxChild {
			maxChild = d
		}
	}
	return 1 + maxChild
}

// countTreeNodes 计算树的总节点数（含根）
func countTreeNodes(node *api.TreeNodeDTO) int {
	if node == nil {
		return 0
	}
	n := 1
	for _, child := range node.Children {
		n += countTreeNodes(child)
	}
	return n
}
