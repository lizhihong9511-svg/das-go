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
func FindUpstreamEquipments(parentMap map[string]string, nodes map[string]*graphapi.SwitchDTO,
	startSwitch *graphapi.SwitchDTO) []*graphapi.SwitchDTO {

	upstreamSet := make(map[string]*graphapi.SwitchDTO)
	if startSwitch == nil || startSwitch.ID == "" {
		return []*graphapi.SwitchDTO{}
	}

	startID := startSwitch.ID
	currentID := startID

	// 循环向上找父ID，直到没有父节点
	for {
		// 获取当前节点的父ID
		parentID, hasParent := parentMap[currentID]
		if !hasParent || parentID == "" {
			break
		}
		// 通过ID从Nodes中拿到设备DTO
		parentDTO, exists := nodes[parentID]
		if !exists || parentDTO == nil {
			break
		}
		// 去重加入上游集合
		upstreamSet[parentID] = parentDTO

		// 迭代向上
		currentID = parentID
	}
	// map转切片返回
	result := make([]*graphapi.SwitchDTO, 0, len(upstreamSet))
	for _, dto := range upstreamSet {
		result = append(result, dto)
	}
	return result
}

// FindDownstreamEquipments
// ===================== 2. 查找所有下游设备（BFS 广度优先）适配ID拓扑结构 =====================
func FindDownstreamEquipments(
	adjacencyMap map[string]map[string]struct{},
	nodes map[string]*graphapi.SwitchDTO,
	startSwitch *graphapi.SwitchDTO,
) []*graphapi.SwitchDTO {

	downstreamSet := make(map[string]*graphapi.SwitchDTO)
	visited := make(map[string]struct{})

	if startSwitch == nil || adjacencyMap == nil || nodes == nil {
		return []*graphapi.SwitchDTO{}
	}

	startID := startSwitch.ID
	queue := []*graphapi.SwitchDTO{startSwitch}
	visited[startID] = struct{}{}

	// BFS 广度优先遍历下游
	for len(queue) > 0 {
		// 队首出队
		current := queue[0]
		queue = queue[1:]
		currentID := current.ID

		// 根据当前节点ID获取所有子节点ID集合
		childIDs, hasChild := adjacencyMap[currentID]
		if !hasChild {
			continue
		}

		// 遍历所有子设备ID
		for childID := range childIDs {
			if _, ok := visited[childID]; ok {
				continue
			}
			visited[childID] = struct{}{}

			// 通过ID拿到设备DTO
			childDTO, exists := nodes[childID]
			if !exists || childDTO == nil {
				continue
			}

			// 排除起始节点，加入下游结果集
			if childID != startID {
				downstreamSet[childID] = childDTO
			}

			queue = append(queue, childDTO)
		}
	}

	// map转切片返回
	result := make([]*graphapi.SwitchDTO, 0, len(downstreamSet))
	for _, dto := range downstreamSet {
		result = append(result, dto)
	}
	return result
}
