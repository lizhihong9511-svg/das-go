package service

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

/**
手动下发（直接控制设备本体）。

与自动平衡的差异：
 1. 目标值来源不同：自动平衡由算法分配出"调节量"，手动下发由用户在界面上为每台设备指定"目标有功功率"；
 2. 粒度不同：手动下发始终逐台设备下发，不受台区下发模式（SCU/DEVICE）影响；
 3. 复用点：属性名、限功率百分比折算、钳位口径、控制日志、回执超时、管理器聚合全部复用生产链路，
    避免手动/自动两套语义各自演化。

语义约定（重要）：
	入参 ctlActivePower 是"目标有功功率绝对值(kW)"，内部换算为调节量 = 目标值 - 当前值后交给各类型策略，
	再由策略决定最终下发值（储能/充电桩为调节量，光伏为限功率百分比）。
*/

// 手动下发结果状态
const (
	manualStatusRun  = "RUN"  // 已下发，等待回执
	manualStatusFail = "FAIL" // 下发失败
	manualStatusSkip = "SKIP" // 未下发
)

// manualSendConcurrency 手动下发并发度：数采参数接口单条只支持一台设备，
// 多设备只能逐台发；用有界并发把"逐台"从串行等待变成并行等待，避免设备多时接口拖到超时。
const manualSendConcurrency = 8

// manualAreaTypeAlias 可控区域类型别名：兼容前端传 Java 枚举名
var manualAreaTypeAlias = map[string]string{
	"STORAGE":       courtsAreaStorage,
	"ENERGYSTORAGE": courtsAreaStorage,
	"PHOTOVOLTAIC":  courtsAreaPV,
	"SOLARPOWER":    courtsAreaPV,
	"CHARGING":      courtsAreaCharging,
	"CHARGINGGUN":   courtsAreaCharging,
}

// manualControlAreaOrder 手动下发设备清单的类型展示顺序
var manualControlAreaOrder = []string{courtsAreaStorage, courtsAreaPV, courtsAreaCharging}

// ListManualControlDevices 查询台区可手动下发的设备清单（储能/光伏/充电桩）
// 方法作用：一次性把三类可控设备的当前功率、额定容量、可调上下限返回给前端，作为手动下发界面的初值与输入边界
// 必要性：手动下发面向设备本体，必须给出每台设备的分类型信息，前端才能按类型限制可填范围
func (s *courtsBalanceService) ListManualControlDevices(ctx context.Context, areaId string) ([]*api.ControlAreaVo, error) {
	if areaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	result := make([]*api.ControlAreaVo, 0, 16)
	for _, controlAreaType := range manualControlAreaOrder {
		devices, err := s.loadCourtsDevices(ctx, areaId, controlAreaType)
		if err != nil {
			// 单一类型查询失败不影响其他类型展示
			log.Printf("手动下发：查询设备清单失败: areaId=%s, type=%s, err=%v", areaId, controlAreaType, err)
			continue
		}
		for _, device := range devices {
			curPower := roundCourtsValue(device.CurrentPower)
			rated := roundCourtsValue(device.RatedPower)
			up := roundCourtsValue(device.UpValue)
			down := roundCourtsValue(device.DownValue)
			result = append(result, &api.ControlAreaVo{
				ID:              device.DeviceID,
				Mrid:            device.DeviceID,
				Name:            device.DeviceName,
				AreaId:          areaId,
				MessageId:       areaId,
				EquipmentType:   courtsEquipmentTypeCode(controlAreaType),
				ControlAreaType: controlAreaType,
				ControlAreaName: getXnyTypeDescription(controlAreaType),
				CurActivePower:  &curPower,
				RatedPower:      &rated,
				UpValue:         &up,
				DownValue:       &down,
			})
		}
	}
	return result, nil
}

