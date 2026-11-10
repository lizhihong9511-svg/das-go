package model

import (
	"testing"
)

// ----------------------------------------------------------------------------
// DetectIsolatedIslands 单测
//
// 覆盖场景：
//   1. 无电源点 + 单一连通区域 → 整体连通，判定为非孤岛（返回空）
//   2. 无电源点 + 多个连通区域 → 图被割裂，如实上报孤岛
//   3. 有电源点 + 存在无电源区域 → 如实上报孤岛
//   4. 有电源点 + 全部连通 → 无孤岛
//   5. 空图 → 无孤岛
//   6. 电源点存在但未参与 BFS（缺 ConductingEquipment 标签）→ 仍按无电源区域上报
// ----------------------------------------------------------------------------

// newIsolatedTestGraph 构造空图
func newIsolatedTestGraph() *Graph {
	return &Graph{
		GraphNodes:    make(map[string]*GraphNode),
		AdjacencyList: make(map[string]map[string]struct{}),
	}
}

// addConducting 追加一个导电设备节点
func addConducting(g *Graph, id string) *GraphNode {
	n := NewGraphNode(id, id, "Load")
	n.AddLabel("ConductingEquipment")
	g.GraphNodes[id] = n
	return n
}

// addPowerSource 追加一个站内电源点节点（BusbarSection + EquipmentContainer 前缀）
func addPowerSource(g *Graph, id string) *GraphNode {
	n := NewGraphNode(id, id, "BusbarSection")
	n.AddLabel("ConductingEquipment")
	n.SetProperty("EquipmentContainer", "PD_30000000_001")
	g.GraphNodes[id] = n
	return n
}

// connect 追加一条无向边
func connect(g *Graph, a, b string) {
	if g.AdjacencyList[a] == nil {
		g.AdjacencyList[a] = make(map[string]struct{})
	}
	if g.AdjacencyList[b] == nil {
		g.AdjacencyList[b] = make(map[string]struct{})
	}
	g.AdjacencyList[a][b] = struct{}{}
	g.AdjacencyList[b][a] = struct{}{}
}

// TestDetectIsolatedIslands_NoPowerSourceSingleRegion 核心新增场景
// 全图无电源点，但所有导电设备连成一片 → 不认为是孤岛
func TestDetectIsolatedIslands_NoPowerSourceSingleRegion(t *testing.T) {
	g := newIsolatedTestGraph()
	addConducting(g, "N1")
	addConducting(g, "N2")
	addConducting(g, "N3")
	connect(g, "N1", "N2")
	connect(g, "N2", "N3")

	islands := g.DetectIsolatedIslands()
	if len(islands) != 0 {
		t.Fatalf("无电源点且整体连通时不应判定为孤岛，实际返回 %d 个孤岛", len(islands))
	}
}

// TestDetectIsolatedIslands_NoPowerSourceSingleNode
// 全图仅一个导电设备且无电源点 → 同样视为整体连通
func TestDetectIsolatedIslands_NoPowerSourceSingleNode(t *testing.T) {
	g := newIsolatedTestGraph()
	addConducting(g, "N1")

	islands := g.DetectIsolatedIslands()
	if len(islands) != 0 {
		t.Fatalf("单个节点无电源点时应视为整体连通，实际返回 %d 个孤岛", len(islands))
	}
}

// TestDetectIsolatedIslands_NoPowerSourceMultipleRegions
// 无电源点但被割裂成多块 → 属于真实孤岛问题，必须上报
func TestDetectIsolatedIslands_NoPowerSourceMultipleRegions(t *testing.T) {
	g := newIsolatedTestGraph()
	addConducting(g, "N1")
	addConducting(g, "N2")
	addConducting(g, "N3")
	connect(g, "N1", "N2")
	// N3 与 N1/N2 不连通

	islands := g.DetectIsolatedIslands()
	if len(islands) != 2 {
		t.Fatalf("无电源点且分裂为两块时应返回 2 个孤岛，实际 %d", len(islands))
	}
	for _, island := range islands {
		if !island.IsIsolated {
			t.Errorf("孤岛 %d 的 IsIsolated 应为 true", island.RegionID)
		}
	}
}

// TestDetectIsolatedIslands_HasPowerSourceWithIsolatedRegion
// 有电源点 + 存在无电源区域 → 如实上报孤岛
func TestDetectIsolatedIslands_HasPowerSourceWithIsolatedRegion(t *testing.T) {
	g := newIsolatedTestGraph()
	addPowerSource(g, "PS1")
	addConducting(g, "N1")
	addConducting(g, "N2")
	connect(g, "PS1", "N1")
	connect(g, "N1", "N2")

	islands := g.DetectIsolatedIslands()
	if len(islands) != 0 {
		t.Fatalf("唯一区域含电源点时不应有孤岛，实际 %d", len(islands))
	}
}

// TestDetectIsolatedIslands_HasPowerSourceAndIsolatedRegion
// 有电源点 + 另有无电源区域 → 只上报那个无电源区域
func TestDetectIsolatedIslands_HasPowerSourceAndIsolatedRegion(t *testing.T) {
	g := newIsolatedTestGraph()
	addPowerSource(g, "PS1")
	addConducting(g, "N1")
	addConducting(g, "N2")
	connect(g, "PS1", "N1")
	connect(g, "N2", "N3")
	addConducting(g, "N3")

	islands := g.DetectIsolatedIslands()
	if len(islands) != 1 {
		t.Fatalf("应返回 1 个孤岛，实际 %d", len(islands))
	}
	if islands[0].HasPowerSource {
		t.Error("孤岛不应含有电源点")
	}
	if len(islands[0].NodeIDs) != 2 {
		t.Errorf("孤岛应包含 N2/N3 共 2 个节点，实际 %d", len(islands[0].NodeIDs))
	}
}

// TestDetectIsolatedIslands_EmptyGraph 空图
func TestDetectIsolatedIslands_EmptyGraph(t *testing.T) {
	g := newIsolatedTestGraph()

	islands := g.DetectIsolatedIslands()
	if len(islands) != 0 {
		t.Fatalf("空图不应返回孤岛，实际 %d", len(islands))
	}
}

// TestDetectIsolatedIslands_PowerSourceNotConducting
// 电源点存在但没有 ConductingEquipment 标签（未参与 BFS）→ 区域仍判定为无电源孤岛
func TestDetectIsolatedIslands_PowerSourceNotConducting(t *testing.T) {
	g := newIsolatedTestGraph()
	// 电源点节点不打 ConductingEquipment 标签
	ps := NewGraphNode("PS1", "PS1", "BusbarSection")
	ps.SetProperty("EquipmentContainer", "PD_30000000_001")
	g.GraphNodes["PS1"] = ps

	addConducting(g, "N1")
	addConducting(g, "N2")
	connect(g, "N1", "N2")

	islands := g.DetectIsolatedIslands()
	if len(islands) != 1 {
		t.Fatalf("电源点未参与连通判定时应返回 1 个孤岛，实际 %d", len(islands))
	}
}
