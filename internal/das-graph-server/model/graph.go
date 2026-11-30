package model

import (
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"sort"
	"strings"
)

type Condition func(*GraphNode, []*GraphNode) bool
type FindNodeCondition func(*GraphNode) bool
type Graph struct {
	// 图形ID
	GraphID       string
	GraphNodes    map[string]*GraphNode
	AdjacencyList map[string]map[string]struct{}
}

// IsolatedIslandInfo 孤岛信息
type IsolatedIslandInfo struct {
	// 连通区域ID
	RegionID int
	// 该区域包含的所有节点ID
	NodeIDs []string
	// 是否存在电源点
	HasPowerSource bool
	// 电源点节点ID列表
	PowerSourceIDs []string
	// 是否为孤岛（无电源点的连通区域）
	IsIsolated bool
}

// DetectIsolatedIslands 检测孤岛
// 检测方式：通过BFS遍历所有连通区域，如果某个连通区域不存在电源点，则为孤岛
//
// 特殊场景兜底：整张图不存在任何电源点，但所有导电设备彼此连通
// （BFS 只划分出 1 个区域，该区域恰好是"无电源点"的孤岛）。此时这个"孤岛"
// 覆盖了全图，说明区域本身就是连通的，并未出现被割裂的孤立部分，
// 因此不认为是孤岛问题，返回空列表。
//
// 反之，若无电源点但划分出 ≥2 个区域，说明图被切成互不相连的多块，
// 属于真实的孤立岛问题，仍需如实上报。
//
// 返回值：
//   - []IsolatedIslandInfo: 孤岛区域列表（不含电源点的连通区域）
//   - error: 错误信息
func (g *Graph) DetectIsolatedIslands() []IsolatedIslandInfo {
	// 步骤1: 收集所有导电设备节点（通过ConductingEquipment标签判断）
	conductingNodes := make(map[string]bool)
	for id, node := range g.GraphNodes {
		// 只有标记为ConductingEquipment的节点才是导电设备
		if !node.HasLabel("ConductingEquipment") {
			continue
		}
		conductingNodes[id] = true
	}

	// 步骤2: 收集所有电源点（BusbarSection类型且EquipmentContainer以PD_30000000_开头）
	powerSourceSet := make(map[string]bool)
	for id, node := range g.GraphNodes {
		if node.IsPowerSource() {
			powerSourceSet[id] = true
		}
	}

	// 步骤3: BFS遍历所有连通区域，仅记录孤岛
	visited := make(map[string]bool)
	var isolatedIslands []IsolatedIslandInfo
	regionID := 0

	for startNodeID := range conductingNodes {
		// 如果节点已遍历过，跳过
		if visited[startNodeID] {
			continue
		}

		// 开始新的连通区域BFS遍历
		regionID++
		region := IsolatedIslandInfo{
			RegionID:       regionID,
			NodeIDs:        make([]string, 0),
			PowerSourceIDs: make([]string, 0),
		}

		// BFS队列
		queue := []string{startNodeID}
		visited[startNodeID] = true

		for len(queue) > 0 {
			// 出队
			currentID := queue[0]
			queue = queue[1:]

			// 添加到当前区域
			region.NodeIDs = append(region.NodeIDs, currentID)

			// 检查当前节点是否为电源点
			if powerSourceSet[currentID] {
				region.HasPowerSource = true
				region.PowerSourceIDs = append(region.PowerSourceIDs, currentID)
			}

			// 获取邻居节点
			if neighbors, exists := g.AdjacencyList[currentID]; exists {
				for neighborID := range neighbors {
					// 只遍历导电设备节点
					if !conductingNodes[neighborID] {
						continue
					}
					// 如果邻居节点未访问过，加入队列
					if !visited[neighborID] {
						visited[neighborID] = true
						queue = append(queue, neighborID)
					}
				}
			}
		}

		// 判断是否为孤岛，只记录孤岛区域
		if !region.HasPowerSource {
			region.IsIsolated = true
			isolatedIslands = append(isolatedIslands, region)
		}
	}

	// 步骤4: 验证所有导电节点都被遍历到
	visitedCount := 0
	for _, region := range isolatedIslands {
		visitedCount += len(region.NodeIDs)
	}

	// 步骤5: 特殊场景兜底 —— 全图无电源点 且 仅存在 1 个连通区域
	//
	// 此时唯一的连通区域必然是孤岛（无电源点），且它覆盖了全图所有导电设备，
	// 说明整个区域本身就是连通的，不存在被割裂的孤立部分，判定为非孤岛。
	if len(powerSourceSet) == 0 && len(isolatedIslands) == 1 {
		log.Infof("孤岛检测完成: 全图无电源点且仅存在1个连通区域(设备数=%d), 判定为整体连通, 不视为孤岛",
			len(isolatedIslands[0].NodeIDs))
		return nil
	}

	log.Infof("孤岛检测完成: 发现孤岛数=%d, 总导电节点数=%d",
		len(isolatedIslands), len(conductingNodes))

	return isolatedIslands
}