// SendManualControl 手动下发控制值：逐台直接控制设备本体
// 方法作用：按设备类型选择下发策略构建指令 -> 逐台下发 -> 落控制日志 -> 注册回执超时 -> 回执聚合闭环
// 必要性：模拟试算的结论需要人工确认后才能落到设备，且必须留下可查询的控制记录
func (s *courtsBalanceService) SendManualControl(ctx context.Context, req *api.ManualControlReqVo,
	token string) (*api.ManualControlResultVo, error) {

	if req == nil || req.AreaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("下发设备列表不能为空")
	}

	areaName := req.AreaName
	if areaName == "" {
		areaName = req.AreaId
	}

	// 1、先构建全部指令：避免"无一条有效指令"时留下空的管理器记录
	sentToken := s.tokenId
	if sentToken == "" {
		sentToken = token
	}

	result := &api.ManualControlResultVo{
		Total: len(req.Items),
		Items: make([]*api.ManualControlItemVo, 0, len(req.Items)),
	}

	type plannedCmd struct {
		cmd        *courtsControlCommand
		device     *courtsDeviceTarget
		itemResult *api.ManualControlItemVo
	}
	planned := make([]*plannedCmd, 0, len(req.Items))

	for _, item := range req.Items {
		itemResult := newManualItemResult(item)
		result.Items = append(result.Items, itemResult)

		cmd, device, skipReason, err := s.buildManualCommand(ctx, req.AreaId, item)
		if err != nil {
			itemResult.Status = manualStatusFail
			itemResult.RspCode = api.RspCodeFailed
			itemResult.Message = err.Error()
			result.FailCount++
			continue
		}
		if cmd == nil {
			itemResult.Status = manualStatusSkip
			itemResult.RspCode = api.RspCodeSkipped
			itemResult.Message = skipReason
			result.SkippedCount++
			continue
		}
		// 回填实际参与计算/下发的设备信息，便于前端与日志对齐
		itemResult.CurActivePower = device.CurrentPower
		itemResult.RatedPower = device.RatedPower
		itemResult.ControlAreaType = cmd.controlAreaType
		itemResult.DeviceTypeName = getXnyTypeDescription(cmd.controlAreaType)
		itemResult.PlanValue = cmd.planValue
		itemResult.PropertyName = cmd.propertyName
		planned = append(planned, &plannedCmd{cmd: cmd, device: device, itemResult: itemResult})
	}

	if len(planned) == 0 {
		// 全部跳过/失败：不创建管理器，直接返回逐台原因
		return result, nil
	}

	// 2、台区手动下发开关：手动下发同样是真实控制设备，需独立的开关把关（与自动下发 autoSendYk 解耦，
	// 这样只做人工确认下发时可以不开自动下发，避免自动流程误动现场）
	if !GetManualSendYk() {
		return nil, fmt.Errorf("台区手动下发功能未启用（manualSendYk=false），已拒绝手动下发")
	}

	// 3、为本次手动下发创建管理器：控制日志、回执超时、聚合闭环都以此为粒度
	now := time.Now()
	manager := s.genCourtsBalanceManager(req.AreaId, now, enums.BalanceStatusNoBalanceHandling, enums.DataTypeMock)
	manager.ManagerProcessStatus = enums.ManagerStatusInProgress
	if err := s.balanceManagerRepo.SaveBalanceManager(ctx, manager); err != nil {
		return nil, fmt.Errorf("保存控制管理器失败: %w", err)
	}
	result.ControlManageId = manager.ID

	// 4、多设备循环下发：数采参数接口一条消息只带一个 deviceId，只能逐台下发。
	// 这里用有界并发收敛总耗时，且只并发 HTTP 发送；落库、超时注册、光伏状态同步仍串行，
	// 避免并发写库与状态累加错乱。结果按下发顺序回填，语义与串行完全一致。
	type sendOutcome struct {
		logId      string
		controlLog *api.BalanceControlLog
		err        error
	}
	outcomes := make([]*sendOutcome, len(planned))
	for i, pending := range planned {
		// 预先生成控制记录ID：作为execId参与回执，超时检测按 logID+controlID 读取Redis结果
		logId := utils.GenerateUUID()
		controlLog := s.genManualControlLog(req.AreaId, areaName, manager, pending.cmd, enums.ControlStatusRun)
		controlLog.ID = logId
		outcomes[i] = &sendOutcome{logId: logId, controlLog: controlLog}
	}

	sem := make(chan struct{}, manualSendConcurrency)
	var wg sync.WaitGroup
	for i := range planned {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			pending := planned[index]
			outcomes[index].err = s.yfkAdapter.SendSetParamCmd(
				context.Background(),
				pending.cmd.controlId,    // controlId: 目标设备ID（设备本体mrid）
				"@@DISPATCH@@",           //
				sentToken,                // tokenId: 租户ID
				pending.cmd.propertyName, // propertyName: 策略提供的属性名
				pending.cmd.value,        // value: 目标值字符串（策略已格式化）
				1,                        // execType: 执行类型
				outcomes[index].logId,    // execId: 控制记录ID（回执对齐）
			)
		}(i)
	}
	wg.Wait()

	// 5、按下发顺序回填结果并落控制记录
	pvCmds := make([]*courtsControlCommand, 0, len(planned))
	pvSentCount := 0
	pvOutput := &api.BalanceOutput{AreaID: req.AreaId, ControlAreaType: courtsAreaPV}

	for i, pending := range planned {
		outcome := outcomes[i]
		controlLog := outcome.controlLog
		logId := outcome.logId

		if outcome.err != nil {
			log.Printf("手动下发控制指令失败: %v, controlId=%s, property=%s, value=%s",
				outcome.err, pending.cmd.controlId, pending.cmd.propertyName, pending.cmd.value)
			// 下发失败不会再有回执：日志置失败，不注册超时
			controlLog.ControlStatus = enums.ControlStatusFail
			controlLog.Reason = fmt.Sprintf("手动下发控制指令失败: %v", outcome.err)
			if saveErr := s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, []*api.BalanceControlLog{controlLog}); saveErr != nil {
				log.Printf("保存手动下发控制记录失败: %v, logId=%s", saveErr, controlLog.ID)
			}
			pending.itemResult.Status = manualStatusFail
			pending.itemResult.RspCode = api.RspCodeFailed
			pending.itemResult.Message = fmt.Sprintf("下发失败: %v", outcome.err)
			result.FailCount++
			continue
		}

		controlLog.HasSendYkCmd = true
		if saveErr := s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, []*api.BalanceControlLog{controlLog}); saveErr != nil {
			// 保存失败不影响下发结果，只记录日志排查
			log.Printf("保存手动下发控制记录失败: %v, logId=%s", saveErr, controlLog.ID)
		}
		log.Printf("手动下发成功: logId=%s, areaId=%s, controlId=%s, type=%s, property=%s, value=%s, managerId=%s",
			controlLog.ID, req.AreaId, pending.cmd.controlId, pending.cmd.controlAreaType,
			pending.cmd.propertyName, pending.cmd.value, manager.ID)

		pending.itemResult.Status = manualStatusRun
		pending.itemResult.RspCode = api.RspCodeSuccess
		pending.itemResult.Message = "已下发，等待设备回执"
		result.SuccessCount++

		// 注册回执超时检测：超时后置 TIME_OUT 并按管理器聚合
		s.scheduleCourtsTimeoutCheck(logId)

		// 注册遥测采样：以"指令发送成功"为起点，与回执状态解耦，
		// 这样回执超时/失败的设备也能采到实际出力，不会出现"有下发无响应"
		sendTime := now
		if controlLog.SendTime != nil {
			sendTime = *controlLog.SendTime
		}
		s.scheduleCourtsPowerSample(&courtsPowerSampleTarget{
			ManagerID:       manager.ID,
			LogID:           logId,
			ControlID:       pending.cmd.controlId,
			ControlAreaType: pending.cmd.controlAreaType,
			SendTime:        sendTime,
		})

		// 光伏限功率是跨轮次黏性状态，手动下发同样需要登记，否则自动流程无法恢复满出力
		if pending.cmd.controlAreaType == courtsAreaPV {
			pvCmds = append(pvCmds, pending.cmd)
			pvSentCount++
			pvOutput.BaseValue += pending.device.CurrentPower
			pvOutput.RatedValue += pending.device.RatedPower
		}
	}

	// 6、同步光伏限功率状态
	syncCourtsPvLimitState(ctx, s, req.AreaId, pvOutput, manager.ID, areaName, pvCmds, pvSentCount)

	// 7、全部下发失败时直接闭环管理器，不再等待不可能到来的回执
	if result.SuccessCount == 0 {
		manager.ManagerProcessStatus = enums.ManagerStatusFailed
		manager.UpdateTime = time.Now()
		if err := s.balanceManagerRepo.UpdateBalanceManager(ctx, manager); err != nil {
			log.Printf("手动下发：全部失败闭环管理器失败: %v, managerId=%s", err, manager.ID)
		}
		// 该路径不经过回执聚合，需主动推送终态，否则前端一直显示下发中
		logs, _ := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{manager.ID})
		s.sendCourtsControlMessage(ctx, manager, logs, "手动下发全部失败")
	}

	return result, nil
}

