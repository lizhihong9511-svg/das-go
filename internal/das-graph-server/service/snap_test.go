package service

import (
	"context"
	"os"
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/config"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// newTestSnapService 构造使用临时目录的 snapService，避免污染真实断面目录。
func newTestSnapService(t *testing.T) *snapService {
	t.Helper()
	cfg := config.NewGraphConfig()
	cfg.SnapDirectory = t.TempDir()
	return &snapService{graphCfg: cfg}
}

// TestSnap_RoundTrip 验证断面落盘→读取的往返一致性。
func TestSnap_RoundTrip(t *testing.T) {
	s := newTestSnapService(t)

	// 构造一个最小图：出线开关(闭合) - 母线(断开) - 联络开关
	graph := &model.Graph{
		GraphID: "graph-1",
		GraphNodes: map[string]*model.GraphNode{
			"breaker-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "breaker-1", Name: "出线开关", Type: "Breaker",
					Labels:     map[string]bool{"Switch": true, "ConductingEquipment": true},
					Properties: map[string]string{"open": "false", "createTime": "2024-01-01", "updateBy": "admin"},
				},
			},
			"busbar-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "busbar-1", Name: "母线", Type: "BusbarSection",
					Labels:     map[string]bool{"ConductingEquipment": true},
					Properties: map[string]string{"open": "true", "EquipmentContainer": "PD_30000000_1"},
				},
			},
			"link-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "link-1", Name: "联络开关", Type: "Breaker",
					Labels:     map[string]bool{"Switch": true, "ConductingEquipment": true},
					Properties: map[string]string{"open": "false", "normalOpen": "true"},
				},
			},
			// 小推车开关：应被 GetSwitchIdsFromSnap 过滤掉
			"PD_30600000_cart@2": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "PD_30600000_cart@2", Name: "小推车开关", Type: "Disconnector",
					Labels:     map[string]bool{"Switch": true},
					Properties: map[string]string{"open": "false"},
				},
			},
		},
		AdjacencyList: map[string]map[string]struct{}{
			"breaker-1": {"busbar-1": {}},
			"busbar-1":  {"breaker-1": {}, "link-1": {}},
			"link-1":    {"busbar-1": {}},
		},
	}

	const snapName = "GRAPH_test-roundtrip"
	if err := s.saveGraphToFile(snapName, graph); err != nil {
		t.Fatalf("saveGraphToFile 失败: %v", err)
	}

	// 确认文件已生成
	if _, err := os.Stat(s.snapFilePath(snapName)); err != nil {
		t.Fatalf("断面文件未生成: %v", err)
	}

	// 读取断面
	dto, err := s.GetSnapGraphFromFile(context.Background(), snapName)
	if err != nil {
		t.Fatalf("GetSnapGraphFromFile 失败: %v", err)
	}
	if len(dto.NodeIdMap) != 4 {
		t.Errorf("节点数 = %d, 期望 4", len(dto.NodeIdMap))
	}
	// open 属性语义：open!="true" 即闭合
	if !dto.NodeIdMap["breaker-1"].Closed {
		t.Error("breaker-1 应为闭合")
	}
	if dto.NodeIdMap["busbar-1"].Closed {
		t.Error("busbar-1 应为断开")
	}

	// 无用属性应已被剔除
	data, err := s.loadSnapFile(snapName)
	if err != nil {
		t.Fatalf("loadSnapFile 失败: %v", err)
	}
	for _, n := range data.Nodes {
		if n.Id == "breaker-1" {
			if _, ok := n.Properties["createTime"]; ok {
				t.Error("createTime 应被剔除")
			}
			if _, ok := n.Properties["updateBy"]; ok {
				t.Error("updateBy 应被剔除")
			}
		}
	}

	// 关系应归一化：3 节点 3 条邻接边 → 2 条无向边（breaker-busbar、busbar-link）
	if len(data.Relationships) != 2 {
		t.Errorf("关系数 = %d, 期望 2（[n,m]与[m,n]归一化后）", len(data.Relationships))
	}

	// 开关列表：3 个 Switch 标签节点，剔除小推车后应为 2
	switchIds, err := s.GetSwitchIdsFromSnap(context.Background(), snapName)
	if err != nil {
		t.Fatalf("GetSwitchIdsFromSnap 失败: %v", err)
	}
	if len(switchIds) != 2 {
		t.Errorf("开关数 = %d, 期望 2，实际 %v", len(switchIds), switchIds)
	}
	for _, id := range switchIds {
		if id == "PD_30600000_cart@2" {
			t.Error("小推车开关应被过滤")
		}
	}
}

