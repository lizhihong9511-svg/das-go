package service

import (
	"context"
	"log"
	"math"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// 台区可控设备类型（与 BalanceOutput.ControlAreaType 取值一致）
// 其余元信息（台账编码、遥测点、别名、展示顺序）统一在 courts_resource_registry.go 维护
const (
	courtsAreaStorage  = "StorageDevice"
	courtsAreaPV       = "PhotoVoltaicDevice"
	courtsAreaCharging = "ChargingGun"
)

// courtsDevicePowerTimeout 单台设备实时功率读取超时
const courtsDevicePowerTimeout = 2 * time.Second

// courtsDeviceTarget 单台设备的可调信息（设备级分配的输入/输出）
type courtsDeviceTarget struct {
	// DeviceID 设备mrid（设备级下发的控制ID）
	DeviceID string
	// DeviceName 设备名称（落控制日志）
	DeviceName string
	// CurrentPower 当前有功功率（放电/发电为正，充电/用电为负）
	CurrentPower float32
	// RatedPower 额定功率（来自台账，缺失时为0）
	RatedPower float32
	// UpValue 本设备可上调容量
	UpValue float32
	// DownValue 本设备可下调容量（负值）
	DownValue float32
	// AllocValue 本设备分得的调节值
	AllocValue float32
}

// buildCourtsCommands 按当前下发模式构建本轮下发指令
// SCU 模式：每个设备类型一条指令（目标为台区SCU）；
// DEVICE 模式：每个设备类型先分配到单台设备，再逐台构建指令
// 目标值为0的类型不参与本轮分配，仅在该类型设备侧仍残留调节状态时构建恢复指令（如光伏限功率）
func (s *courtsBalanceService) buildCourtsCommands(ctx context.Context, courtsId string,
	paramVo *api.BalanceParamVo, outputs []*api.BalanceOutput) ([]*courtsControlCommand, error) {

	targets := make([]*api.BalanceOutput, 0, len(outputs))
	restores := make([]*api.BalanceOutput, 0, 1)
	for _, output := range outputs {
		if output == nil {
			continue
		}
		if isZero(output.TargetValue, 2) {
			restores = append(restores, output)
			continue
		}
		targets = append(targets, output)
	}

	cmds := make([]*courtsControlCommand, 0, len(outputs))
	if len(targets) > 0 {
		var (
			targetCmds []*courtsControlCommand
			err        error
		)
		if GetCourtsDispatchMode() == CourtsDispatchModeDevice {
			targetCmds, err = s.buildCourtsDeviceCommands(ctx, courtsId, paramVo, targets)
		} else {
			targetCmds, err = s.buildCourtsScuCommands(ctx, courtsId, targets)
		}
		if err != nil {
			return nil, err
		}
		cmds = append(cmds, targetCmds...)
	}

	// 恢复指令：仅光伏等具有黏性调节状态的类型会返回指令
	for _, output := range restores {
		strategy := getCourtsDispatchStrategy(output.ControlAreaType)
		if strategy == nil {
			continue
		}
		restoreCmds, err := strategy.BuildRestoreCommand(ctx, s, output)
		if err != nil {
			return nil, err
		}
		cmds = append(cmds, restoreCmds...)
	}
	return cmds, nil
}

// buildCourtsScuCommands 类型级聚合下发：每个类型一条指令，目标设备为台区SCU
func (s *courtsBalanceService) buildCourtsScuCommands(ctx context.Context, courtsId string,
	outputs []*api.BalanceOutput) ([]*courtsControlCommand, error) {

	cmds := make([]*courtsControlCommand, 0, len(outputs))
	for _, output := range outputs {
		strategy := getCourtsDispatchStrategy(output.ControlAreaType)
		if strategy == nil {
			log.Printf("未注册的台区下发策略, controlAreaType=%s, courtsId=%s", output.ControlAreaType, courtsId)
			continue
		}
		cmd, err := strategy.BuildCommand(ctx, s, output, output.TargetValue)
		if err != nil {
			// 构建失败（如查询控制ID出错）：中止本轮下发
			return nil, err
		}
		if cmd == nil {
			continue
		}
		cmds = append(cmds, cmd)
	}
	return cmds, nil
}

// buildCourtsDeviceCommands 设备级下发：类型目标二次分配到单台设备后逐台下发
// 设备清单缺失/查询失败时回退该类型的SCU聚合下发，保证调节能力不丢失
func (s *courtsBalanceService) buildCourtsDeviceCommands(ctx context.Context, courtsId string,
	paramVo *api.BalanceParamVo, outputs []*api.BalanceOutput) ([]*courtsControlCommand, error) {

	cmds := make([]*courtsControlCommand, 0, len(outputs))
	for _, output := range outputs {
		strategy := getCourtsDispatchStrategy(output.ControlAreaType)
		if strategy == nil {
			log.Printf("未注册的台区下发策略, controlAreaType=%s, courtsId=%s", output.ControlAreaType, courtsId)
			continue
		}

		devices, err := s.loadCourtsDevices(ctx, courtsId, output.ControlAreaType)
		if err != nil {
			log.Printf("设备级下发：查询台区设备失败，回退SCU聚合下发: courtsId=%s, type=%s, err=%v",
				courtsId, output.ControlAreaType, err)
			cmd, buildErr := strategy.BuildCommand(ctx, s, output, output.TargetValue)
			if buildErr != nil {
				return nil, buildErr
			}
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			continue
		}
		if len(devices) == 0 {
			log.Printf("设备级下发：台区无可用设备，回退SCU聚合下发: courtsId=%s, type=%s",
				courtsId, output.ControlAreaType)
			cmd, buildErr := strategy.BuildCommand(ctx, s, output, output.TargetValue)
			if buildErr != nil {
				return nil, buildErr
			}
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			continue
		}

		remain := allocateCourtsDeviceTargets(devices, output.TargetValue, paramVo.Allot)
		if !isZero(remain, 2) {
			// 未分配到设备的调节量是设备可调能力缺口，不是下发与反馈之间的误差，不写入 Deviation
			log.Printf("设备级下发：设备可调能力不足，未分配调节量 %.2f（仅记缺口，不计入误差）: courtsId=%s, type=%s",
				remain, courtsId, output.ControlAreaType)
		}

		for _, device := range devices {
			if isZero(device.AllocValue, 2) {
				continue
			}
			cmd, buildErr := strategy.BuildDeviceCommand(ctx, s, output, device)
			if buildErr != nil {
				return nil, buildErr
			}
			if cmd == nil {
				continue
			}
			cmds = append(cmds, cmd)
			log.Printf("设备级下发分配: courtsId=%s, type=%s, deviceId=%s, power=%.2f, rated=%.2f, up=%.2f, down=%.2f, target=%.2f, value=%s",
				courtsId, output.ControlAreaType, device.DeviceID, device.CurrentPower,
				device.RatedPower, device.UpValue, device.DownValue, device.AllocValue, cmd.value)
		}
	}
	return cmds, nil
}

// loadCourtsDevices 查询台区下指定类型的设备，并计算各自可调能力
func (s *courtsBalanceService) loadCourtsDevices(ctx context.Context, courtsId, controlAreaType string) ([]*courtsDeviceTarget, error) {
	label, ok := courtsEquipmentTypeLabel[controlAreaType]
	if !ok {
		return nil, nil
	}

	equipments, err := s.yfkAdapter.GetListByTypes(ctx, s.tokenId, "", courtsId, []string{label})
	if err != nil {
		return nil, err
	}

	devices := make([]*courtsDeviceTarget, 0, len(equipments))
	seen := make(map[string]struct{}, len(equipments))
	for _, equipment := range equipments {
		if equipment == nil || equipment.Mrid == "" {
			continue
		}
		if _, exists := seen[equipment.Mrid]; exists {
			continue
		}
		seen[equipment.Mrid] = struct{}{}

		power, hasPower := queryCourtsDevicePower(equipment.Mrid, controlAreaType)
		rated := float32(0)
		if info, infoErr := s.yfkAdapter.GetDeviceById(ctx, s.tokenId, equipment.Mrid); infoErr == nil && info != nil {
			if info.RatedPower != nil && *info.RatedPower > 0 {
				rated = *info.RatedPower
			}
			if !hasPower && info.ActivePower != nil {
				power = *info.ActivePower
			}
		}

		// 台账缺额定容量且无实时功率：无法评估可调能力，跳过该设备
		if rated <= 0 && power == 0 {
			log.Printf("设备级下发：设备缺少额定容量与实时功率，跳过: courtsId=%s, deviceId=%s", courtsId, equipment.Mrid)
			continue
		}

		up, down := courtsDeviceCapability(controlAreaType, power, rated)
		devices = append(devices, &courtsDeviceTarget{
			DeviceID:     equipment.Mrid,
			DeviceName:   equipment.Name,
			CurrentPower: power,
			RatedPower:   rated,
			UpValue:      roundCourtsValue(up),
			DownValue:    roundCourtsValue(down),
		})
	}
	return devices, nil
}

// queryCourtsDevicePower 从Redis读取单台设备实时功率
// 返回 (功率, 是否取到)；取不到时由调用方回退台账实时值
func queryCourtsDevicePower(deviceId, controlAreaType string) (float32, bool) {
	if globalRedisClient == nil || globalRedisClient.Client == nil {
		return 0, false
	}
	prop, ok := courtsDevicePowerProp[controlAreaType]
	if !ok {
		return 0, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), courtsDevicePowerTimeout)
	defer cancel()

	val, err := globalRedisClient.Client.HGet(ctx, "t_dt_yc:"+deviceId+":"+prop, "value").Result()
	if err != nil || val == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0, false
	}
	return float32(value), true
}

