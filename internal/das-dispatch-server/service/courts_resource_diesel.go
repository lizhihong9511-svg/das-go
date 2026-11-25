package service

import (
	"context"
	"fmt"
	"log"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

/*
*
油机（柴油发电机）接入。

=====================================================================

	临时定义区块：设备台账模板/云辅控点表尚未提供油机定义，
	以下 4 个标识为临时约定，正式编码确认后**只改本区块**即可，
	其余代码（注册表、策略、优先级、采样、前端字段）均按常量引用，无需改动。

=====================================================================
*/
const (
	// courtsAreaDiesel 可控区域类型业务名（落 t_balance_control_log.control_area_type）
	courtsAreaDiesel = "DieselGenerator"
	// courtsDieselTypeCodeTemp TODO 台账设备类型编码（临时占用，未与 10001~100118 冲突）
	courtsDieselTypeCodeTemp = "10019"
	// courtsDieselPowerPropTemp TODO 实时功率遥测点后缀（聚合口径 t_dt_yc:<mrid>:TotW_DG）
	courtsDieselPowerPropTemp = "TotW_DG"
	// courtsDieselPropTemp TODO 下发属性名（云辅控点表）
	courtsDieselPropTemp = "TotW_Set_Diesel"
	// courtsDieselDisplayName 中文展示名
	courtsDieselDisplayName = "油机"
)

/**
油机与其它三类资源的差异（决定了下发口径必须单独处理）：

 1. 油机是发电装置，功率区间恒为 [0, 额定]：能增发也能降出力，但不能像储能那样"当负荷吸收"，
    因此下限恒为 -当前出力（降出力到 0 即停机），永不为更负的值；
 2. 下发属性 TotW_Set_Diesel 语义是"设定功率"（绝对值），不是调节增量，
    若把负的调节量当作设定值下发，设备会收到非法的负功率目标；
 3. 油机没有"黏性限功率"这类跨轮次状态：本轮不调节就保持当前出力即可，
    绝不能自动"恢复满出力"（那会凭空增加发电成本与并网风险），故 BuildRestoreCommand 恒返回 nil。
*/

// dieselCourtsDispatchStrategy 油机下发策略
type dieselCourtsDispatchStrategy struct{}

// ControlAreaType 可控区域类型：DieselGenerator
func (dieselCourtsDispatchStrategy) ControlAreaType() string {
	return courtsAreaDiesel
}

// PropertyName 油机控制属性名
func (dieselCourtsDispatchStrategy) PropertyName() string {
	return courtsDieselPropTemp
}

// BuildCommand 构建油机SCU聚合下发指令
// 下发值为绝对设定功率 = 当前出力 + 调节量，并钳位到 [0, 额定容量]
// 说明：储能走 buildCourtsAreaCommand 直接下发调节量，但储能属性语义在 SCU 侧已按增量核对过；
// 油机属性为"设定功率"，下发负增量会得到非法负目标，故单独换算绝对值。
func (dieselCourtsDispatchStrategy) BuildCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, target float32) (*courtsControlCommand, error) {

	// 先按可调范围钳位调节量，再换算绝对设定功率
	delta := clampCourtsTarget(target, output.UpValue, output.DownValue)
	absolute := courtsDieselAbsoluteTarget(output.BaseValue, delta, output.RatedValue)

	courtsScuId, err := s.yfkAdapter.QueryCourtsScuId(ctx, output.ControlAreaID)
	if err != nil {
		log.Printf("查询台区SCU ID失败: %v, courtsId=%s", err, output.ControlAreaID)
		return nil, err
	}
	if courtsScuId == "" {
		log.Printf("未找到台区对应的SCU设备, courtsId=%s", output.ControlAreaID)
		return nil, nil
	}

	log.Printf("油机SCU下发换算: courtsId=%s, current=%.2fkW, delta=%.2fkW, set=%.2fkW, rated=%.2fkW",
		output.AreaID, output.BaseValue, delta, absolute, output.RatedValue)

	return &courtsControlCommand{
		controlId:       courtsScuId,
		controlName:     output.ControlAreaName,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: courtsAreaDiesel,
		propertyName:    courtsDieselPropTemp,
		value:           fmt.Sprintf("%.2f", absolute),
		// planValue 记调节量（与储能/充电桩口径一致），targetPower 记绝对设定功率（偏差计算用）
		planValue:   delta,
		realValue:   output.BaseValue,
		targetPower: absolute,
	}, nil
}

// BuildDeviceCommand 构建油机设备级下发指令（直接下发绝对设定功率）
func (dieselCourtsDispatchStrategy) BuildDeviceCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput, device *courtsDeviceTarget) (*courtsControlCommand, error) {

	// 无上调能力时不做增发（与储能一致，避免把设备推到额定之外）
	if device.AllocValue > 0 && device.UpValue <= 0 {
		return nil, nil
	}

	cmd := buildCourtsDefaultDeviceCommand(output, device,
		courtsDevicePropertyName(courtsAreaDiesel, courtsDieselPropTemp))
	if cmd == nil {
		return nil, nil
	}

	// 防御：设定功率不能为负、不能超过额定（台账额定缺失时只保护下界）
	absolute := courtsDieselAbsoluteTarget(device.CurrentPower, device.AllocValue, device.RatedPower)
	if !isZero(absolute-cmd.targetPower, 2) {
		log.Printf("油机设备下发钳位: courtsId=%s, deviceId=%s, 原设定=%.2fkW, 钳位后=%.2fkW",
			output.AreaID, device.DeviceID, cmd.targetPower, absolute)
		cmd.value = fmt.Sprintf("%.2f", absolute)
		cmd.targetPower = absolute
	}
	return cmd, nil
}

// BuildRestoreCommand 油机无需恢复：本轮不调节即保持当前出力
// 必要性：自动恢复满出力会凭空增加发电成本，且可能造成并网功率越限
func (dieselCourtsDispatchStrategy) BuildRestoreCommand(ctx context.Context, s *courtsBalanceService,
	output *api.BalanceOutput) ([]*courtsControlCommand, error) {
	return nil, nil
}

// courtsDieselAbsoluteTarget 计算油机绝对设定功率并钳位到 [0, 额定]
// current 当前出力，delta 调节量（正=增发），rated 额定容量（<=0 表示台账缺失）
func courtsDieselAbsoluteTarget(current, delta, rated float32) float32 {
	absolute := roundCourtsValue(current + delta)
	if absolute < 0 {
		absolute = 0
	}
	if rated > 0 && absolute > rated {
		absolute = rated
	}
	return absolute
}

func init() {
	registerCourtsDispatchStrategy(dieselCourtsDispatchStrategy{})
}
