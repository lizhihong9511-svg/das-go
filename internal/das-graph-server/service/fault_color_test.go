package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// aroundColorTestGraph 构造分支测试图：
//
//	LOAD - CN1 - SW_A（开关，截停左侧分支）
//	LOAD - CN1 - CN2 - SW_B（开关）
//
// 即：LOAD-CN1、CN1-SW_A、CN1-CN2、CN2-SW_B 四条边。
func aroundColorTestGraph() *model.Graph {
	load := model.NewGraphNode("LOAD", "负荷", "Load")
	cn1 := model.NewGraphNode("CN1", "cn1", "ConnectivityNode")
	swA := model.NewGraphNode("SW_A", "开关A", "Breaker")
	swA.AddLabel("Switch")
	swA.SetProperty("id", "SW_A") // SwitchDTO.FromMap 从 Properties["id"] 取 ID（真实节点来自图库自带属性）
	cn2 := model.NewGraphNode("CN2", "cn2", "ConnectivityNode")
	swB := model.NewGraphNode("SW_B", "开关B", "LoadBreakSwitch")
	swB.AddLabel("Switch")
	swB.SetProperty("id", "SW_B")
	iso := model.NewGraphNode("ISO", "孤立节点", "ACLineSegment") // 不挂任何边

	nodes := []*model.GraphNode{load, cn1, swA, cn2, swB, iso}
	edges := [][2]string{
		{"LOAD", "CN1"}, {"CN1", "SW_A"}, {"CN1", "CN2"}, {"CN2", "SW_B"},
	}
	return buildCloseRingTestGraph(nodes, edges)
}

// TestSearchAroundSwitchesInGraph_FromNonSwitch 从非开关设备扩散：
// 碰到开关即收进结果且不穿过开关，两条分支上的开关都应被收集。
func TestSearchAroundSwitchesInGraph_FromNonSwitch(t *testing.T) {
	result := searchAroundSwitchesInGraph(aroundColorTestGraph(), "LOAD")
	got := make(map[string]bool, len(result))
	for _, sw := range result {
		got[sw.ID] = true
	}
	if len(result) != 2 || !got["SW_A"] || !got["SW_B"] {
		t.Fatalf("应收集 SW_A/SW_B 两个开关, 实际 %d: %v", len(result), got)
	}
}

// TestSearchAroundSwitchesInGraph_StartIsSwitch 起点自身是开关：
// 结果只有起点，且不再穿过起点继续扩散（SW_B 不可达）。
func TestSearchAroundSwitchesInGraph_StartIsSwitch(t *testing.T) {
	result := searchAroundSwitchesInGraph(aroundColorTestGraph(), "SW_A")
	if len(result) != 1 || result[0].ID != "SW_A" {
		t.Fatalf("起点为开关时应只返回起点, 实际 %d: %v", len(result), result)
	}
}

// TestSearchAroundSwitchesInGraph_NoEdge 起点无任何 Connect 连接：
// 对齐 Java map.containsKey 判断，返回空列表。
func TestSearchAroundSwitchesInGraph_NoEdge(t *testing.T) {
	result := searchAroundSwitchesInGraph(aroundColorTestGraph(), "ISO")
	if len(result) != 0 {
		t.Fatalf("无连接的起点应返回空列表, 实际 %d: %v", len(result), result)
	}
}

// faultColorTestGraph 构造链式测试图：
//
//	BUSBAR - CN1 - LINE_A - CN2 - FAULT - CN3 - LINE_B
//
// 全链一条通路，DFS 顺序确定。
func faultColorTestGraph() *model.Graph {
	busbar := model.NewGraphNode("BUSBAR", "母线", "BusbarSection")
	busbar.SetProperty("fileName", "G1")
	cn1 := model.NewGraphNode("CN1", "cn1", "ConnectivityNode")
	lineA := model.NewGraphNode("LINE_A", "线路A", "ACLineSegment")
	lineA.SetProperty("fileName", "G1")
	cn2 := model.NewGraphNode("CN2", "cn2", "ConnectivityNode")
	fault := model.NewGraphNode("FAULT", "故障点", "Breaker")
	fault.AddLabel("Switch")
	fault.SetProperty("fileName", "G1")
	cn3 := model.NewGraphNode("CN3", "cn3", "ConnectivityNode")
	lineB := model.NewGraphNode("LINE_B", "线路B", "ACLineSegment")
	lineB.SetProperty("fileName", "G1")

	nodes := []*model.GraphNode{busbar, cn1, lineA, cn2, fault, cn3, lineB}
	edges := [][2]string{
		{"BUSBAR", "CN1"}, {"CN1", "LINE_A"}, {"LINE_A", "CN2"},
		{"CN2", "FAULT"}, {"FAULT", "CN3"}, {"CN3", "LINE_B"},
	}
	return buildCloseRingTestGraph(nodes, edges)
}