// courtsDeviceCapability 计算单台设备可调上下限
// 口径与 das-config-server utils.GetStorageAdjustRange/GetPvAdjustRange/GetChargingPileAdjustRange 保持一致
func courtsDeviceCapability(controlAreaType string, power, rated float32) (float32, float32) {
	switch controlAreaType {
	case courtsAreaStorage:
		switch {
		case rated == 0 && power == 0:
			return 0, 0
		case power == 0:
			return rated, -rated
		case power > 0:
			return rated - power, -(rated + power)
		default:
			return rated + power, -rated + power
		}
	case courtsAreaPV:
		// 光伏只能压出力：可调范围 [-当前功率, 0]
		if rated == 0 && power == 0 {
			return 0, 0
		}
		if power < 0 {
			power = 0
		}
		return 0, -power
	case courtsAreaCharging:
		if rated == 0 && power == 0 {
			return 0, 0
		}
		if power > 0 {
			return rated - power, -power
		}
		return rated, 0
	case courtsAreaDiesel:
		// 油机：功率区间 [0, 额定]，上调为增发、下调为降出力（最低到0停机）。
		// 与储能的区别：下限不会比 -当前出力 更负，即油机不能当负荷吸收有功，
		// 口径与 das-config-server utils.GetDieselAdjustRange 保持一致
		if rated == 0 && power == 0 {
			return 0, 0
		}
		if power < 0 {
			// 遥测异常（如停机瞬间反向计量）：按 0 处理，避免算出负的出力上限
			power = 0
		}
		if rated <= 0 {
			// 台账缺额定容量：只允许下调，不允许增发
			return 0, -power
		}
		up := rated - power
		if up < 0 {
			up = 0
		}
		return up, -power
	}
	return 0, 0
}