// newManualItemResult 初始化单台设备的下发结果（回填入参信息，便于前端逐条对齐）
func newManualItemResult(item *api.ControlAreaVo) *api.ManualControlItemVo {
	res := &api.ManualControlItemVo{Status: manualStatusSkip, RspCode: api.RspCodeSkipped}
	if item == nil {
		return res
	}
	res.ControlId = item.Mrid
	if res.ControlId == "" {
		res.ControlId = item.ID
	}
	res.ControlName = item.Name
	res.ControlAreaType = item.ControlAreaType
	res.DeviceTypeName = getXnyTypeDescription(item.ControlAreaType)
	if item.CurActivePower != nil {
		res.CurActivePower = *item.CurActivePower
	}
	if item.CtlActivePower != nil {
		res.TargetPower = *item.CtlActivePower
	}
	if item.RatedPower != nil {
		res.RatedPower = *item.RatedPower
	}
	return res
}

// buildManualCommand 构建单台设备的手动下发指令
// 返回 (nil, nil, skipReason, nil) 表示该设备无需下发；(nil, nil, "", err) 表示构建失败
func (s *courtsBalanceService) buildManualCommand(ctx context.Context, areaId string,
	item *api.ControlAreaVo) (*courtsControlCommand, *courtsDeviceTarget, string, error) {

	if item == nil {
		return nil, nil, "设备信息为空", nil
	}

	deviceId := item.Mrid
	if deviceId == "" {
		deviceId = item.ID
	}
	if deviceId == "" {
		return nil, nil, "", fmt.Errorf("设备ID不能为空")
	}

	controlAreaType, err := resolveManualControlAreaType(item)
	if err != nil {
		return nil, nil, "", err
	}
	strategy := getCourtsDispatchStrategy(controlAreaType)
	if strategy == nil {
		return nil, nil, "", fmt.Errorf("设备类型[%s]未注册下发策略", controlAreaType)
	}

	if item.CtlActivePower == nil {
		return nil, nil, "", fmt.Errorf("设备[%s]缺少有功控制值(ctlActivePower)", deviceId)
	}
	targetPower := *item.CtlActivePower

	// 当前功率与额定容量：入参优先 -> Redis实时功率 -> 台账实时值
	current, rated := s.loadManualDevicePower(ctx, deviceId, controlAreaType, item)

	up, down := courtsDeviceCapability(controlAreaType, current, rated)
	// 入参是绝对目标功率，钳位区间为 [当前值+可下调量, 当前值+可上调量]
	target := clampManualTarget(targetPower, current+down, current+up)
	alloc := roundCourtsValue(target - current)
	if isZero(alloc, 2) {
		return nil, nil, fmt.Sprintf("目标值与当前值一致(%.2fkW)，无需下发", current), nil
	}

	device := &courtsDeviceTarget{
		DeviceID:     deviceId,
		DeviceName:   item.Name,
		CurrentPower: current,
		RatedPower:   rated,
		UpValue:      roundCourtsValue(up),
		DownValue:    roundCourtsValue(down),
		AllocValue:   alloc,
	}

	output := &api.BalanceOutput{
		AreaID:          areaId,
		ControlAreaID:   areaId,
		ControlAreaType: controlAreaType,
		ControlAreaName: getXnyTypeDescription(controlAreaType),
		RealValue:       current,
		BaseValue:       current,
		RatedValue:      rated,
		TargetValue:     alloc,
	}

	cmd, err := strategy.BuildDeviceCommand(ctx, s, output, device)
	if err != nil {
		return nil, nil, "", fmt.Errorf("构建设备[%s]下发指令失败: %w", deviceId, err)
	}
	if cmd == nil {
		return nil, nil, fmt.Sprintf("设备[%s]不支持该方向调节或可调容量不足(目标%.2fkW, 当前%.2fkW)",
			deviceId, target, current), nil
	}

	// 记录绝对目标功率：planValue 对储能/充电桩是调节量、对光伏是限功率百分比，
	// 只有绝对目标值才能与采样到的实测功率直接比较，调控偏差才对所有类型统一成立
	cmd.targetPower = roundCourtsValue(target)

	log.Printf("手动下发指令构建: areaId=%s, type=%s, deviceId=%s, current=%.2f, rated=%.2f, target=%.2f, alloc=%.2f, property=%s, value=%s",
		areaId, controlAreaType, deviceId, current, rated, target, alloc, cmd.propertyName, cmd.value)
	return cmd, device, "", nil
}

