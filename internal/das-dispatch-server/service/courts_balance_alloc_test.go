package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// newTestCourtsOutputs 构造三类台区输出记录（能力值按测试场景给定）
func newTestCourtsOutputs(storageUp, storageDown, chargeUp, chargeDown, pvDown float32) []*api.BalanceOutput {
	return []*api.BalanceOutput{
		{ControlAreaType: courtsAreaStorage, UpValue: storageUp, DownValue: storageDown},
		{ControlAreaType: courtsAreaPV, UpValue: 0, DownValue: pvDown},
		{ControlAreaType: courtsAreaCharging, UpValue: chargeUp, DownValue: chargeDown},
	}
}

// findTestOutput 按类型取输出记录
func findTestOutput(list []*api.BalanceOutput, areaType string) *api.BalanceOutput {
	for _, item := range list {
		if item.ControlAreaType == areaType {
			return item
		}
	}
	return nil
}

func assertCourtsValue(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Fatalf("%s = %.2f, want %.2f", name, got, want)
	}
}

// TestCourtsDispatchPriorityByDirection 校验第一层顺序表按方向选取
func TestCourtsDispatchPriorityByDirection(t *testing.T) {
	down := courtsDispatchPriorityByDirection(-17.15)
	if len(down) != 2 || down[0] != courtsAreaStorage || down[1] != courtsAreaCharging {
		t.Fatalf("减载方向顺序表错误: %v", down)
	}

	up := courtsDispatchPriorityByDirection(10)
	if len(up) != 3 || up[0] != courtsAreaStorage || up[1] != courtsAreaCharging || up[2] != courtsAreaPV {
		t.Fatalf("增载方向顺序表错误: %v", up)
	}

	// counts=0 走增载方向顺序表，但分配量全为0
	if zero := courtsDispatchPriorityByDirection(0); len(zero) != 3 {
		t.Fatalf("counts=0 应走增载方向顺序表, got %v", zero)
	}
}

// TestAllocateCourtsOutputsLoadDownStorageEnough counts<0 且储能能力足够：储能独担，充电桩与光伏不参与
func TestAllocateCourtsOutputsLoadDownStorageEnough(t *testing.T) {
	list := newTestCourtsOutputs(50, -50, 30, -20, -60)

	var s courtsBalanceService
	s.allocateCourtsOutputs(list, -40)

	assertCourtsValue(t, "储能 target", findTestOutput(list, courtsAreaStorage).TargetValue, 40)
	assertCourtsValue(t, "储能 deviation", findTestOutput(list, courtsAreaStorage).Deviation, 0)
	assertCourtsValue(t, "充电桩 target", findTestOutput(list, courtsAreaCharging).TargetValue, 0)
	assertCourtsValue(t, "光伏 target", findTestOutput(list, courtsAreaPV).TargetValue, 0)
}

// TestAllocateCourtsOutputsLoadDownFallbackToCharging counts<0 且储能不足：余量顺延给充电桩降功率，光伏仍无法承担
func TestAllocateCourtsOutputsLoadDownFallbackToCharging(t *testing.T) {
	list := newTestCourtsOutputs(25, -25, 30, -20, -60)

	var s courtsBalanceService
	s.allocateCourtsOutputs(list, -70)

	assertCourtsValue(t, "储能 target", findTestOutput(list, courtsAreaStorage).TargetValue, 25)
	assertCourtsValue(t, "充电桩 target", findTestOutput(list, courtsAreaCharging).TargetValue, -20)
	// 减载方向光伏不入顺序表，即使有下调能力也保持0
	assertCourtsValue(t, "光伏 target", findTestOutput(list, courtsAreaPV).TargetValue, 0)
	// 能力不足的未吸收部分不是误差，分配阶段不写入任何偏差值
	assertCourtsValue(t, "储能 deviation", findTestOutput(list, courtsAreaStorage).Deviation, 0)
	assertCourtsValue(t, "充电桩 deviation", findTestOutput(list, courtsAreaCharging).Deviation, 0)
}

