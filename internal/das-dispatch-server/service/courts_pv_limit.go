package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

// 光伏限功率（百分比控制）配置
// 必要性：现场光伏逆变器/云辅控只能下发"占额定容量的限功率百分比"，不能直接下发功率值；
// 且不同现场点表属性名可能不同，便于现场调整而不改代码。
var (
	// courtsPvPercentProp 光伏限功率百分比下发属性名
	courtsPvPercentProp = courtsPVProp
	// courtsPvRestorePercent 恢复限功率时下发的百分比（100 表示不限功率、满出力）
	courtsPvRestorePercent = float32(100)
	// courtsPvLimitMaxMinutes 限功率最长保持分钟数（超时兜底强制恢复，0 表示不启用兜底）
	courtsPvLimitMaxMinutes = 30
	// courtsPvRestoreRetryMinutes 恢复下发重试节流分钟数
	courtsPvRestoreRetryMinutes = 3
)

// SetCourtsPvPercentProp 设置光伏限功率百分比下发属性名
func SetCourtsPvPercentProp(prop string) {
	if prop != "" {
		courtsPvPercentProp = prop
	}
}

// SetCourtsPvRestorePercent 设置光伏恢复限功率时下发的百分比
func SetCourtsPvRestorePercent(percent float32) {
	if percent > 0 && percent <= 100 {
		courtsPvRestorePercent = percent
	}
}

// SetCourtsPvLimitMaxMinutes 设置光伏限功率最长保持分钟数（超时兜底恢复）
func SetCourtsPvLimitMaxMinutes(minutes int) {
	if minutes >= 0 {
		courtsPvLimitMaxMinutes = minutes
	}
}

// courtsPvLimitPercent 将光伏功率下调目标换算为"占额定容量"的限功率百分比
// 方法作用：current 当前发电功率(kW)、rated 额定容量(kW)、delta 本轮调节量(kW，负值为降出力)
// 返回：(目标有功功率绝对值kW, 百分比, 是否可下发)
// 必要性：光伏只能按百分比限功率，内部计算仍统一用 kW，仅在最终下发时换算，避免百分比渗透到分配算法
// 说明：
//  1. 调节量非负（上调）时不可下发：光伏物理上无法增大出力；
//  2. 分母优先取额定容量；台账缺失时退化为"当前发电功率"，即降出力比例语义；
//  3. 结果钳位在 [0,100]，100 表示不限功率。
//  4. 同时返回目标功率绝对值：方案值对光伏是百分比、对储能/充电桩是调节量，口径不统一，
//     只有把绝对目标功率一并落到控制记录，遥测采回来的实测功率才能直接与之比较算偏差
func courtsPvLimitPercent(current, rated, delta float32) (float32, float32, bool) {
	if delta >= 0 || isZero(delta, 2) {
		return 0, 0, false
	}
	if current < 0 {
		current = 0
	}

	target := current + delta
	if target < 0 {
		target = 0
	}

	denominator := rated
	if denominator <= 0 {
		denominator = current
		if denominator <= 0 {
			return 0, 0, false
		}
		log.Printf("光伏限功率：额定容量缺失，按当前发电功率折算百分比: current=%.2f, target=%.2f", current, target)
	}

	percent := target / denominator * 100
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		log.Printf("光伏限功率：换算百分比超过100，按100处理: current=%.2f, rated=%.2f, target=%.2f, percent=%.2f",
			current, rated, target, percent)
		percent = 100
	}
	percent = float32(math.Round(float64(percent)*100) / 100)

	// 目标功率按"最终下发的百分比"反算：percent 经过两位小数与上限钳位后，
	// 直接用钳位前的 target 会与设备实际执行的目标出现偏差，反算才能保证两者严格自洽
	targetPower := float32(math.Round(float64(denominator*percent/100)*100) / 100)
	return targetPower, percent, true
}

// newCourtsPvDeviceCommand 构建设备级光伏限功率指令（按单台设备额定容量换算百分比）
// targetPower 为目标有功功率绝对值(kW)，仅用于遥测采样后计算调控偏差；恢复满出力时无确定目标，传 0
func newCourtsPvDeviceCommand(output *api.BalanceOutput, device *courtsDeviceTarget,
	targetPower, percent float32) *courtsControlCommand {

	name := device.DeviceName
	if name == "" {
		name = output.ControlAreaName
	}
	return &courtsControlCommand{
		controlId:       device.DeviceID,
		controlName:     name,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: courtsAreaPV,
		propertyName:    courtsDevicePropertyName(courtsAreaPV, courtsPvPercentProp),
		value:           fmt.Sprintf("%.2f", percent),
		planValue:       percent,
		realValue:       device.CurrentPower,
		targetPower:     targetPower,
		percent:         percent,
	}
}

