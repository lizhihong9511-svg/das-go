package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// buildCloseRingTestGraph 按节点列表与无向边列表构造测试图（model 包测试辅助不可跨包复用，此处自建）。
func buildCloseRingTestGraph(nodes []*model.GraphNode, edges [][2]string) *model.Graph {
	g := &model.Graph{
		GraphNodes:    make(map[string]*model.GraphNode, len(nodes)),
		AdjacencyList: make(map[string]map[string]struct{}),
	}
	for _, n := range nodes {
		g.GraphNodes[n.ID] = n
	}
	for _, e := range edges {
		a, b := e[0], e[1]
		if g.AdjacencyList[a] == nil {
			g.AdjacencyList[a] = make(map[string]struct{})
		}
		if g.AdjacencyList[b] == nil {
			g.AdjacencyList[b] = make(map[string]struct{})
		}
		g.AdjacencyList[a][b] = struct{}{}
		g.AdjacencyList[b][a] = struct{}{}
	}
	return g
}

// closeRingTestGraph 构造标准合环测试图（无向邻接）：
//
//	OS_A(出线开关F1) - cnA - Line1 - cnL - BUS_M(馈线母线) - cnT - TIE(联络开关) - cnT2 - OS_B(出线开关F2)
//
// 联络开关 TIE 的通断由用例决定：闭合 = 两馈线合环运行；断开 = 无合环。
func closeRingTestGraph(tieClosed bool) *model.Graph {
	osA := model.NewGraphNode("PD_30500000_OS_A", "出线开关A", "Breaker")
	osA.AddLabel("Switch")
	osA.SetProperty("EquipmentContainer", "PD_30000000_F1")
	osA.SetProperty("fileName", "G1")
	osA.SetClosed()

	cnA := model.NewGraphNode("CN_A", "cnA", "ConnectivityNode")
	line1 := model.NewGraphNode("LINE_1", "线路1", "ACLineSegment")
	cnL := model.NewGraphNode("CN_L", "cnL", "ConnectivityNode")
	busM := model.NewGraphNode("BUS_M", "母线M", "BusbarSection")
	busM.SetProperty("EquipmentContainer", "PD_30000000_F1")
	cnT := model.NewGraphNode("CN_T", "cnT", "ConnectivityNode")

	tie := model.NewGraphNode("PD_30600000_TIE", "联络开关", "Breaker")
	tie.AddLabel("Switch")
	tie.SetProperty("normalOpen", "true")
	if tieClosed {
		tie.SetClosed() // 合环运行：联络开关当前为闭合
	} else {
		tie.SetOpen()
	}

	cnT2 := model.NewGraphNode("CN_T2", "cnT2", "ConnectivityNode")
	osB := model.NewGraphNode("PD_30500000_OS_B", "出线开关B", "Breaker")
	osB.AddLabel("Switch")
	osB.SetProperty("EquipmentContainer", "PD_30000000_F2")
	osB.SetProperty("fileName", "G2")
	osB.SetClosed()

	nodes := []*model.GraphNode{osA, cnA, line1, cnL, busM, cnT, tie, cnT2, osB}
	edges := [][2]string{
		{"PD_30500000_OS_A", "CN_A"}, {"CN_A", "LINE_1"}, {"LINE_1", "CN_L"},
		{"CN_L", "BUS_M"}, {"BUS_M", "CN_T"}, {"CN_T", "PD_30600000_TIE"},
		{"PD_30600000_TIE", "CN_T2"}, {"CN_T2", "PD_30500000_OS_B"},
	}
	return buildCloseRingTestGraph(nodes, edges)
}

// TestCollectCloseRingNodes_RingClosed 联络开关闭合（合环运行）：
// 应返回环路径上除 ConnectivityNode 外的全部节点。
func TestCollectCloseRingNodes_RingClosed(t *testing.T) {
	result := collectCloseRingNodes(closeRingTestGraph(true))
	got := make(map[string]bool, len(result))
	for _, n := range result {
		got[n.ID] = true
		if n.Type == "ConnectivityNode" {
			t.Fatalf("ConnectivityNode 不应出现在结果中: %s", n.ID)
		}
	}
	for _, want := range []string{"PD_30500000_OS_A", "LINE_1", "BUS_M", "PD_30600000_TIE", "PD_30500000_OS_B"} {
		if !got[want] {
			t.Fatalf("合环结果缺少节点 %s, 实际 %v", want, got)
		}
	}
	if len(result) != 5 {
		t.Fatalf("应返回5个节点(2出线开关+线路+母线+联络开关), 实际 %d: %v", len(result), got)
	}
}

// TestCollectCloseRingNodes_RingOpen 联络开关断开（正常运行）：
// 断开开关不可穿越，搜索不到对侧出线开关，应返回空。
func TestCollectCloseRingNodes_RingOpen(t *testing.T) {
	result := collectCloseRingNodes(closeRingTestGraph(false))
	if len(result) != 0 {
		t.Fatalf("无合环时应返回空, 实际 %d 个节点", len(result))
	}
}

// TestCollectCloseRingNodes_StationDirectionBlocked 站内方向阻断：
// OS_A - cn - BUS_S(电源母线) - cn - OS_B 的站内母线路径，
// 第 3 个节点是电源母线应被剪枝，不产生合环结果。
func TestCollectCloseRingNodes_StationDirectionBlocked(t *testing.T) {
	osA := model.NewGraphNode("OS_A", "出线开关A", "Breaker")
	osA.AddLabel("Switch")
	osA.SetProperty("EquipmentContainer", "PD_30000000_F1")
	osA.SetClosed()
	busS := model.NewGraphNode("BUS_S", "站内母线", "BusbarSection")
	busS.SetProperty("EquipmentContainer", "PD_30000000_F1")
	osB := model.NewGraphNode("OS_B", "出线开关B", "Breaker")
	osB.AddLabel("Switch")
	osB.SetProperty("EquipmentContainer", "PD_30000000_F2")
	osB.SetClosed()
	cn1 := model.NewGraphNode("CN_1", "cn1", "ConnectivityNode")
	cn2 := model.NewGraphNode("CN_2", "cn2", "ConnectivityNode")

	g := buildCloseRingTestGraph(
		[]*model.GraphNode{osA, cn1, busS, cn2, osB},
		[][2]string{{"OS_A", "CN_1"}, {"CN_1", "BUS_S"}, {"BUS_S", "CN_2"}, {"CN_2", "OS_B"}},
	)
	result := collectCloseRingNodes(g)
	if len(result) != 0 {
		t.Fatalf("站内母线方向应被阻断返回空, 实际 %d 个节点", len(result))
	}
}

// TestCollectCloseRingNodes_NilGraph 入参为 nil 时返回空列表不 panic。
func TestCollectCloseRingNodes_NilGraph(t *testing.T) {
	result := collectCloseRingNodes(nil)
	if len(result) != 0 {
		t.Fatalf("nil 图应返回空, 实际 %d 个节点", len(result))
	}
}