// TestSnap_BuildGraphFromSnap 验证断面文件可还原为等价 model.Graph（双向邻接表）。
func TestSnap_BuildGraphFromSnap(t *testing.T) {
	s := newTestSnapService(t)

	graph := &model.Graph{
		GraphID: "graph-2",
		GraphNodes: map[string]*model.GraphNode{
			"a": {GraphBaseNode: &model.GraphBaseNode{ID: "a", Type: "Breaker", Labels: map[string]bool{"Switch": true}, Properties: map[string]string{"open": "false"}}},
			"b": {GraphBaseNode: &model.GraphBaseNode{ID: "b", Type: "Breaker", Labels: map[string]bool{"Switch": true}, Properties: map[string]string{"open": "true"}}},
		},
		AdjacencyList: map[string]map[string]struct{}{
			"a": {"b": {}},
			"b": {"a": {}},
		},
	}

	const snapName = "GRAPH_test-rebuild"
	if err := s.saveGraphToFile(snapName, graph); err != nil {
		t.Fatalf("saveGraphToFile 失败: %v", err)
	}

	rebuilt, err := s.buildGraphFromSnap(context.Background(), snapName)
	if err != nil {
		t.Fatalf("buildGraphFromSnap 失败: %v", err)
	}
	if rebuilt.GraphID != "graph-2" {
		t.Errorf("GraphID = %s, 期望 graph-2", rebuilt.GraphID)
	}
	if len(rebuilt.GraphNodes) != 2 {
		t.Errorf("节点数 = %d, 期望 2", len(rebuilt.GraphNodes))
	}
	// a 与 b 应双向连通
	if _, ok := rebuilt.AdjacencyList["a"]["b"]; !ok {
		t.Error("a→b 邻接缺失")
	}
	if _, ok := rebuilt.AdjacencyList["b"]["a"]; !ok {
		t.Error("b→a 邻接缺失")
	}
	// 节点属性需保留，供着色算法使用
	if rebuilt.GraphNodes["a"].Type != "Breaker" {
		t.Error("节点类型未正确还原")
	}
	if !rebuilt.GraphNodes["a"].HasLabel("Switch") {
		t.Error("节点标签未正确还原")
	}
}

// TestSnap_LoadFileNotFound 验证断面不存在时返回业务错误而非 panic。
func TestSnap_LoadFileNotFound(t *testing.T) {
	s := newTestSnapService(t)
	if _, err := s.GetSnapGraphFromFile(context.Background(), "GRAPH_not-exist"); err == nil {
		t.Error("断面不存在时应返回错误")
	}
	if _, err := s.GetSwitchIdsFromSnap(context.Background(), "GRAPH_not-exist"); err == nil {
		t.Error("断面不存在时应返回错误")
	}
}

// TestSnap_EmptyParam 验证空参数校验。
func TestSnap_EmptyParam(t *testing.T) {
	s := newTestSnapService(t)
	ctx := context.Background()
	if _, err := s.ExportSnapGraphToFile(ctx, "  ", ""); err == nil {
		t.Error("graphId 为空时应返回错误")
	}
	if _, err := s.GetSnapGraphFromFile(ctx, ""); err == nil {
		t.Error("snapName 为空时应返回错误")
	}
	if _, err := s.GetSwitchIdsFromSnap(ctx, ""); err == nil {
		t.Error("snapName 为空时应返回错误")
	}
}