// buildCourtsPvRestoreCommands 构建光伏恢复满出力指令
// 方法作用：SCU 模式下一台SCU一条；设备级模式下逐台光伏设备下发
func (s *courtsBalanceService) buildCourtsPvRestoreCommands(ctx context.Context, output *api.BalanceOutput) ([]*courtsControlCommand, error) {
	if GetCourtsDispatchMode() != CourtsDispatchModeDevice {
		cmd, err := s.buildCourtsPvRestoreScuCommand(ctx, output)
		if err != nil || cmd == nil {
			return nil, err
		}
		return []*courtsControlCommand{cmd}, nil
	}

	devices, err := s.loadCourtsDevices(ctx, output.AreaID, courtsAreaPV)
	if err != nil || len(devices) == 0 {
		// 设备清单不可用时回退SCU聚合下发，保证恢复动作能发出
		log.Printf("光伏恢复：查询台区光伏设备失败或为空，回退SCU聚合下发: courtsId=%s, err=%v", output.AreaID, err)
		cmd, buildErr := s.buildCourtsPvRestoreScuCommand(ctx, output)
		if buildErr != nil || cmd == nil {
			return nil, buildErr
		}
		return []*courtsControlCommand{cmd}, nil
	}

	cmds := make([]*courtsControlCommand, 0, len(devices))
	for _, device := range devices {
		// 恢复满出力没有确定的功率目标（实际出力受光照制约），targetPower 置 0 不参与偏差计算
		cmds = append(cmds, newCourtsPvDeviceCommand(output, device, 0, courtsPvRestorePercent))
	}
	return cmds, nil
}

// buildCourtsPvRestoreScuCommand 构建SCU聚合的光伏恢复满出力指令
func (s *courtsBalanceService) buildCourtsPvRestoreScuCommand(ctx context.Context, output *api.BalanceOutput) (*courtsControlCommand, error) {
	courtsScuId, err := s.yfkAdapter.QueryCourtsScuId(ctx, output.ControlAreaID)
	if err != nil {
		log.Printf("光伏恢复：查询台区SCU ID失败: %v, courtsId=%s", err, output.ControlAreaID)
		return nil, err
	}
	if courtsScuId == "" {
		log.Printf("光伏恢复：未找到台区对应的SCU设备, courtsId=%s", output.ControlAreaID)
		return nil, nil
	}
	return &courtsControlCommand{
		controlId:       courtsScuId,
		controlName:     output.ControlAreaName,
		controlAreaID:   output.ControlAreaID,
		controlAreaType: courtsAreaPV,
		propertyName:    courtsPvPercentProp,
		value:           fmt.Sprintf("%.2f", courtsPvRestorePercent),
		planValue:       courtsPvRestorePercent,
		realValue:       output.BaseValue,
		percent:         courtsPvRestorePercent,
	}, nil
}

// isCourtsPvLimited 判断台区光伏当前是否处于限功率状态
func (s *courtsBalanceService) isCourtsPvLimited(ctx context.Context, courtsId string) bool {
	if s.courtsPvLimitRepo == nil || courtsId == "" {
		return false
	}
	state, err := s.courtsPvLimitRepo.GetByCourtsID(ctx, courtsId)
	if err != nil {
		log.Printf("查询光伏限功率状态失败: %v, courtsId=%s", err, courtsId)
		return false
	}
	return state != nil && state.Limited
}