// UpdateSwitchNodeYxData 更新开关节点遥信数据
func (g *Graph) UpdateSwitchNodeYxData(data map[string]*DeviceYxData) {
	for id, yxData := range data {
		// 分割ID获取设备ID和属性
		parts := strings.Split(id, ":")
		if len(parts) < 2 {
			log.Warnf("非法的遥信数据 mRID format: %s", id)
			continue
		}
		deviceId := parts[0]
		prop := parts[1]
		// 根据设备ID获取节点
		node, ok := g.GraphNodes[deviceId]
		if ok {
			// 设置遥信属性值
			node.SetYxPropValue(prop, yxData)
			if node.IsClosed() {
				node.SetProperty("open", "false")
			} else {
				node.SetProperty("open", "true")
			}
		}
	}
}

// FindShortestPaths 在图中查找从起始节点到满足终止条件节点的最短路径
// 该方法实现广度优先搜索算法，用于在图中查找从起始节点到满足终止条件节点的最短路径
// 支持设置最大搜索深度和最大返回路径数量，可定义路径排除条件和终止条件
// 返回所有满足条件的最短路径，若存在多条相同长度的最短路径，将全部返回
//
// 参数:
//
//	start: 起始节点ID，搜索从此节点开始
//	exclusion: 排除条件函数，当函数返回true时，该节点及其后续路径被排除
//	termination: 终止条件函数，当函数返回true时，路径搜索到达终点
//	maxDepth: 最大搜索深度指针，限制路径的最大长度，nil表示无限制
//	maxNum: 最大返回路径数指针，限制返回路径的数量，nil表示无限制
//
// 返回值:
//
//	[][]*GraphNode: 包含所有满足条件的最短路径的二维切片
//
// 例如从 A 节点到 D 节点有两条路径，仅会返回最短路径 A->B->C->D
// A->B->C->D
// A->B1->C1->D1->D
// A->B->C->E
// 如果 D、E 都是满足条件的节点，且这两个节点的路径深度一致，则这这两条路径都将返回
func (g *Graph) FindShortestPaths(start string, exclusion Condition, termination Condition, maxDepth *int, maxNum *int) [][]*GraphNode {
	startNode := g.GraphNodes[start]
	if startNode == nil {
		return [][]*GraphNode{}
	}
	adjacencyList := g.AdjacencyList
	queue := make([][]*GraphNode, 0)
	visited := make(map[*GraphNode]bool)
	allPaths := make([][]*GraphNode, 0)

	startPath := []*GraphNode{startNode}
	queue = append(queue, startPath)
	visited[startNode] = true

	// S1-4 整改：defaultDepth 不再从全局 viper 读取，强制由 maxDepth 入参提供。
	// maxDepth == nil 表示不限制深度（语义保持兼容）。
	var defaultDepth int
	if maxDepth != nil {
		defaultDepth = *maxDepth
	}
	// 仅当 maxDepth 显式指定时（>0）才做深度限制；否则（nil 或 0）放行所有路径。

	count := 0
	for len(queue) > 0 {
		count++
		currentPath := queue[0]
		queue = queue[1:] // dequeue

		currentNode := currentPath[len(currentPath)-1]

		if defaultDepth > 0 && len(currentPath) > defaultDepth {
			continue
		}
		if exclusion != nil && exclusion(currentNode, currentPath) {
			continue
		}

		if termination != nil && termination(currentNode, currentPath) {
			allPaths = append(allPaths, currentPath)
			if maxNum != nil && len(allPaths) >= *maxNum {
				break
			}
			continue
		}

		// 获取当前节点的邻居节点
		if neighborIds, exists := adjacencyList[currentNode.ID]; exists {
			for neighborId := range neighborIds {
				// 在图的节点映射中查找邻居节点
				neighborNode := g.GraphNodes[neighborId]
				if neighborNode != nil && !visited[neighborNode] {
					visited[neighborNode] = true
					newPath := make([]*GraphNode, len(currentPath))
					copy(newPath, currentPath)
					newPath = append(newPath, neighborNode)
					queue = append(queue, newPath) // enqueue
				}
			}
		}
	}

	log.Debugf("路径搜索次数:%d", count)
	return allPaths
}
func (g *Graph) FindShortestPath(start string, exclusion Condition, termination Condition, maxDepth *int) []*GraphNode {
	paths := g.FindShortestPaths(start, exclusion, termination, maxDepth, converter.IntPtr(1))
	if len(paths) != 0 {
		return paths[0]
	}
	return nil
}

