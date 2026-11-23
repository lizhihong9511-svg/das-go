package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// newTestNode 构造测试节点（带属性）
func newTestNode(id, typ, container string, props map[string]string) *model.GraphNode {
	node := model.NewGraphNode(id, id, typ)
	if container != "" {
		node.SetProperty("EquipmentContainer", container)
	}
	for k, v := range props {
		node.SetProperty(k, v)
	}
	return node
}

// TestIsIndoorNode 站内设备判定：EquipmentContainer 以 PD_30000000_ 开头
func TestIsIndoorNode(t *testing.T) {
	cases := []struct {
		name string
		node *model.GraphNode
		want bool
	}{
		{"站内出线开关", newTestNode("BRK_1", "Breaker", "PD_30000000_X", nil), true},
		{"馈线设备", newTestNode("AC_1", "ACLineSegment", "PD_30000001_X", nil), false},
		{"CN 接线点", newTestNode("CN_1", "ConnectivityNode", "", nil), false},
		{"空节点", nil, false},
	}
	for _, tc := range cases {
		if got := isIndoorNode(tc.node); got != tc.want {
			t.Errorf("%s: isIndoorNode = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestToTreeAttributes 属性平铺：排除 fileName/file，ACLineSegment 单独塞 kind
func TestToTreeAttributes(t *testing.T) {
	assetKindMap := map[string]string{"PD_ASSET_1": "OverheadLine"}

	normal := newTestNode("CN_1", "ConnectivityNode", "", map[string]string{
		"fileName": "G1", "file": "f1", "IdentifiedObject.name": "接线点1",
	})
	attrs := toTreeAttributes(normal, assetKindMap)
	if _, ok := attrs["fileName"]; ok {
		t.Error("fileName 不应出现在 attributes")
	}
	if _, ok := attrs["file"]; ok {
		t.Error("file 不应出现在 attributes")
	}
	if attrs["IdentifiedObject.name"] != "接线点1" {
		t.Errorf("普通属性丢失: %v", attrs)
	}
	if _, ok := attrs["kind"]; ok {
		t.Error("非 ACLineSegment 节点不应有 kind")
	}

	ac := newTestNode("AC_1", "ACLineSegment", "PD_30000001_X", map[string]string{"Assets": "PD_ASSET_1"})
	attrs = toTreeAttributes(ac, assetKindMap)
	if attrs["kind"] != "OverheadLine" {
		t.Errorf("kind 应为 OverheadLine, 实际 %q", attrs["kind"])
	}

	ac2 := newTestNode("AC_2", "ACLineSegment", "PD_30000001_X", map[string]string{"Assets": "PD_OTHER"})
	attrs = toTreeAttributes(ac2, assetKindMap)
	if kind, ok := attrs["kind"]; !ok || kind != "" {
		t.Errorf("未命中资产时 kind 应为空串, 实际 %q(存在=%v)", kind, ok)
	}
}

// TestDfsDownstream 校验 DFS 规则：站内跳过、visited 防环、子节点 parentId 正确
func TestDfsDownstream(t *testing.T) {
	// BRK(站内出线开关) → CN1 → AC1；CN1 → BRK2(站内，应跳过)；AC1 → CN1(回环)
	cn1 := newTestNode("CN_1", "ConnectivityNode", "", nil)
	ac1 := newTestNode("AC_1", "ACLineSegment", "PD_30000001_X", nil)
	brk2 := newTestNode("BRK_2", "Breaker", "PD_30000000_Y", nil)

	adj := map[string][]*model.GraphNode{
		"BRK_1": {cn1},
		"CN_1":  {ac1, brk2},
		"AC_1":  {cn1},
	}

	root := &api.TreeNodeDTO{ID: "BRK_1", Children: make([]*api.TreeNodeDTO, 0)}
	visited := map[string]bool{"BRK_1": true}
	dfsDownstream("BRK_1", adj, visited, 0, defaultTreeMaxDepth, root, map[string]string{})

	if len(root.Children) != 1 {
		t.Fatalf("根节点应只有 1 个子节点(CN_1), 实际 %d", len(root.Children))
	}
	cnNode := root.Children[0]
	if cnNode.ID != "CN_1" {
		t.Fatalf("子节点应为 CN_1, 实际 %s", cnNode.ID)
	}
	if cnNode.ParentID != "BRK_1" {
		t.Errorf("子节点 parentId 应为 BRK_1, 实际 %s", cnNode.ParentID)
	}
	if len(cnNode.Children) != 1 {
		t.Fatalf("CN_1 应只有 1 个子节点(AC_1，站内 BRK_2 应跳过), 实际 %d", len(cnNode.Children))
	}
	acNode := cnNode.Children[0]
	if acNode.ID != "AC_1" {
		t.Fatalf("子节点应为 AC_1, 实际 %s", acNode.ID)
	}
	if acNode.ParentID != "CN_1" {
		t.Errorf("子节点 parentId 应为 CN_1, 实际 %s", acNode.ParentID)
	}
	if len(acNode.Children) != 0 {
		t.Errorf("AC_1 回环到 CN_1 应被 visited 拦截, 实际子节点数 %d", len(acNode.Children))
	}
}

// TestDfsDownstreamMaxDepth 深度上限截断
func TestDfsDownstreamMaxDepth(t *testing.T) {
	// 链式结构 BRK → N1 → N2 → N3
	n1 := newTestNode("N1", "ACLineSegment", "PD_30000001_X", nil)
	n2 := newTestNode("N2", "ACLineSegment", "PD_30000001_X", nil)
	n3 := newTestNode("N3", "ACLineSegment", "PD_30000001_X", nil)
	adj := map[string][]*model.GraphNode{
		"BRK_1": {n1},
		"N1":    {n2},
		"N2":    {n3},
	}
	root := &api.TreeNodeDTO{ID: "BRK_1", Children: make([]*api.TreeNodeDTO, 0)}
	visited := map[string]bool{"BRK_1": true}
	// maxDepth=2：根(0) → N1(1) → N2(2 达到上限，停止展开)
	dfsDownstream("BRK_1", adj, visited, 0, 2, root, map[string]string{})
	if len(root.Children) != 1 || len(root.Children[0].Children) != 1 {
		t.Fatalf("maxDepth=2 时应展开到 N2 为止")
	}
	if len(root.Children[0].Children[0].Children) != 0 {
		t.Errorf("N3 不应被展开")
	}
}

// TestTreeMetrics 树深度与节点数统计
func TestTreeMetrics(t *testing.T) {
	leaf := &api.TreeNodeDTO{ID: "leaf", Children: make([]*api.TreeNodeDTO, 0)}
	root := &api.TreeNodeDTO{ID: "root", Children: []*api.TreeNodeDTO{
		{ID: "a", Children: []*api.TreeNodeDTO{leaf}},
		{ID: "b", Children: make([]*api.TreeNodeDTO, 0)},
	}}
	if got := calculateTreeMaxDepth(root); got != 3 {
		t.Errorf("最大深度应为 3, 实际 %d", got)
	}
	if got := countTreeNodes(root); got != 4 {
		t.Errorf("节点数应为 4, 实际 %d", got)
	}
}
