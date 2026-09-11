package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"testing"
)

func TestTopoAnalysisService_IslandColor(t *testing.T) {

	_ = graphdatabase.InitGraphDatabase(&options.FalkordbOptions{
		Addr:     "192.168.52.184:6380",
		Username: "",
		Password: "GD5TKExU#Iu2wXm0",
	})
	_, _ = redis.GetClient(&redis.Option{Addrs: []string{"192.168.52.184:6379"}, Password: "RD5TKExE#Id2wXs1", Username: ""})
	srv := NewService()
	_, _ = srv.TopoAnalysisService().IslandColor(context.Background(), "1894646527285030914")
}

func TestPointerEquals(t *testing.T) {
	var data = map[string]*model.GraphNode{}
	data["1"] = &model.GraphNode{}
	p1 := data["1"]
	p2 := data["1"]
	t.Log(p1 == p2)
}

// TestCalculateLinePowerSupply 测试计算线路供电开关状态的函数
func TestCalculateLinePowerSupply(t *testing.T) {
	// 创建拓扑分析服务实例
	srv := NewService()
	topoSrv := srv.TopoAnalysisService().(*topoAnalysisService)

	// 测试用例1：供电路径A: 湘01; 路径B：湖03 -> 湖018D
	t.Log("测试用例1：供电路径A: 湘01; 路径B：湖03 -> 湖018D")
	testCalculateLinePowerSupplyCase1(t, topoSrv)

	// 测试用例3：供电路径A: 501->p105-101 -> 64; 路径B: p105-201->64
	t.Log("\n测试用例3：供电路径A: 501->p105-101 -> 64; 路径B: p105-201->64")
	testCalculateLinePowerSupplyCase2(t, topoSrv)
}

func testCalculateLinePowerSupplyCase1(t *testing.T, topoSrv *topoAnalysisService) {
	// 供电路径1: 湘01
	path1 := []*model.GraphNode{
		model.NewGraphNode("XIANG_01_ID", "湘01", "Breaker"),
	}

	// 供电路径2: 湖03 -> 湖018D
	path2 := []*model.GraphNode{
		model.NewGraphNode("HU_03_ID", "湖03", "Breaker"),
		model.NewGraphNode("HU_018D_ID", "湖018D", "Breaker"),
	}

	allPowerPaths := [][]*model.GraphNode{path1, path2}

	// 有序开关列表
	orderedSwitchIds := []string{
		"XIANG_01_ID", // 湘01
		"HU_03_ID",    // 湖03
		"HU_018D_ID",  // 湖018D
	}

	// 显示开关列表信息
	t.Logf("开关列表信息:")
	for i, switchId := range orderedSwitchIds {
		switchName := ""
		switch switchId {
		case "XIANG_01_ID":
			switchName = "湘01"
		case "HU_03_ID":
			switchName = "湖03"
		case "HU_018D_ID":
			switchName = "湖018D"
		}
		t.Logf("  索引 %d: %s (%s)", i, switchName, switchId)
	}

	// 调用函数进行测试
	result := topoSrv.calculateLinePowerSupply(context.Background(), allPowerPaths, orderedSwitchIds)

	// 输出测试结果
	t.Logf("测试用例1 - 计算得到的线路供电开关状态: %d条线路", len(result))
	for i, line := range result {
		t.Logf("线路 %d: %s", i+1, line.Line)
		t.Logf("  开关状态: %v", line.Status)

		// 显示每个开关的具体状态
		for j, status := range line.Status {
			switchId := orderedSwitchIds[j]
			switchName := ""
			switch switchId {
			case "XIANG_01_ID":
				switchName = "湘01"
			case "HU_03_ID":
				switchName = "湖03"
			case "HU_018D_ID":
				switchName = "湖018D"
			}
			stateStr := "断开"
			if status == 1 {
				stateStr = "闭合"
			}
			t.Logf("    索引 %d: %s (%s) - %s", j, switchName, switchId, stateStr)
		}
	}

	// 验证结果
	if len(result) != 2 {
		t.Errorf("期望2条线路，实际得到%d条", len(result))
	}

	if len(result) >= 1 {
		if result[0].Line != "湘01" {
			t.Errorf("第一条线路名称期望是'湘01'，实际是'%s'", result[0].Line)
		}
		// 当湘01线路供电时，湘01开关闭合，湖03和湖018D断开
		expectedStatus1 := []int{1, 1, 0}
		if !equalIntSlice(result[0].Status, expectedStatus1) {
			t.Errorf("线路'湘01'的开关状态期望是%v，实际是%v", expectedStatus1, result[0].Status)
		}
	}

	if len(result) >= 2 {
		if result[1].Line != "湖03" {
			t.Errorf("第二条线路名称期望是'湖03'，实际是'%s'", result[1].Line)
		}
		// 当湖03线路供电时，湖03和湖018D开关闭合，湘01断开
		expectedStatus2 := []int{0, 1, 1}
		if !equalIntSlice(result[1].Status, expectedStatus2) {
			t.Errorf("线路'湖03'的开关状态期望是%v，实际是%v", expectedStatus2, result[1].Status)
		}
	}
}