// TestPartitionFaultColor_FaultHit 命中故障点：
// 上游 = 母线到故障点之间的非 CN 节点（不含故障点）；
// 下游 = 其余节点（含故障点自身，对齐 Java map.keySet()-visited-CN 行为）。
func TestPartitionFaultColor_FaultHit(t *testing.T) {
	resp := partitionFaultColor(faultColorTestGraph(), "BUSBAR", "FAULT")

	if resp.FaultPoint == nil || resp.FaultPoint.ID != "FAULT" {
		t.Fatalf("故障点应为 FAULT, 实际 %v", resp.FaultPoint)
	}
	upIDs := nodeDTOIDSet(resp.FaultUpstream)
	if len(upIDs) != 2 || !upIDs["BUSBAR"] || !upIDs["LINE_A"] {
		t.Fatalf("上游应为 {BUSBAR, LINE_A}, 实际 %v", upIDs)
	}
	downIDs := nodeDTOIDSet(resp.FaultDownstream)
	// FAULT 出现在下游：Java faultDownstream = map.keySet()-visited-CN，故障点未进 visited
	if len(downIDs) != 2 || !downIDs["FAULT"] || !downIDs["LINE_B"] {
		t.Fatalf("下游应为 {FAULT, LINE_B}, 实际 %v", downIDs)
	}
	// 上游/下游均不应含 ConnectivityNode
	for _, list := range [][]*api.NodeDTO{resp.FaultUpstream, resp.FaultDownstream} {
		for _, n := range list {
			if n.Type == "ConnectivityNode" {
				t.Fatalf("着色结果不应含 ConnectivityNode: %s", n.ID)
			}
		}
	}
}

// TestPartitionFaultColor_FaultMissed 图中无该故障点：
// FaultPoint 为空（不报错，对齐 Java 行为）；DFS 未中断，全部可达节点都进了已访问集合，
// 上游为全部非 CN 节点（含 FAULT/LINE_B），下游为空。
func TestPartitionFaultColor_FaultMissed(t *testing.T) {
	resp := partitionFaultColor(faultColorTestGraph(), "BUSBAR", "MISSING")

	if resp.FaultPoint != nil {
		t.Fatalf("未命中故障点时 FaultPoint 应为空, 实际 %v", resp.FaultPoint)
	}
	upIDs := nodeDTOIDSet(resp.FaultUpstream)
	if len(upIDs) != 4 || !upIDs["BUSBAR"] || !upIDs["LINE_A"] || !upIDs["FAULT"] || !upIDs["LINE_B"] {
		t.Fatalf("未命中时上游应为全部可达非 CN 节点 {BUSBAR, LINE_A, FAULT, LINE_B}, 实际 %v", upIDs)
	}
	if len(resp.FaultDownstream) != 0 {
		t.Fatalf("未命中时下游应为空, 实际 %v", nodeDTOIDSet(resp.FaultDownstream))
	}
}

// TestPartitionFaultColor_StartIsFault 故障点即母线段自身：
// 首次出栈即命中，visited 为空，上游为空，下游为其余全部非 CN 节点。
func TestPartitionFaultColor_StartIsFault(t *testing.T) {
	resp := partitionFaultColor(faultColorTestGraph(), "BUSBAR", "BUSBAR")

	if resp.FaultPoint == nil || resp.FaultPoint.ID != "BUSBAR" {
		t.Fatalf("故障点应为 BUSBAR, 实际 %v", resp.FaultPoint)
	}
	if len(resp.FaultUpstream) != 0 {
		t.Fatalf("起点即故障点时上游应为空, 实际 %v", nodeDTOIDSet(resp.FaultUpstream))
	}
	downIDs := nodeDTOIDSet(resp.FaultDownstream)
	if len(downIDs) != 4 || !downIDs["BUSBAR"] || !downIDs["LINE_A"] || !downIDs["FAULT"] || !downIDs["LINE_B"] {
		t.Fatalf("下游应为 {BUSBAR, LINE_A, FAULT, LINE_B}, 实际 %v", downIDs)
	}
}

// nodeDTOIDSet 提取 NodeDTO 列表的 ID 集合。
func nodeDTOIDSet(list []*api.NodeDTO) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, n := range list {
		set[n.ID] = true
	}
	return set
}