// loadManualDevicePower 读取设备当前功率与额定容量
// 优先级：前端入参 -> Redis 实时功率 -> 云辅控台账实时值
func (s *courtsBalanceService) loadManualDevicePower(ctx context.Context, deviceId, controlAreaType string,
	item *api.ControlAreaVo) (float32, float32) {

	current := float32(0)
	hasCurrent := false
	rated := float32(0)

	if item != nil {
		if item.CurActivePower != nil {
			current = *item.CurActivePower
			hasCurrent = true
		}
		if item.RatedPower != nil && *item.RatedPower > 0 {
			rated = *item.RatedPower
		}
	}

	if !hasCurrent {
		if power, ok := queryCourtsDevicePower(deviceId, controlAreaType); ok {
			current = power
			hasCurrent = true
		}
	}

	if rated <= 0 || !hasCurrent {
		if info, err := s.yfkAdapter.GetDeviceById(ctx, s.tokenId, deviceId); err == nil && info != nil {
			if rated <= 0 && info.RatedPower != nil && *info.RatedPower > 0 {
				rated = *info.RatedPower
			}
			if !hasCurrent && info.ActivePower != nil {
				current = *info.ActivePower
				hasCurrent = true
			}
		}
	}

	if !hasCurrent {
		log.Printf("手动下发：设备实时功率缺失，按0处理: deviceId=%s, type=%s", deviceId, controlAreaType)
	}
	return roundCourtsValue(current), roundCourtsValue(rated)
}