// courtsDeviceRemain 返回设备在 dir 方向（正=上调，负=下调）剩余可调容量
func courtsDeviceRemain(device *courtsDeviceTarget, dir float32) float32 {
	if dir > 0 {
		remain := device.UpValue - device.AllocValue
		if remain < 0 {
			return 0
		}
		return remain
	}
	if dir < 0 {
		remain := device.AllocValue - device.DownValue
		if remain < 0 {
			return 0
		}
		return remain
	}
	return 0
}

// allocateCourtsDeviceTargets 将类型级目标值分配到单台设备
// 分配方式：ADJUST_MEAN 均分；其余（含 ADJUST_ALLOT/空）按各设备该方向可调能力比例分配
// 采用迭代水填充：某台到达自身限值后退出下一轮，余量继续在剩余设备间分摊
// 返回未能分配完的余量（设备总能力不足时非0）
func allocateCourtsDeviceTargets(devices []*courtsDeviceTarget, target float32, allot enums.AllotTypeEnum) float32 {
	for _, device := range devices {
		device.AllocValue = 0
	}
	if len(devices) == 0 || isZero(target, 2) {
		return 0
	}

	remaining := target
	candidates := make([]*courtsDeviceTarget, 0, len(devices))
	for _, device := range devices {
		if courtsDeviceRemain(device, target) > 0 {
			candidates = append(candidates, device)
		}
	}

	for round := 0; round < len(devices)+1 && len(candidates) > 0 && !isZero(remaining, 2); round++ {
		// 本轮待分配量快照：权重与份额都必须基于同一份基数，
		// 若在循环内使用已被扣减的 remaining 计算 share，会造成比例失真且余量无法在有限轮次内收敛
		roundRemaining := remaining
		weights := make([]float32, len(candidates))
		totalWeight := float32(0)
		for i, device := range candidates {
			weight := float32(1) // 均分
			if allot.Key != enums.AllotAdjustMean.Key {
				weight = courtsDeviceRemain(device, roundRemaining) // 按可调能力
			}
			weights[i] = weight
			totalWeight += weight
		}
		if totalWeight <= 0 {
			break
		}

		progressed := false
		next := make([]*courtsDeviceTarget, 0, len(candidates))
		for i, device := range candidates {
			share := roundRemaining * weights[i] / totalWeight
			available := courtsDeviceRemain(device, roundRemaining)
			amount := float32(share)
			if math.Abs(float64(amount)) > float64(available) {
				amount = float32(math.Copysign(float64(available), float64(share)))
			}
			amount = roundCourtsValue(amount)
			if isZero(amount, 2) {
				continue
			}

			device.AllocValue = roundCourtsValue(device.AllocValue + amount)
			remaining = roundCourtsValue(remaining - amount)
			progressed = true

			if courtsDeviceRemain(device, remaining) > 0 {
				next = append(next, device)
			}
		}
		candidates = next
		if !progressed {
			break
		}
	}
	return remaining
}

// roundCourtsValue 保留两位小数（与下发值格式一致）
func roundCourtsValue(value float32) float32 {
	return float32(math.Round(float64(value)*100) / 100)
}
