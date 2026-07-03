package model

import (
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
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

	var defaultDepth = viper.GetInt("graph.default_depth")
	if maxDepth != nil {
		defaultDepth = *maxDepth
	}
	if defaultDepth <= 0 {
		defaultDepth = 200
	}

	count := 0
	for len(queue) > 0 {
		count++
		currentPath := queue[0]
		queue = queue[1:] // dequeue

		currentNode := currentPath[len(currentPath)-1]

		if len(currentPath) > defaultDepth {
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