func testCalculateLinePowerSupplyCase2(t *testing.T, topoSrv *topoAnalysisService) {
	// 供电路径1: 501 -> p105-101 -> 64
	path1 := []*model.GraphNode{
		model.NewGraphNode("PD_B51C3EE08BFE4FD4E5BDF24DDF9A96E8", "坡501", "Breaker"),
		model.NewGraphNode("PD_303E6162564B7F0AFD41DC41C5B79F0E", "P105-101", "Breaker"),
		model.NewGraphNode("PD_04DD09EF52A7EBA30477E064032093AE", "64开关", "Breaker"),
	}

	// 供电路径2: p105-201 -> 64
	path2 := []*model.GraphNode{
		model.NewGraphNode("PD_9EE5615BEB0B6D801D90BF93093E86D7", "P105-201", "Breaker"),
		model.NewGraphNode("PD_04DD09EF52A7EBA30477E064032093AE", "64开关", "Breaker"),
	}

	allPowerPaths := [][]*model.GraphNode{path1, path2}

	// 有序开关列表
	orderedSwitchIds := []string{
		"PD_B51C3EE08BFE4FD4E5BDF24DDF9A96E8", // 坡501
		"PD_303E6162564B7F0AFD41DC41C5B79F0E", // P105-101
		"PD_9EE5615BEB0B6D801D90BF93093E86D7", // P105-201
		"PD_04DD09EF52A7EBA30477E064032093AE", // 64开关
	}

	// 显示开关列表信息
	t.Logf("开关列表信息:")
	for i, switchId := range orderedSwitchIds {
		switchName := ""
		switch switchId {
		case "PD_B51C3EE08BFE4FD4E5BDF24DDF9A96E8":
			switchName = "坡501"
		case "PD_303E6162564B7F0AFD41DC41C5B79F0E":
			switchName = "P105-101"
		case "PD_9EE5615BEB0B6D801D90BF93093E86D7":
			switchName = "P105-201"
		case "PD_04DD09EF52A7EBA30477E064032093AE":
			switchName = "64开关"
		}
		t.Logf("  索引 %d: %s (%s)", i, switchName, switchId)
	}

	// 调用函数进行测试
	result := topoSrv.calculateLinePowerSupply(context.Background(), allPowerPaths, orderedSwitchIds)

	// 输出测试结果
	t.Logf("测试用例3 - 计算得到的线路供电开关状态: %d条线路", len(result))
	for i, line := range result {
		t.Logf("线路 %d: %s", i+1, line.Line)
		t.Logf("  开关状态: %v", line.Status)

		// 显示每个开关的具体状态
		for j, status := range line.Status {
			switchId := orderedSwitchIds[j]
			switchName := ""
			switch switchId {
			case "PD_B51C3EE08BFE4FD4E5BDF24DDF9A96E8":
				switchName = "坡501"
			case "PD_303E6162564B7F0AFD41DC41C5B79F0E":
				switchName = "P105-101"
			case "PD_9EE5615BEB0B6D801D90BF93093E86D7":
				switchName = "P105-201"
			case "PD_04DD09EF52A7EBA30477E064032093AE":
				switchName = "64开关"
			}
			stateStr := "断开"
			if status == 1 {
				stateStr = "闭合"
			}
			t.Logf("    索引 %d: %s (%s) - %s", j, switchName, switchId, stateStr)
		}
	}

	// 验证结果
	if len(result) != 2 {
		t.Errorf("期望2条线路，实际得到%d条", len(result))
	}

	if len(result) >= 1 {
		if result[0].Line != "坡501" {
			t.Errorf("第一条线路名称期望是'坡501'，实际是'%s'", result[0].Line)
		}
		// 当坡501线路供电时，坡501、P105-101、64开关闭合，P105-201断开
		expectedStatus1 := []int{1, 1, 0, 1}
		if !equalIntSlice(result[0].Status, expectedStatus1) {
			t.Errorf("线路'坡501'的开关状态期望是%v，实际是%v", expectedStatus1, result[0].Status)
		}
	}

	if len(result) >= 2 {
		if result[1].Line != "P105-201" {
			t.Errorf("第二条线路名称期望是'P105-201'，实际是'%s'", result[1].Line)
		}
		// 当P105-201线路供电时，P105-201、64开关闭合，坡501也闭合，只需要断开P105-101即可
		// P105-201:闭合, P105-101:断开, 64开关:闭合, 坡501:闭合
		expectedStatus2 := []int{1, 0, 1, 1}
		if !equalIntSlice(result[1].Status, expectedStatus2) {
			t.Errorf("线路'P105-201'的开关状态期望是%v，实际是%v", expectedStatus2, result[1].Status)
		}
	}
}

// equalIntSlice 比较两个整数切片是否相等
func equalIntSlice(a, b []int) bool {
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
