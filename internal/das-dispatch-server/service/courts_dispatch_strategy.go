package service

import (
	"context"
	"fmt"
	"log"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// courtsDispatchStrategy 台区下发策略接口
// 方法作用：按可控区域类型（StorageDevice/PhotoVoltaicDevice/ChargingGun）插拔下发规则
// 必要性：阶段2将下发逻辑策略化；阶段3多设备分配后逐设备从注册表取策略构建指令
type courtsDispatchStrategy interface {
	// ControlAreaType 策略对应的可控区域类型
	ControlAreaType() string

	// PropertyName 策略对应的云辅控属性名
	// 必要性：设备级下发复用同一属性名，避免属性名在两处维护
	PropertyName() string

	// BuildCommand 根据输出记录与该设备分得的调节值构建下发指令
	// 返回 (nil, nil) 表示该设备无需下发（如目标设备缺失）；返回 error 表示构建失败，中止本轮下发
	BuildCommand(ctx context.Context, s *courtsBalanceService, output *api.BalanceOutput, target float32) (*courtsControlCommand, error)

	// BuildDeviceCommand 设备级下发时，将单台设备分得的调节值构建为指令
	// 必要性：光伏需按"单台设备额定容量"换算限功率百分比，不能直接下发功率值
	BuildDeviceCommand(ctx context.Context, s *courtsBalanceService, output *api.BalanceOutput, device *courtsDeviceTarget) (*courtsControlCommand, error)

	// BuildRestoreCommand 构建"恢复"指令：本轮该类型无调节量、但设备侧仍残留调节状态时下发
	// 返回 nil 表示该类型无需恢复
	BuildRestoreCommand(ctx context.Context, s *courtsBalanceService, output *api.BalanceOutput) ([]*courtsControlCommand, error)
}

// courtsControlCommand 台区单设备下发指令（设备解析后的下发参数）
type courtsControlCommand struct {
	// controlId 目标设备控制ID（如SCU mrid）
	controlId string
	// controlName 目标设备名称（落控制日志）
	controlName string
	// controlAreaID 可控区域ID（落控制日志排障用）
	controlAreaID string
	// controlAreaType 可控区域类型（用于识别光伏指令，同步限功率状态）
	controlAreaType string
	// propertyName 云辅控属性名
	propertyName string
	// value 下发的属性值字符串（已格式化）
	value string
	// planValue 计划调节值（落控制日志）；光伏为限功率百分比
	planValue float32
	// realValue 实际值（落控制日志）
	realValue float32
	// targetPower 目标有功功率绝对值(kW)（落控制日志）
	// 必要性：planValue 对储能/充电桩是调节量、对光伏是百分比，口径不统一；
	// 记下绝对目标值后，"调控偏差 = 实测功率 - targetPower"才能对所有类型统一计算
	targetPower float32
	// percent 光伏限功率百分比（0-100，仅光伏指令使用）
	percent float32
}

// courtsDispatchStrategyRegistry 台区下发策略注册表：key=ControlAreaType
var courtsDispatchStrategyRegistry = map[string]courtsDispatchStrategy{}

// registerCourtsDispatchStrategy 注册台区下发策略
func registerCourtsDispatchStrategy(strategy courtsDispatchStrategy) {
	courtsDispatchStrategyRegistry[strategy.ControlAreaType()] = strategy
}

// getCourtsDispatchStrategy 按可控区域类型查找下发策略
func getCourtsDispatchStrategy(controlAreaType string) courtsDispatchStrategy {
	return courtsDispatchStrategyRegistry[controlAreaType]
}

// 云辅控控制属性名。
// 储能属性已确认并全链路使用；光伏/充电桩属性名云辅控尚未确认，
// 当前沿用 regulation_service.getControlPropertyName 的默认占位 targetPower，
// 确认后仅需修改对应常量，策略与下发主干无需改动。
const (
	courtsStorageProp = "TotW_Set_StorageD"
	courtsPVProp      = "targetPower" // TODO: 待云辅控确认光伏属性名后替换
	courtsChargeProp  = "targetPower" // TODO: 待云辅控确认充电桩属性名后替换
)

// clampCourtsTarget 将目标值钳位到设备可调范围内（与重构前储能钳位逻辑一致）
func clampCourtsTarget(target, up, down float32) float32 {
	if target > 0 && target > up {
		return up
	}
	if target < 0 && target < down {
		return down
	}
	return target
}

// buildCourtsAreaCommand 通用下发指令构建：目标值钳位 + 解析台区SCU控制ID
// 各类型策略共用；控制ID解析统一走 QueryCourtsScuId（与原储能行为一致）
func buildCourtsAreaCommand(s *courtsBalanceService, output *api.BalanceOutput,
	target float32, propertyName string) (*courtsControlCommand, error) {

	// 限制目标值在可调范围内
	targetValue := clampCourtsTarget(target, output.UpValue, output.DownValue)

	// 获取设备的控制ID(mrid)
	courtsScuId, err := s.yfkAdapter.QueryCourtsScuId(context.Background(), output.ControlAreaID)
	if err != nil {
		log.Printf("查询台区SCU ID失败: %v, courtsId=%s", err, output.ControlAreaID)
		return nil, err
	}
	if courtsScuId == "" {
		log.Printf("未找到台区对应的SCU设备, courtsId=%s", output.ControlAreaID)
		return nil, nil
	}
	log.Printf("查询台区SCU ID成功: %s, courtsId=%s", courtsScuId, output.ControlAreaID)

	return &courtsControlCommand{
		controlId:       courtsScuId,
		controlName:     output.ControlAreaName,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: output.ControlAreaType,
		propertyName:    propertyName,
		value:           fmt.Sprintf("%.2f", targetValue),
		planValue:       targetValue,
		realValue:       output.RealValue,
	}, nil
}

// buildCourtsDefaultDeviceCommand 通用设备级指令构建（储能/充电桩等直接下发功率值的类型）
// 下发值为绝对设定功率 = 当前功率 + 分得调节量：设备属性（TotW_Set_StorageD / PhW_Set）
// 语义是"设定功率"而非"调节增量"，与手动下发（manualSendValue + realValue）口径一致；
// 同时把该绝对值落到 targetPower，遥测采样后才能按"实测 - 目标"算偏差
func buildCourtsDefaultDeviceCommand(output *api.BalanceOutput, device *courtsDeviceTarget, propertyName string) *courtsControlCommand {
	name := device.DeviceName
	if name == "" {
		name = output.ControlAreaName
	}
	targetPower := roundCourtsValue(device.CurrentPower + device.AllocValue)
	return &courtsControlCommand{
		controlId:       device.DeviceID,
		controlName:     name,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: output.ControlAreaType,
		propertyName:    propertyName,
		value:           fmt.Sprintf("%.2f", targetPower),
		planValue:       device.AllocValue,
		realValue:       device.CurrentPower,
		targetPower:     targetPower,
	}
}

// storageCourtsDispatchStrategy 储能下发策略
type storageCourtsDispatchStrategy struct{}

// ControlAreaType 可控区域类型：StorageDevice
func (storageCourtsDispatchStrategy) ControlAreaType() string {
	return courtsAreaStorage
}

// PropertyName 储能控制属性名
func (storageCourtsDispatchStrategy) PropertyName() string {
	return courtsStorageProp
}

// BuildCommand 构建储能下发指令（属性名已确认：TotW_Set_StorageD）
func (storageCourtsDispatchStrategy) BuildCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, target float32) (*courtsControlCommand, error) {
	return buildCourtsAreaCommand(s, output, target, courtsStorageProp)
}