// TestAllocateCourtsOutputsLoadUpAllThree counts>0 且三类能力均不足：储能充电 → 充电桩增充 → 光伏弃光依次吃满
func TestAllocateCourtsOutputsLoadUpAllThree(t *testing.T) {
	list := newTestCourtsOutputs(50, -50, 30, -20, -60)

	var s courtsBalanceService
	s.allocateCourtsOutputs(list, 95)

	assertCourtsValue(t, "储能 target", findTestOutput(list, courtsAreaStorage).TargetValue, -50)
	assertCourtsValue(t, "充电桩 target", findTestOutput(list, courtsAreaCharging).TargetValue, 30)
	assertCourtsValue(t, "光伏 target", findTestOutput(list, courtsAreaPV).TargetValue, -15)
	assertCourtsValue(t, "光伏 deviation", findTestOutput(list, courtsAreaPV).Deviation, 0)
}

// TestAllocateCourtsOutputsLoadUpStorageEnough counts>0 且储能能力足够：仅储能充电，不触发弃光
func TestAllocateCourtsOutputsLoadUpStorageEnough(t *testing.T) {
	list := newTestCourtsOutputs(50, -50, 30, -20, -60)

	var s courtsBalanceService
	s.allocateCourtsOutputs(list, 30)

	assertCourtsValue(t, "储能 target", findTestOutput(list, courtsAreaStorage).TargetValue, -30)
	assertCourtsValue(t, "充电桩 target", findTestOutput(list, courtsAreaCharging).TargetValue, 0)
	assertCourtsValue(t, "光伏 target", findTestOutput(list, courtsAreaPV).TargetValue, 0)
}

// TestAllocateCourtsDeviceTargetsByCapability 校验第二层：同类多台设备按可调能力比例水填充
func TestAllocateCourtsDeviceTargetsByCapability(t *testing.T) {
	devices := []*courtsDeviceTarget{
		{DeviceID: "d1", UpValue: 30, DownValue: -30},
		{DeviceID: "d2", UpValue: 10, DownValue: -10},
	}

	remain := allocateCourtsDeviceTargets(devices, 20, enums.AllotAdjustAllot)
	if !isZero(remain, 2) {
		t.Fatalf("remain = %.2f, want 0", remain)
	}
	// 能力比 3:1 → 15 / 5
	assertCourtsValue(t, "d1 alloc", devices[0].AllocValue, 15)
	assertCourtsValue(t, "d2 alloc", devices[1].AllocValue, 5)
}

// TestAllocateCourtsDeviceTargetsWaterFill 一台到达限值后退出，余量继续在剩余设备间分摊，总能力不足的余量返回
func TestAllocateCourtsDeviceTargetsWaterFill(t *testing.T) {
	devices := []*courtsDeviceTarget{
		{DeviceID: "d1", UpValue: 30, DownValue: -30},
		{DeviceID: "d2", UpValue: 10, DownValue: -10},
	}

	remain := allocateCourtsDeviceTargets(devices, 45, enums.AllotAdjustAllot)
	assertCourtsValue(t, "d1 alloc", devices[0].AllocValue, 30)
	assertCourtsValue(t, "d2 alloc", devices[1].AllocValue, 10)
	assertCourtsValue(t, "remain", remain, 5)
}

// TestAllocateCourtsDeviceTargetsDowndirection 下调方向同样按可调能力比例分配
func TestAllocateCourtsDeviceTargetsDownDirection(t *testing.T) {
	devices := []*courtsDeviceTarget{
		{DeviceID: "d1", UpValue: 30, DownValue: -30},
		{DeviceID: "d2", UpValue: 10, DownValue: -10},
	}

	remain := allocateCourtsDeviceTargets(devices, -20, enums.AllotAdjustAllot)
	if !isZero(remain, 2) {
		t.Fatalf("remain = %.2f, want 0", remain)
	}
	assertCourtsValue(t, "d1 alloc", devices[0].AllocValue, -15)
	assertCourtsValue(t, "d2 alloc", devices[1].AllocValue, -5)
}