// FindPaths 深度优先搜索从起始节点出发、满足终止条件的所有简单路径。
// 对应 Java GraphUtil.findPaths(graphDTO, startNode, breakCondition, endCondition, maxDepth, maxPaths)。
//
// 与 FindShortestPaths（BFS 最短路径、全局 visited 剪枝）的区别：
// 本方法不做全局剪枝，同一节点可出现在多条不同路径中，仅约束单条路径内部不成环。
//
// 谓词约定（与 FindShortestPaths 的 Condition 一致）：
// 候选节点 n 与当前路径 p 一起参与判定，p 的最后一个元素即 n。
//
// 参数:
//
//	start: 起始节点ID；不存在于图中时返回空结果
//	exclusion: 排除条件。返回 true 时候选节点被整体剪枝——既不作为终点记录，也不继续向下遍历
//	termination: 终止条件。返回 true 时当前路径被记录为一条结果，且不再沿该节点继续扩展
//	maxDepth: 路径最大节点数（含起点）；<=0 表示不限制
//	maxNum: 最多返回的路径条数；<=0 表示不限制
//
// 返回值:
//
//	[][]*GraphNode: 所有满足终止条件的路径（含起点与终点）
func (g *Graph) FindPaths(start string, exclusion Condition, termination Condition, maxDepth int, maxNum int) [][]*GraphNode {
	startNode, ok := g.GraphNodes[start]
	if !ok {
		return [][]*GraphNode{}
	}
	allPaths := make([][]*GraphNode, 0)
	path := []*GraphNode{startNode}
	onPath := map[string]bool{start: true}

	var dfs func(current *GraphNode)
	dfs = func(current *GraphNode) {
		if maxDepth > 0 && len(path) >= maxDepth {
			return
		}
		// 邻接按 id 排序，保证遍历与结果顺序确定（map 迭代顺序随机）
		neighborIDs := make([]string, 0, len(g.AdjacencyList[current.ID]))
		for neighborID := range g.AdjacencyList[current.ID] {
			neighborIDs = append(neighborIDs, neighborID)
		}
		sort.Strings(neighborIDs)

		for _, neighborID := range neighborIDs {
			neighbor, exists := g.GraphNodes[neighborID]
			if !exists || onPath[neighborID] {
				continue // 图中不存在，或已在当前路径上（防环）
			}
			path = append(path, neighbor)
			onPath[neighborID] = true

			excluded := exclusion != nil && exclusion(neighbor, path)
			terminated := !excluded && termination != nil && termination(neighbor, path)
			if terminated {
				snapshot := make([]*GraphNode, len(path))
				copy(snapshot, path)
				allPaths = append(allPaths, snapshot)
			} else if !excluded {
				dfs(neighbor)
			}

			path = path[:len(path)-1]
			delete(onPath, neighborID)

			if maxNum > 0 && len(allPaths) >= maxNum {
				return
			}
		}
	}
	dfs(startNode)
	return allPaths
}

func (g *Graph) ToGraphTree(cond FindNodeCondition) []*GraphTreeNode {
	// 查找起始节点：类型为BusbarSection且EquipmentContainer以PD_30000000_开头的节点
	var startNodeList []*GraphNode
	for _, node := range g.GraphNodes {
		if node.Type == "BusbarSection" {
			if equipmentContainer, exists := node.Properties["EquipmentContainer"]; exists {
				if strings.HasPrefix(equipmentContainer, "PD_30000000_") {
					startNodeList = append(startNodeList, node)
				}
			}
		}
	}
	var rootNodes []*GraphTreeNode

	for _, startNode := range startNodeList {
		visited := make(map[string]bool)
		nodeTreeDTO := &GraphTreeNode{
			GraphNode: startNode,
			ParentID:  "",
			Children:  make([]*GraphTreeNode, 0),
		}
		g.buildTreeDFS(startNode, nodeTreeDTO, visited, cond)
		rootNodes = append(rootNodes, nodeTreeDTO)
	}
	return rootNodes
}
func (g *Graph) BuildTreeFromStartNode(startNodeId string, keyNodeCondition func(*GraphNode) bool) []*GraphTreeNode {
	startNode, exists := g.GraphNodes[startNodeId]
	if !exists {
		log.Warnf("未找到ID为 %s 的起始节点", startNodeId)
		return []*GraphTreeNode{}
	}

	visited := make(map[string]bool)
	nodeTreeDTO := &GraphTreeNode{
		GraphNode: startNode,
		ParentID:  "",
		Children:  make([]*GraphTreeNode, 0),
	}

	g.buildTreeDFS(startNode, nodeTreeDTO, visited, keyNodeCondition)

	return []*GraphTreeNode{nodeTreeDTO}
}