// BuildDeviceCommand 构建储能设备级下发指令（直接下发功率值）
func (storageCourtsDispatchStrategy) BuildDeviceCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, device *courtsDeviceTarget) (*courtsControlCommand, error) {
	if device.AllocValue > 0 && device.UpValue <= 0 {
		return nil, nil
	}
	return buildCourtsDefaultDeviceCommand(output, device, courtsDevicePropertyName(courtsAreaStorage, courtsStorageProp)), nil
}

// BuildRestoreCommand 储能无需恢复（下发值即目标功率，无黏性限功率状态）
func (storageCourtsDispatchStrategy) BuildRestoreCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput) ([]*courtsControlCommand, error) {
	return nil, nil
}

// pvCourtsDispatchStrategy 光伏下发策略
type pvCourtsDispatchStrategy struct{}

// ControlAreaType 可控区域类型：PhotoVoltaicDevice
func (pvCourtsDispatchStrategy) ControlAreaType() string {
	return courtsAreaPV
}

// PropertyName 光伏限功率百分比控制属性名
func (pvCourtsDispatchStrategy) PropertyName() string {
	return courtsPvPercentProp
}

// BuildCommand 构建光伏下发指令
// 方法作用：将功率下调目标换算为"占额定容量"的限功率百分比后下发
// 必要性：现场光伏只能按百分比限功率，不能直接下发功率值；且光伏物理上只能降低出力
func (pvCourtsDispatchStrategy) BuildCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, target float32) (*courtsControlCommand, error) {

	// 防御：光伏不能增大出力，出现上调目标时直接跳过并告警
	if target > 0 && !isZero(target, 2) {
		log.Printf("光伏不支持上调出力，跳过下发: courtsId=%s, target=%.2f", output.AreaID, target)
		return nil, nil
	}

	// 本轮无调节量：若设备侧仍处于限功率状态，需要下发恢复指令
	if isZero(target, 2) {
		if !s.isCourtsPvLimited(ctx, output.AreaID) {
			return nil, nil
		}
		cmds, err := s.buildCourtsPvRestoreCommands(ctx, output)
		if err != nil || len(cmds) == 0 {
			return nil, err
		}
		return cmds[0], nil
	}

	// 钳位到光伏可调范围（改动量为负，下限为-当前发电功率）
	targetValue := clampCourtsTarget(target, output.UpValue, output.DownValue)
	targetPower, percent, ok := courtsPvLimitPercent(output.BaseValue, output.RatedValue, targetValue)
	if !ok {
		log.Printf("光伏限功率百分比换算失败，跳过下发: courtsId=%s, current=%.2f, rated=%.2f, target=%.2f",
			output.AreaID, output.BaseValue, output.RatedValue, targetValue)
		return nil, nil
	}

	courtsScuId, err := s.yfkAdapter.QueryCourtsScuId(ctx, output.ControlAreaID)
	if err != nil {
		log.Printf("查询台区SCU ID失败: %v, courtsId=%s", err, output.ControlAreaID)
		return nil, err
	}
	if courtsScuId == "" {
		log.Printf("未找到台区对应的SCU设备, courtsId=%s", output.ControlAreaID)
		return nil, nil
	}

	log.Printf("光伏限功率换算: courtsId=%s, current=%.2fkW, rated=%.2fkW, target=%.2fkW, percent=%.2f%%",
		output.AreaID, output.BaseValue, output.RatedValue, targetValue, percent)

	return &courtsControlCommand{
		controlId:       courtsScuId,
		controlName:     output.ControlAreaName,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: courtsAreaPV,
		propertyName:    courtsPvPercentProp,
		value:           fmt.Sprintf("%.2f", percent),
		planValue:       percent,
		realValue:       output.BaseValue,
		targetPower:     targetPower,
		percent:         percent,
	}, nil
}

