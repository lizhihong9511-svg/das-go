package service

import (
	"context"
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// TestLinkGraphIslandColorSimulation_EmptyIds 验证空入参返回空列表而非报错。
// 对应 Java：CollectionUtil.isEmpty(ids) → return Collections.emptyList()
func TestLinkGraphIslandColorSimulation_EmptyIds(t *testing.T) {
	s := &topoAnalysisService{}

	result, err := s.LinkGraphIslandColorSimulation(context.Background(), nil)
	if err != nil {
		t.Fatalf("空入参不应报错: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("应返回空列表, 实际 %d 条", len(result))
	}

	// 空白字符串也应被过滤后视为空
	result, err = s.LinkGraphIslandColorSimulation(context.Background(), []string{"", "  "})
	if err != nil {
		t.Fatalf("空白入参不应报错: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("空白入参应返回空列表, 实际 %d 条", len(result))
	}
}

// TestSnapSwitchNodeIsClosedSemantics 验证开关闭合判定语义，
// 这是 LinkGraphIslandColorSimulation 着色分支的基础。
//
// 覆盖 model.GraphNode.IsClosed 的四条路径：
//  1. 遥信有效(quality=1) + value=1 → 闭合
//  2. 遥信有效(quality=1) + value=0 → 断开
//  3. 无遥信 + 普通开关 → 闭合（默认）
//  4. 无遥信 + 联络开关 → 断开（默认）
func TestSnapSwitchNodeIsClosedSemantics(t *testing.T) {
	cases := []struct {
		name string
		node *model.GraphNode
		want bool
	}{
		{
			name: "遥信有效且合闸",
			node: newSwitchNodeWithYx("PD_30500000_1", map[string]bool{"Switch": true}, nil,
				&model.DeviceYxData{Value: "1", Quality: "1"}),
			want: true,
		},
		{
			name: "遥信有效且分闸",
			node: newSwitchNodeWithYx("PD_30500000_1", map[string]bool{"Switch": true}, nil,
				&model.DeviceYxData{Value: "0", Quality: "1"}),
			want: false,
		},
		{
			name: "遥信质量码无效时默认闭合",
			node: newSwitchNodeWithYx("PD_30500000_1", map[string]bool{"Switch": true}, nil,
				&model.DeviceYxData{Value: "0", Quality: "0"}),
			want: true,
		},
		{
			name: "无遥信且为普通开关默认闭合",
			node: newSwitchNodeWithYx("PD_30500000_1", map[string]bool{"Switch": true}, nil, nil),
			want: true,
		},
		{
			name: "无遥信且为联络开关默认断开",
			node: newSwitchNodeWithYx("PD_30500000_2", map[string]bool{"Switch": true},
				map[string]string{"normalOpen": "true"}, nil),
			want: false,
		},
		{
			name: "接地刀闸默认断开",
			node: newSwitchNodeOfType("PD_30600000_g1", "GroundDisconnector",
				map[string]bool{"Switch": true}, nil, nil),
			want: false,
		},
		{
			name: "组合开关默认闭合",
			node: newSwitchNodeWithYx("PD_30600000_30500000_1", map[string]bool{"Switch": true}, nil, nil),
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.node.IsClosed(); got != tc.want {
				t.Errorf("IsClosed() = %v, 期望 %v", got, tc.want)
			}
		})
	}
}

// newSwitchNodeWithYx 构造带遥信的开关节点用于测试。
func newSwitchNodeWithYx(id string, labels map[string]bool, props map[string]string, yx *model.DeviceYxData) *model.GraphNode {
	return newSwitchNodeOfType(id, "Breaker", labels, props, yx)
}

// newSwitchNodeOfType 构造指定类型的开关节点。
func newSwitchNodeOfType(id, nodeType string, labels map[string]bool, props map[string]string, yx *model.DeviceYxData) *model.GraphNode {
	if props == nil {
		props = map[string]string{}
	}
	node := &model.GraphNode{
		GraphBaseNode: &model.GraphBaseNode{
			ID:         id,
			Name:       "测试开关",
			Type:       nodeType,
			Labels:     labels,
			Properties: props,
		},
	}
	if yx != nil {
		node.SetYxPropValue("SwitchPos", yx)
	}
	return node
}
