package model

import (
	"reflect"
	"testing"
)

// feederCheckNode 构造带 EquipmentContainer 属性的测试节点（ec 为空则不设置属性）
func feederCheckNode(id, typ, ec string) *GraphNode {
	n := NewGraphNode(id, id, typ)
	if ec != "" {
		n.SetProperty("EquipmentContainer", ec)
	}
	return n
}

func TestValidateFeederPowerSource_NoPowerSource(t *testing.T) {
	// 无任何节点
	g := buildPathTestGraph(nil, nil)
	res := g.ValidateFeederPowerSource()
	if res.HasPowerSource {
		t.Fatal("空图不应有电源点")
	}
	if len(res.MismatchedSwitches) != 0 {
		t.Fatalf("无电源点时不应做开关校验, got %v", res.MismatchedSwitches)
	}

	// 有母线但 EquipmentContainer 非站内前缀，不算电源点
	bus := feederCheckNode("bus1", "BusbarSection", "PD_40000000_1")
	g = buildPathTestGraph([]*GraphNode{bus}, nil)
	res = g.ValidateFeederPowerSource()
	if res.HasPowerSource {
		t.Fatal("非站内母线不应算电源点")
	}
}

func TestValidateFeederPowerSource_Pass(t *testing.T) {
	// 站内母线 + 同间隔出线开关 + 馈线段，全部通过
	bus := feederCheckNode("bus1", "BusbarSection", "PD_30000000_Bay1")
	brk := feederCheckNode("brk1", "Breaker", "PD_30000000_Bay1")
	line := feederCheckNode("line1", "ACLineSegment", "feeder1")
	g := buildPathTestGraph(
		[]*GraphNode{bus, brk, line},
		[][2]string{{"bus1", "brk1"}, {"brk1", "line1"}},
	)
	res := g.ValidateFeederPowerSource()
	if !res.HasPowerSource {
		t.Fatal("应识别出电源点")
	}
	if len(res.MismatchedSwitches) != 0 {
		t.Fatalf("不应有不一致开关, got %v", res.MismatchedSwitches)
	}
}

func TestValidateFeederPowerSource_ContainerMismatch(t *testing.T) {
	// 母线在 Bay1，出线开关在 Bay2，容器不一致
	bus := feederCheckNode("bus1", "BusbarSection", "PD_30000000_Bay1")
	brk := feederCheckNode("brk1", "Breaker", "PD_30000000_Bay2")
	g := buildPathTestGraph(
		[]*GraphNode{bus, brk},
		[][2]string{{"bus1", "brk1"}},
	)
	res := g.ValidateFeederPowerSource()
	if !res.HasPowerSource {
		t.Fatal("应识别出电源点")
	}
	if !reflect.DeepEqual(res.MismatchedSwitches, []string{"brk1"}) {
		t.Fatalf("expect [brk1], got %v", res.MismatchedSwitches)
	}
}

func TestValidateFeederPowerSource_NoBusbarNeighbor(t *testing.T) {
	// 出线开关未与任何母线相邻（悬空开关）
	bus := feederCheckNode("bus1", "BusbarSection", "PD_30000000_Bay1")
	brk := feederCheckNode("brk1", "Breaker", "PD_30000000_Bay1")
	line := feederCheckNode("line1", "ACLineSegment", "feeder1")
	g := buildPathTestGraph(
		[]*GraphNode{bus, brk, line},
		[][2]string{{"brk1", "line1"}},
	)
	res := g.ValidateFeederPowerSource()
	if !reflect.DeepEqual(res.MismatchedSwitches, []string{"brk1"}) {
		t.Fatalf("无母线邻居应判不一致, got %v", res.MismatchedSwitches)
	}
}

func TestValidateFeederPowerSource_MixedSwitches(t *testing.T) {
	// 两个出线开关：一个一致一个不一致，仅列不一致的且有序
	bus := feederCheckNode("bus1", "BusbarSection", "PD_30000000_Bay1")
	brkOk := feederCheckNode("brk2_ok", "Breaker", "PD_30000000_Bay1")
	brkBad := feederCheckNode("brk1_bad", "Breaker", "PD_30000000_Bay3")
	g := buildPathTestGraph(
		[]*GraphNode{bus, brkOk, brkBad},
		[][2]string{{"bus1", "brk2_ok"}, {"bus1", "brk1_bad"}},
	)
	res := g.ValidateFeederPowerSource()
	if !reflect.DeepEqual(res.MismatchedSwitches, []string{"brk1_bad"}) {
		t.Fatalf("expect [brk1_bad], got %v", res.MismatchedSwitches)
	}
}