// BuildDeviceCommand 构建设备级光伏限功率指令
// 方法作用：按单台设备"当前发电功率 + 分得调节量"占其额定容量换算百分比
func (pvCourtsDispatchStrategy) BuildDeviceCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, device *courtsDeviceTarget) (*courtsControlCommand, error) {

	// 防御：光伏不能增大出力
	if device.AllocValue > 0 && !isZero(device.AllocValue, 2) {
		log.Printf("光伏不支持上调出力，跳过设备下发: courtsId=%s, deviceId=%s, alloc=%.2f",
			output.AreaID, device.DeviceID, device.AllocValue)
		return nil, nil
	}

	targetPower, percent, ok := courtsPvLimitPercent(device.CurrentPower, device.RatedPower, device.AllocValue)
	if !ok {
		log.Printf("光伏设备限功率百分比换算失败，跳过下发: courtsId=%s, deviceId=%s, current=%.2f, rated=%.2f, alloc=%.2f",
			output.AreaID, device.DeviceID, device.CurrentPower, device.RatedPower, device.AllocValue)
		return nil, nil
	}

	log.Printf("光伏设备限功率换算: courtsId=%s, deviceId=%s, current=%.2fkW, rated=%.2fkW, alloc=%.2fkW, percent=%.2f%%, target=%.2fkW",
		output.AreaID, device.DeviceID, device.CurrentPower, device.RatedPower, device.AllocValue, percent, targetPower)

	return newCourtsPvDeviceCommand(output, device, targetPower, percent), nil
}

// BuildRestoreCommand 构建光伏恢复满出力指令
func (pvCourtsDispatchStrategy) BuildRestoreCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput) ([]*courtsControlCommand, error) {
	if !s.isCourtsPvLimited(ctx, output.AreaID) {
		return nil, nil
	}
	return s.buildCourtsPvRestoreCommands(ctx, output)
}

// chargingCourtsDispatchStrategy 充电桩下发策略
type chargingCourtsDispatchStrategy struct{}

// ControlAreaType 可控区域类型：ChargingGun
func (chargingCourtsDispatchStrategy) ControlAreaType() string {
	return courtsAreaCharging
}

// PropertyName 充电桩控制属性名（待云辅控确认）
func (chargingCourtsDispatchStrategy) PropertyName() string {
	return courtsChargeProp
}

// BuildCommand 构建充电桩下发指令（属性名待云辅控确认，见 courtsChargeProp）
func (chargingCourtsDispatchStrategy) BuildCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, target float32) (*courtsControlCommand, error) {
	return buildCourtsAreaCommand(s, output, target, courtsChargeProp)
}

// BuildDeviceCommand 构建充电桩设备级下发指令（直接下发功率值）
func (chargingCourtsDispatchStrategy) BuildDeviceCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, device *courtsDeviceTarget) (*courtsControlCommand, error) {
	return buildCourtsDefaultDeviceCommand(output, device, courtsDevicePropertyName(courtsAreaCharging, courtsChargeProp)), nil
}

// BuildRestoreCommand 充电桩无需恢复
func (chargingCourtsDispatchStrategy) BuildRestoreCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput) ([]*courtsControlCommand, error) {
	return nil, nil
}

func init() {
	registerCourtsDispatchStrategy(storageCourtsDispatchStrategy{})
	registerCourtsDispatchStrategy(pvCourtsDispatchStrategy{})
	registerCourtsDispatchStrategy(chargingCourtsDispatchStrategy{})
}