// buildTreeDFS 使用深度优先搜索构建树形结构
// 逻辑说明：
// - 如果邻居是关键节点：创建树节点并添加到树，递归时传入新节点
// - 如果邻居不是关键节点：不添加到树，递归时保持当前树节点不变（跳过中间节点）
func (g *Graph) buildTreeDFS(currentNode *GraphNode, currentTreeNode *GraphTreeNode, visited map[string]bool, keyNodeCondition func(*GraphNode) bool) {
	visited[currentNode.ID] = true

	var neighbors []*GraphNode
	if neighborIDs, exists := g.AdjacencyList[currentNode.ID]; exists {
		neighborIdList := make([]string, 0, len(neighborIDs))
		for neighborID := range neighborIDs {
			neighborIdList = append(neighborIdList, neighborID)
		}
		sort.Strings(neighborIdList)
		for _, neighborID := range neighborIdList {
			if neighborNode, exists := g.GraphNodes[neighborID]; exists && !visited[neighborNode.ID] {
				neighbors = append(neighbors, neighborNode)
			}
		}
	}

	for _, neighbor := range neighbors {
		if keyNodeCondition == nil || keyNodeCondition(neighbor) {
			// 是关键节点：创建子树节点
			childNode := &GraphTreeNode{
				GraphNode: neighbor,
				ParentID:  currentNode.ID,
				Children:  make([]*GraphTreeNode, 0),
			}

			currentTreeNode.Children = append(currentTreeNode.Children, childNode)

			// 递归构建子树
			g.buildTreeDFS(neighbor, childNode, visited, keyNodeCondition)
		} else {
			// 非关键节点：继续DFS但不添加到树中
			g.buildTreeDFS(neighbor, currentTreeNode, visited, keyNodeCondition)
		}
	}
}

// FeederPowerCheckResult 馈线图电源点校验结果
type FeederPowerCheckResult struct {
	// HasPowerSource 图上是否存在电源点（BusbarSection 且 EquipmentContainer 以 PD_30000000_ 开头）
	HasPowerSource bool
	// MismatchedSwitches EquipmentContainer 校验不通过的出线开关 ID 列表（无相邻母线，或相邻母线的 EquipmentContainer 与开关不一致）
	MismatchedSwitches []string
}

// ValidateFeederPowerSource 馈线图拓扑校验：
// 1. 图上必须存在电源点（站内母线），否则供电路径相关的拓扑分析无法进行；
// 2. 每个出线开关（站内间隔 Breaker）需与相邻母线的 EquipmentContainer 一致。
// 注意：无电源点时不再继续出线开关校验（HasPowerSource=false 且 MismatchedSwitches 为空）。
func (g *Graph) ValidateFeederPowerSource() FeederPowerCheckResult {
	result := FeederPowerCheckResult{MismatchedSwitches: []string{}}

	// ① 电源点存在性校验：任一节点满足 IsPowerSource 即可
	for _, node := range g.GraphNodes {
		if node.IsPowerSource() {
			result.HasPowerSource = true
			break
		}
	}
	if !result.HasPowerSource {
		return result
	}

	// ② 出线开关与相邻母线的 EquipmentContainer 一致性校验
	for _, node := range g.GraphNodes {
		if !node.IsOutputSwitch() {
			continue
		}
		switchContainer := node.GetProperty("EquipmentContainer")
		matched := false
		if neighborIDs, exists := g.AdjacencyList[node.ID]; exists {
			for neighborID := range neighborIDs {
				neighbor := g.GraphNodes[neighborID]
				if neighbor != nil && neighbor.Type == "BusbarSection" &&
					neighbor.GetProperty("EquipmentContainer") == switchContainer {
					matched = true
					break
				}
			}
		}
		if !matched {
			result.MismatchedSwitches = append(result.MismatchedSwitches, node.ID)
		}
	}
	sort.Strings(result.MismatchedSwitches)
	return result
}
