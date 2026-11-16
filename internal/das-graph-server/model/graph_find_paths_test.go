package model

import (
	"testing"
)

// buildPathTestGraph 按节点列表与无向边列表构造测试图。
func buildPathTestGraph(nodes []*GraphNode, edges [][2]string) *Graph {
	g := &Graph{
		GraphNodes:    make(map[string]*GraphNode, len(nodes)),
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

func pathIDs(p []*GraphNode) []string {
	ids := make([]string, 0, len(p))
	for _, n := range p {
		ids = append(ids, n.ID)
	}
	return ids
}

func idsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestFindPaths_LinearTermination 线性图 A-B-C-D，终止于 D：应返回唯一整条路径。
func TestFindPaths_LinearTermination(t *testing.T) {
	g := buildPathTestGraph(
		[]*GraphNode{NewGraphNode("A", "A", "BusbarSection"), NewGraphNode("B", "B", "Breaker"),
			NewGraphNode("C", "C", "Disconnector"), NewGraphNode("D", "D", "Breaker")},
		[][2]string{{"A", "B"}, {"B", "C"}, {"C", "D"}},
	)
	paths := g.FindPaths("A", nil, func(n *GraphNode, p []*GraphNode) bool { return n.ID == "D" }, 100, -1)
	if len(paths) != 1 {
		t.Fatalf("应返回1条路径, 实际 %d", len(paths))
	}
	want := []string{"A", "B", "C", "D"}
	if !idsEqual(pathIDs(paths[0]), want) {
		t.Fatalf("路径应为 %v, 实际 %v", want, pathIDs(paths[0]))
	}
}

// TestFindPaths_ExclusionPrunes 排除条件命中时不记录、不扩展。
func TestFindPaths_ExclusionPrunes(t *testing.T) {
	g := buildPathTestGraph(
		[]*GraphNode{NewGraphNode("A", "A", "BusbarSection"), NewGraphNode("B", "B", "Breaker"),
			NewGraphNode("D", "D", "Breaker")},
		[][2]string{{"A", "B"}, {"B", "D"}},
	)
	paths := g.FindPaths("A",
		func(n *GraphNode, p []*GraphNode) bool { return n.ID == "B" }, // B 被剪枝
		func(n *GraphNode, p []*GraphNode) bool { return n.ID == "D" }, 100, -1)
	if len(paths) != 0 {
		t.Fatalf("B 被剪枝后不应有路径, 实际 %d 条", len(paths))
	}
}

// TestFindPaths_CycleSafe 无向图 A-B 相邻：A→B 后 B 的邻居 A 已在当前路径上，不得成环死循环。
func TestFindPaths_CycleSafe(t *testing.T) {
	g := buildPathTestGraph(
		[]*GraphNode{NewGraphNode("A", "A", "BusbarSection"), NewGraphNode("B", "B", "Breaker")},
		[][2]string{{"A", "B"}},
	)
	paths := g.FindPaths("A", nil, func(n *GraphNode, p []*GraphNode) bool { return n.ID == "B" }, 100, -1)
	if len(paths) != 1 {
		t.Fatalf("应返回1条路径, 实际 %d", len(paths))
	}
	if !idsEqual(pathIDs(paths[0]), []string{"A", "B"}) {
		t.Fatalf("路径应为 [A B], 实际 %v", pathIDs(paths[0]))
	}
}

// TestFindPaths_MultiplePaths 菱形图 A-B-D / A-C-D：两条等长路径都应返回（与 BFS 最短路径的差别）。
func TestFindPaths_MultiplePaths(t *testing.T) {
	g := buildPathTestGraph(
		[]*GraphNode{NewGraphNode("A", "A", "BusbarSection"), NewGraphNode("B", "B", "Breaker"),
			NewGraphNode("C", "C", "Breaker"), NewGraphNode("D", "D", "Disconnector")},
		[][2]string{{"A", "B"}, {"B", "D"}, {"A", "C"}, {"C", "D"}},
	)
	paths := g.FindPaths("A", nil, func(n *GraphNode, p []*GraphNode) bool { return n.ID == "D" }, 100, -1)
	if len(paths) != 2 {
		t.Fatalf("应返回2条路径, 实际 %d", len(paths))
	}
}

// TestFindPaths_MaxDepth 深度限制：路径节点数上限为 3 时，4 节点链搜不到终点。
func TestFindPaths_MaxDepth(t *testing.T) {
	g := buildPathTestGraph(
		[]*GraphNode{NewGraphNode("A", "A", "BusbarSection"), NewGraphNode("B", "B", "Breaker"),
			NewGraphNode("C", "C", "Breaker"), NewGraphNode("D", "D", "Breaker")},
		[][2]string{{"A", "B"}, {"B", "C"}, {"C", "D"}},
	)
	paths := g.FindPaths("A", nil, func(n *GraphNode, p []*GraphNode) bool { return n.ID == "D" }, 3, -1)
	if len(paths) != 0 {
		t.Fatalf("maxDepth=3 时不应搜到 D, 实际 %d 条", len(paths))
	}
	paths = g.FindPaths("A", nil, func(n *GraphNode, p []*GraphNode) bool { return n.ID == "D" }, 4, -1)
	if len(paths) != 1 {
		t.Fatalf("maxDepth=4 时应搜到 D, 实际 %d 条", len(paths))
	}
}

// TestFindPaths_StartNotExist 起始节点不存在时返回空结果而非 panic。
func TestFindPaths_StartNotExist(t *testing.T) {
	g := buildPathTestGraph([]*GraphNode{NewGraphNode("A", "A", "BusbarSection")}, nil)
	paths := g.FindPaths("NOT_EXIST", nil, func(n *GraphNode, p []*GraphNode) bool { return true }, 100, -1)
	if len(paths) != 0 {
		t.Fatalf("起始节点不存在应返回空, 实际 %d 条", len(paths))
	}
}