// syncCourtsPvLimitState 根据本轮下发结果同步光伏限功率状态
// 方法作用：本轮下发了限功率百分比（<恢复值）则登记限功率；下发了恢复指令则注销
// 必要性：光伏限功率是跨轮次黏性状态，必须记录才能在被控设备侧恢复
func syncCourtsPvLimitState(ctx context.Context, s *courtsBalanceService, courtsId string, pvOutput *api.BalanceOutput,
	managerId, areaName string, cmds []*courtsControlCommand, sentCount int) {

	if s.courtsPvLimitRepo == nil || courtsId == "" || sentCount == 0 {
		return
	}

	// 取本轮光伏指令中最严格的百分比（设备级模式下多台设备取最小值）
	percent := float32(-1)
	for _, cmd := range cmds {
		if cmd == nil || cmd.controlAreaType != courtsAreaPV {
			continue
		}
		if percent < 0 || cmd.percent < percent {
			percent = cmd.percent
		}
	}
	if percent < 0 {
		return
	}

	if percent < courtsPvRestorePercent {
		rated := float32(0)
		current := float32(0)
		if pvOutput != nil {
			rated = pvOutput.RatedValue
			current = pvOutput.BaseValue
		}
		s.markCourtsPvLimited(ctx, courtsId, areaName, managerId, percent, rated, current)
		return
	}
	s.clearCourtsPvLimited(ctx, courtsId, "本轮已下发恢复满出力指令", managerId)
}

// markCourtsPvLimited 登记光伏限功率状态
func (s *courtsBalanceService) markCourtsPvLimited(ctx context.Context, courtsId, areaName, managerId string,
	percent, rated, current float32) {

	state, err := s.courtsPvLimitRepo.GetByCourtsID(ctx, courtsId)
	if err != nil {
		log.Printf("查询光伏限功率状态失败: %v, courtsId=%s", err, courtsId)
		return
	}

	now := time.Now()
	if state == nil {
		state = &api.CourtsPvLimit{
			ID:         utils.GenerateUUID(),
			CourtsID:   courtsId,
			CreateTime: now,
		}
	}
	if !state.Limited || state.LimitTime == nil {
		state.LimitTime = &now
	}
	state.AreaName = areaName
	state.Limited = true
	state.Percent = percent
	state.RatedPower = rated
	state.LimitPower = rated * percent / 100
	state.ControlManageID = managerId
	state.Reason = "光伏限功率调节"
	state.UpdateTime = now

	if err := s.courtsPvLimitRepo.Save(ctx, state); err != nil {
		log.Printf("保存光伏限功率状态失败: %v, courtsId=%s", err, courtsId)
		return
	}
	log.Printf("光伏进入限功率状态: courtsId=%s, percent=%.2f, limitPower=%.2fkW, managerId=%s",
		courtsId, percent, state.LimitPower, managerId)
}

// clearCourtsPvLimited 注销光伏限功率状态
func (s *courtsBalanceService) clearCourtsPvLimited(ctx context.Context, courtsId, reason, managerId string) {
	state, err := s.courtsPvLimitRepo.GetByCourtsID(ctx, courtsId)
	if err != nil || state == nil || !state.Limited {
		return
	}
	now := time.Now()
	state.Limited = false
	state.Percent = courtsPvRestorePercent
	state.RestoreTime = &now
	state.Reason = reason
	state.UpdateTime = now
	if managerId != "" {
		state.ControlManageID = managerId
	}
	if err := s.courtsPvLimitRepo.Save(ctx, state); err != nil {
		log.Printf("更新光伏限功率状态失败: %v, courtsId=%s", err, courtsId)
		return
	}
	log.Printf("光伏限功率状态已注销: courtsId=%s, reason=%s", courtsId, reason)
}