// TestSnap_GetSwitchesFromSnap 验证开关节点返回字段完整，且与 GetSwitchIdsFromSnap 结果一致。
func TestSnap_GetSwitchesFromSnap(t *testing.T) {
	s := newTestSnapService(t)

	graph := &model.Graph{
		GraphID: "graph-3",
		GraphNodes: map[string]*model.GraphNode{
			"breaker-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "breaker-1", Name: "出线开关", Type: "Breaker",
					Labels:     map[string]bool{"Switch": true, "ConductingEquipment": true},
					Properties: map[string]string{"open": "false", "normalOpen": "true"},
				},
			},
			"link-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "link-1", Name: "联络开关", Type: "Breaker",
					Labels:     map[string]bool{"Switch": true},
					Properties: map[string]string{"open": "true"},
				},
			},
			"busbar-1": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "busbar-1", Name: "母线", Type: "BusbarSection",
					Labels:     map[string]bool{"ConductingEquipment": true},
					Properties: map[string]string{"open": "false"},
				},
			},
			"PD_30600000_cart@2": {
				GraphBaseNode: &model.GraphBaseNode{
					ID: "PD_30600000_cart@2", Name: "小推车开关", Type: "Disconnector",
					Labels:     map[string]bool{"Switch": true},
					Properties: map[string]string{"open": "false"},
				},
			},
		},
		AdjacencyList: map[string]map[string]struct{}{
			"breaker-1": {"busbar-1": {}},
			"busbar-1":  {"breaker-1": {}, "link-1": {}},
			"link-1":    {"busbar-1": {}},
		},
	}

	const snapName = "GRAPH_test-switches"
	if err := s.saveGraphToFile(snapName, graph); err != nil {
		t.Fatalf("saveGraphToFile 失败: %v", err)
	}

	ctx := context.Background()
	switches, err := s.GetSwitchesFromSnap(ctx, snapName)
	if err != nil {
		t.Fatalf("GetSwitchesFromSnap 失败: %v", err)
	}

	// 4 个节点中，Switch 标签 3 个，剔除小推车后应为 2；母线无 Switch 标签
	if len(switches) != 2 {
		t.Fatalf("开关节点数 = %d, 期望 2", len(switches))
	}

	switchMap := make(map[string]*api.SnapSwitchDTO, len(switches))
	for _, sw := range switches {
		switchMap[sw.Id] = sw
	}

	// 字段完整性：名称、类型、标签、属性、状态均需还原
	b1, ok := switchMap["breaker-1"]
	if !ok {
		t.Fatal("缺少 breaker-1")
	}
	if b1.Name != "出线开关" {
		t.Errorf("Name = %s, 期望 出线开关", b1.Name)
	}
	if b1.Type != "Breaker" {
		t.Errorf("Type = %s, 期望 Breaker", b1.Type)
	}
	if !b1.Closed {
		t.Error("breaker-1 应为闭合")
	}
	if b1.Labels["Switch"] != true {
		t.Error("Labels 未还原")
	}
	if b1.Properties["normalOpen"] != "true" {
		t.Error("Properties 未还原")
	}

	// 断开状态：open=="true" → Closed=false
	l1, ok := switchMap["link-1"]
	if !ok {
		t.Fatal("缺少 link-1")
	}
	if l1.Closed {
		t.Error("link-1 应为断开")
	}

	// 小推车开关应被剔除
	if _, ok := switchMap["PD_30600000_cart@2"]; ok {
		t.Error("小推车开关应被过滤")
	}
	// 母线不应出现
	if _, ok := switchMap["busbar-1"]; ok {
		t.Error("母线不应计入开关列表")
	}

	// 与 GetSwitchIdsFromSnap 结果应完全一致
	ids, err := s.GetSwitchIdsFromSnap(ctx, snapName)
	if err != nil {
		t.Fatalf("GetSwitchIdsFromSnap 失败: %v", err)
	}
	if len(ids) != len(switches) {
		t.Fatalf("id 列表长度 %d != 节点列表长度 %d", len(ids), len(switches))
	}
	for i, sw := range switches {
		if ids[i] != sw.Id {
			t.Errorf("第 %d 项不一致: id=%s, node=%s", i, ids[i], sw.Id)
		}
	}
}

// TestIsSnapSwitchEligible 覆盖开关过滤规则边界。
func TestIsSnapSwitchEligible(t *testing.T) {
	newNode := func(id string, switchLabel bool) *api.SnapFileNode {
		return &api.SnapFileNode{
			Id:     id,
			Labels: map[string]bool{"Switch": switchLabel},
		}
	}
	cases := []struct {
		name string
		node *api.SnapFileNode
		want bool
	}{
		{"普通开关", newNode("PD_30500000_1", true), true},
		{"非开关节点", newNode("PD_30000000_bus", false), false},
		{"小推车开关", newNode("PD_30600000_x@2", true), false},
		{"组合开关(非小推车)", newNode("PD_30600000_30500000_1", true), true},
		{"PD_30600000但不以@2结尾", newNode("PD_30600000_x@1", true), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isSnapSwitchEligible(tc.node); got != tc.want {
				t.Errorf("isSnapSwitchEligible() = %v, 期望 %v", got, tc.want)
			}
		})
	}
}
