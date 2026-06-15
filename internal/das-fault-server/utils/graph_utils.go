package utils

import graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"

/**
 * @author wangshuo1
 * @time 2026/6/2 17:18
 * @desc
 * @version 1.0
 */

// FindUpstreamEquipments
// ===================== 1. 查找所有上游设备（向上遍历父节点）=====================
func FindUpstreamEquipments(parentMap map[*graphapi.SwitchDTO]*graphapi.SwitchDTO,
	startSwitch *graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	// Go 用 map 模拟 Set 去重
	upstreamSet := make(map[string]*graphapi.SwitchDTO)
	idAdjacencyMap := make(map[string]*graphapi.SwitchDTO)

	// 构建 ID -> 父节点 映射
	for node, parent := range parentMap {
		idAdjacencyMap[node.ID] = parent
	}

	if startSwitch == nil {
		return []*graphapi.SwitchDTO{}
	}

	startID := startSwitch.ID
	current := startSwitch

	// 向上遍历所有祖先
	for current != nil {
		currentID := current.ID

		// 非起点才加入上游集合
		if currentID != startID {
			upstreamSet[currentID] = current
		}

		// 找父节点
		current = idAdjacencyMap[currentID]
	}

	// map 转 slice 返回
	result := make([]*graphapi.SwitchDTO, 0, len(upstreamSet))
	for _, dto := range upstreamSet {
		result = append(result, dto)
	}
	return result
}

// FindDownstreamEquipments
// ===================== 2. 查找所有下游设备（BFS 广度优先）=====================
func FindDownstreamEquipments(adjacencyMap map[*graphapi.SwitchDTO]map[*graphapi.SwitchDTO]struct{},
	startSwitch *graphapi.SwitchDTO) []*graphapi.SwitchDTO {

	downstreamSet := make(map[string]*graphapi.SwitchDTO)
	visited := make(map[string]struct{})
	idAdjacencyMap := make(map[string]map[*graphapi.SwitchDTO]struct{})

	// 构建 ID -> 子节点列表 映射
	for node, children := range adjacencyMap {
		idAdjacencyMap[node.ID] = children
	}

	if startSwitch == nil || adjacencyMap == nil {
		return []*graphapi.SwitchDTO{}
	}

	startID := startSwitch.ID
	queue := []*graphapi.SwitchDTO{startSwitch}
	visited[startID] = struct{}{}

	// BFS
	for len(queue) > 0 {
		// 出队
		current := queue[0]
		queue = queue[1:]
		currentID := current.ID

		// 遍历子节点
		children := idAdjacencyMap[currentID]
		for child := range children {
			childID := child.ID
			if _, ok := visited[childID]; !ok {
				visited[childID] = struct{}{}

				// 非起点加入下游集合
				if childID != startID {
					downstreamSet[childID] = child
				}

				queue = append(queue, child)
			}
		}
	}

	// 转 slice 返回
	result := make([]*graphapi.SwitchDTO, 0, len(downstreamSet))
	for _, dto := range downstreamSet {
		result = append(result, dto)
	}
	return result
}