// restoreCourtsPvLimit 恢复光伏满出力（隶属性状态机的核心动作）
// 方法作用：读状态 -> 构建恢复指令 -> 复用下发通道（管理器+控制日志+回执闭环）-> 注销状态
// 返回：是否成功下发恢复指令
func (s *courtsBalanceService) restoreCourtsPvLimit(ctx context.Context, courtsId, reason string) bool {
	if s.courtsPvLimitRepo == nil || courtsId == "" {
		return false
	}

	state, err := s.courtsPvLimitRepo.GetByCourtsID(ctx, courtsId)
	if err != nil {
		log.Printf("恢复光伏限功率：查询状态失败: %v, courtsId=%s", err, courtsId)
		return false
	}
	if state == nil || !state.Limited {
		return false
	}

	// 重试节流：恢复指令下发后等待回执期间不重复下发
	now := time.Now()
	if state.LastRestoreTryTime != nil && now.Sub(*state.LastRestoreTryTime) < time.Duration(courtsPvRestoreRetryMinutes)*time.Minute {
		return false
	}

	output := &api.BalanceOutput{
		AreaID:          courtsId,
		ControlAreaID:   courtsAreaPV,
		ControlAreaType: courtsAreaPV,
		ControlAreaName: getXnyTypeDescription(courtsAreaPV),
	}
	cmds, err := s.buildCourtsPvRestoreCommands(ctx, output)
	if err != nil {
		log.Printf("恢复光伏限功率：构建恢复指令失败: %v, courtsId=%s", err, courtsId)
		return false
	}
	if len(cmds) == 0 {
		log.Printf("恢复光伏限功率：无可用恢复指令，保持限功率状态: courtsId=%s", courtsId)
		return false
	}

	// 记录恢复尝试时间（节流用），避免持续重试刷屏
	state.LastRestoreTryTime = &now
	state.UpdateTime = now
	if saveErr := s.courtsPvLimitRepo.Save(ctx, state); saveErr != nil {
		log.Printf("恢复光伏限功率：保存状态失败: %v, courtsId=%s", saveErr, courtsId)
	}

	balanceManager := s.genCourtsBalanceManager(courtsId, now, enums.BalanceStatusHasBalance, enums.DataTypeHistoryPointCount)
	if err := s.balanceManagerRepo.SaveBalanceManager(ctx, balanceManager); err != nil {
		log.Printf("恢复光伏限功率：保存管理器失败: %v, courtsId=%s", err, courtsId)
		return false
	}

	paramVo := &api.BalanceParamVo{AreaName: state.AreaName}
	sentCount := s.dispatchCourtsCommands(ctx, courtsId, paramVo, balanceManager, cmds)
	if sentCount == 0 {
		log.Printf("恢复光伏限功率：指令下发失败，保持限功率状态待重试: courtsId=%s, reason=%s", courtsId, reason)
		return false
	}

	// 下发成功即注销状态（回执失败由聚合逻辑回调再次恢复，避免死锁）
	s.clearCourtsPvLimited(ctx, courtsId, reason, balanceManager.ID)
	log.Printf("恢复光伏限功率：已下发恢复满出力指令: courtsId=%s, reason=%s, managerId=%s",
		courtsId, reason, balanceManager.ID)
	return true
}

// restoreCourtsPvLimitByManager 控制指令下发失败（回执FAIL/超时）后的恢复
// 方法作用：仅当失败的那一轮正是下发限功率的那一轮时才恢复，避免误恢复
func (s *courtsBalanceService) restoreCourtsPvLimitByManager(ctx context.Context, managerId string) {
	if s.courtsPvLimitRepo == nil || managerId == "" {
		return
	}
	// 需要通过状态里的管理器ID比对，这里遍历限功率记录成本较低（台区数量有限）
	list, err := s.courtsPvLimitRepo.ListLimited(ctx)
	if err != nil {
		log.Printf("恢复光伏限功率：查询限功率记录失败: %v, err=%v", managerId, err)
		return
	}
	for _, item := range list {
		if item.ControlManageID != managerId {
			continue
		}
		s.restoreCourtsPvLimit(ctx, item.CourtsID, "限功率指令执行失败恢复")
		return
	}
}

// restoreExpiredCourtsPvLimitAll 限功率超时兜底恢复
// 方法作用：扫描所有仍处于限功率状态的台区，超过最长保持时长则强制恢复满出力
// 必要性：防止光伏被长期压制在低出力（异常/无人干预场景），也是"限时限功率"的落地点
func (s *courtsBalanceService) restoreExpiredCourtsPvLimitAll(ctx context.Context) {
	if s.courtsPvLimitRepo == nil || courtsPvLimitMaxMinutes <= 0 {
		return
	}

	list, err := s.courtsPvLimitRepo.ListLimited(ctx)
	if err != nil {
		log.Printf("限功率超时兜底：查询限功率记录失败: %v", err)
		return
	}

	now := time.Now()
	for _, item := range list {
		if item.LimitTime == nil {
			continue
		}
		if now.Sub(*item.LimitTime) < time.Duration(courtsPvLimitMaxMinutes)*time.Minute {
			continue
		}
		log.Printf("限功率超时兜底：光伏限功率已持续超过%d分钟，强制恢复满出力: courtsId=%s, percent=%.2f",
			courtsPvLimitMaxMinutes, item.CourtsID, item.Percent)
		s.restoreCourtsPvLimit(ctx, item.CourtsID, fmt.Sprintf("限功率超时兜底恢复(%d分钟)", courtsPvLimitMaxMinutes))
	}
}