// genManualControlLog 生成手动下发的控制记录
// 与自动下发的差异：AutoSendValue 保持0、ManualSendValue 记录人工下发值，便于区分人工/自动操作
func (s *courtsBalanceService) genManualControlLog(courtsId, areaName string, manager *api.BalanceManager,
	cmd *courtsControlCommand, status enums.ControlStatusEnum) *api.BalanceControlLog {

	now := time.Now()
	return &api.BalanceControlLog{
		ID:              utils.GenerateUUID(),
		AreaID:          courtsId,
		AreaName:        areaName,
		FeederID:        courtsId,
		ControlManageID: manager.ID,
		ControlID:       cmd.controlId,
		ControlName:     cmd.controlName,
		BalanceType:     "COURTS",
		ControlStatus:   status,
		ControlType:     enums.AssessActive,
		ControlAreaType: cmd.controlAreaType,
		RealValue:       cmd.realValue,
		PlanValue:       cmd.planValue,
		TargetPower:     cmd.targetPower,
		ManualSendValue: cmd.planValue,
		SendTime:        &now,
		HasSendYkCmd:    status == enums.ControlStatusRun,
		Reason:          fmt.Sprintf("手动下发(直接控制设备)：%s", getXnyTypeDescription(cmd.controlAreaType)),
	}
}

// resolveManualControlAreaType 解析设备所属可控区域类型
// 兼容三种入参形态：controlAreaType 业务名、controlAreaType Java枚举名、equipmentType 设备类型编码
func resolveManualControlAreaType(item *api.ControlAreaVo) (string, error) {
	if item == nil {
		return "", fmt.Errorf("设备信息为空")
	}

	areaType := strings.TrimSpace(item.ControlAreaType)
	if areaType != "" {
		if _, ok := courtsEquipmentTypeLabel[areaType]; ok {
			return areaType, nil
		}
		if alias, ok := manualAreaTypeAlias[strings.ToUpper(areaType)]; ok {
			return alias, nil
		}
	}

	if item.EquipmentType > 0 {
		code := strconv.Itoa(item.EquipmentType)
		for t, label := range courtsEquipmentTypeLabel {
			if label == code {
				return t, nil
			}
		}
	}
	return "", fmt.Errorf("不支持的设备类型: controlAreaType=%s, equipmentType=%d",
		item.ControlAreaType, item.EquipmentType)
}

// clampManualTarget 将绝对目标功率钳位到 [min, max] 区间并保留两位小数
func clampManualTarget(target, min, max float32) float32 {
	if max < min {
		min, max = max, min
	}
	if target < min {
		return roundCourtsValue(min)
	}
	if target > max {
		return roundCourtsValue(max)
	}
	return roundCourtsValue(target)
}

// courtsEquipmentTypeCode 可控区域类型 -> 云辅控台账设备类型编码
func courtsEquipmentTypeCode(controlAreaType string) int {
	label, ok := courtsEquipmentTypeLabel[controlAreaType]
	if !ok {
		return 0
	}
	code, err := strconv.Atoi(label)
	if err != nil {
		return 0
	}
	return code
}
