package utils

import (
	"container/list"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// TreeSensitivityUtil 树形灵敏度计算工具
// 作用：提供基于树形拓扑结构的灵敏度矩阵计算方法
// 必要性：核心工具类，用于计算电压灵敏度和电流灵敏度矩阵

// DFSMarkPath DFS递归标记路径，构建可达性矩阵
// 作用：通过深度优先搜索标记节点间的可达关系
// 必要性：构建拓扑矩阵的基础方法
func DFSMarkPath(currentNode int, pathHistory []int, T [][]int, tree map[int][]int) {
	// 当前节点可以到达自身
	T[currentNode][currentNode] = 1

	// 当前节点可以到达所有祖先
	for _, ancestor := range pathHistory {
		T[currentNode][ancestor] = 1
	}

	// 递归处理子节点
	if children, ok := tree[currentNode]; ok {
		for _, child := range children {
			newPathHistory := make([]int, len(pathHistory))
			copy(newPathHistory, pathHistory)
			newPathHistory = append(newPathHistory, currentNode)
			DFSMarkPath(child, newPathHistory, T, tree)
		}
	}
}

// FindAdjacentPairs 找到相邻的活跃节点对
// 作用：从可达性矩阵的一行中提取相邻的活跃节点对
// 必要性：用于计算灵敏度时确定影响路径
func FindAdjacentPairs(row []int) [][]int {
	// 1. 提取所有值为 1 的节点索引
	activeNodes := make([]int, 0)
	for i, val := range row {
		if val == 1 {
			activeNodes = append(activeNodes, i)
		}
	}

	// 2. 找到相邻的活跃节点对
	adjacentPairs := make([][]int, 0)
	for i := 0; i < len(activeNodes)-1; i++ {
		u := activeNodes[i]
		v := activeNodes[i+1]
		adjacentPairs = append(adjacentPairs, []int{u, v})
	}
	return adjacentPairs
}

// CalculateSensitivityOld 旧版灵敏度计算（基于电压数组）
// 作用：根据相邻节点对、电压和电阻计算灵敏度（旧版本）
// 必要性：保留旧版计算方法用于兼容性
func CalculateSensitivityOld(adjacentPairs [][]int, voltage []float64, resistance []float64, edgeMap map[string]int) float64 {
	sensitivityP := 0.0
	if len(adjacentPairs) == 0 {
		return 0
	}
	for _, pair := range adjacentPairs {
		key := fmt.Sprintf("%d,%d", pair[0], pair[1])
		edgeIndex, ok := edgeMap[key]
		if ok {
			R := resistance[edgeIndex-1]
			U := voltage[edgeIndex]
			sensitivityP += -(R / U)
		}
	}
	return sensitivityP
}

// CalculateSensitivityNew 新版灵敏度计算（基于单一电压值）
// 作用：根据相邻节点对、单一电压值和电阻计算灵敏度
// 必要性：新版计算方法，提高计算效率
func CalculateSensitivityNew(adjacentPairs [][]int, voltage float64, resistance []float64, edgeMap map[string]int) float64 {
	sensitivityP := 0.0
	if len(adjacentPairs) == 0 {
		return 0
	}
	for _, pair := range adjacentPairs {
		key := fmt.Sprintf("%d,%d", pair[0], pair[1])
		edgeIndex, ok := edgeMap[key]
		if ok {
			R := resistance[edgeIndex-1]
			sensitivityP += -(R / voltage)
		}
	}
	return sensitivityP
}

// CalculateSensitivityMatrix 计算电压灵敏度矩阵
// 作用：根据树结构、节点列表、电压和阻抗计算完整的灵敏度矩阵
// 必要性：核心方法，用于计算电压对有功和无功的灵敏度
func CalculateSensitivityMatrix(
	tree map[int][]int,
	nodes []int,
	voltage []float64,
	resistance []float64,
	impedance []float64) *api.SensitivityOut {

	n := len(nodes)
	// 输入验证
	if len(voltage) != n {
		panic(fmt.Sprintf("Voltage must be of length %d", n))
	}
	if len(resistance) != n-1 || len(impedance) != n-1 {
		panic(fmt.Sprintf("Resistance and impedance must be of length %d", n-1))
	}

	// 生成边映射 (parent, child) -> childIndex
	edgeMap := make(map[string]int)
	for parent, children := range tree {
		for _, child := range children {
			key := fmt.Sprintf("%d,%d", parent, child)
			edgeMap[key] = child // 使用边索引作为值
		}
	}

	// 初始化拓扑矩阵
	topologicalMatrix := make([][]int, n)
	for i := range topologicalMatrix {
		topologicalMatrix[i] = make([]int, n)
	}

	// 构建可达性矩阵
	DFSMarkPath(nodes[0], []int{}, topologicalMatrix, tree)

	// 初始化灵敏度矩阵
	sensitivityP := make([][]float64, n)
	sensitivityQ := make([][]float64, n)
	for i := range sensitivityP {
		sensitivityP[i] = make([]float64, n)
		sensitivityQ[i] = make([]float64, n)
	}

	// 计算灵敏度矩阵
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			// 计算 row = topologicalMatrix[i] & topologicalMatrix[j]
			row := make([]int, n)
			for k := 0; k < n; k++ {
				row[k] = topologicalMatrix[i][k] & topologicalMatrix[j][k]
			}

			// 找到相邻节点对
			adjacentPairs := FindAdjacentPairs(row)

			// 计算灵敏度
			sensitivityP[i][j] = CalculateSensitivityNew(adjacentPairs, voltage[i], resistance, edgeMap)
			sensitivityQ[i][j] = CalculateSensitivityNew(adjacentPairs, voltage[i], impedance, edgeMap)
		}
	}

	// 返回结果
	return &api.SensitivityOut{
		SensitivityP: sensitivityP,
		SensitivityQ: sensitivityQ,
		Tree:         tree,
	}
}

// CalculateLoadSensitivityMatrix 重过载灵敏度矩阵
// 作用：计算重过载场景下的电流灵敏度矩阵
// 必要性：核心方法，用于重过载判断和电流灵敏度分析
func CalculateLoadSensitivityMatrix(tree map[int][]int, nodes []int) *api.SensitivityOut {
	n := len(nodes)
	sensitivityP := make([][]float64, n)
	sensitivityQ := make([][]float64, n)
	for i := range sensitivityP {
		sensitivityP[i] = make([]float64, n)
		sensitivityQ[i] = make([]float64, n)
	}

	// 遍历每个节点作为父节点
	for j := 0; j < n; j++ {
		descendants := getDescendants(tree, j)
		for _, i := range descendants {
			sensitivityP[i][j] = 1
			sensitivityQ[i][j] = 1
		}
	}

	return &api.SensitivityOut{
		SensitivityP: sensitivityP,
		SensitivityQ: sensitivityQ,
		Tree:         tree,
	}
}

// getDescendants 获取节点j的所有后代节点（包括自身）
// 作用：通过BFS遍历获取指定节点的所有后代节点
// 必要性：用于重过载灵敏度矩阵计算
func getDescendants(tree map[int][]int, j int) []int {
	descendants := make([]int, 0)
	descendants = append(descendants, j) // 包含自身
	queue := list.New()
	queue.PushBack(j)

	for queue.Len() > 0 {
		elem := queue.Front()
		current := elem.Value.(int)
		queue.Remove(elem)

		children := tree[current]
		for _, child := range children {
			// 检查是否已包含
			found := false
			for _, d := range descendants {
				if d == child {
					found = true
					break
				}
			}
			if !found {
				descendants = append(descendants, child)
				queue.PushBack(child)
			}
		}
	}
	return descendants
}
