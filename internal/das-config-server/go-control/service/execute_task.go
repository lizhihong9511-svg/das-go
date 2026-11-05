package service

import (
	"fmt"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"strings"
	"time"
)

// ExecuteTask 遥控执行任务
type ExecuteTask struct {
	CtrlTask
}

// NewExecuteTask 创建新的遥控执行任务
func NewExecuteTask() *ExecuteTask {
	task := &ExecuteTask{}
	task.SetRunStatus(model.YKTaskRunStatusNotstart)
	// 注入子类实现的扩展函数（Go 静态方法分派需要函数指针实现多态）
	task.doBeforeFunc = task.DoBefore
	task.doAfterFunc = task.DoAfter
	task.checkYkResultFunc = task.CheckYkResult
	return task
}

// Run 执行任务
func (et *ExecuteTask) Run() {
	if et.TaskInfo == nil {
		log.Println("TaskInfo is nil!")
		return
	}

	mrid := et.TaskInfo.YKData.MRID
	et.SetRunStatus(model.YKTaskRunStatusDoing)

	resultReason := model.NewYKResultReason()
	defer et.CleanupAfterTask(resultReason)

	operDesc := et.GetOperDesc()
	log.Printf("@@@@@开始执行【%s】任务@@@@@", operDesc)

	// 检查参数
	if !et.CheckParameters() {
		log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", et.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 从内存库读取遥控配置信息
	ykCfg, err := et.RedisUtil.GetTScadaYk(mrid)
	if err != nil {
		log.Printf("从内存库获取遥控配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取遥控配置信息失败！"
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	if ykCfg == nil {
		errMsg := operDesc + "失败！从内存库获取遥控配置信息失败！"
		log.Printf("%s 唯一标志（mrid）:%s, 任务信息=%+v", errMsg, mrid, et.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 检测该点是否为双遥控点
	ykCfg = et.CheckTwoYk(ykCfg, resultReason)
	if resultReason.YKResult != model.YKRspResultSuccess {
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 执行任务
	if !et.DoTask(ykCfg, resultReason) {
		log.Printf("执行任务失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, et.TaskInfo)
	}

	// 结果处理
	if et.GetRunStatus() == model.YKTaskRunStatusDoing { // 此句不能少,因为有可能任务定时器会改变该状态
		// 返回操作结果给界面
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.SetRunStatus(model.YKTaskRunStatusEnd)
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", et.TaskInfo)
	}

	// 除遥控预置外,全部业务执行完后,主动将监听队列中的与该点相关的所有任务都移除
	// 已由 defer 保证执行
}

// DoBefore 执行任务前的操作
func (et *ExecuteTask) DoBefore(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("ExecuteTask DoBefore: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)

	// 设置遥控前的遥测值
	et.setBeforeYcDtValue(resultReason)

	// 控0、控1允许操作条件校验
	if !et.OffOnAllowCheck(ykCfg, resultReason) {
		return
	}
}

// DoAfter 执行任务后的操作
func (et *ExecuteTask) DoAfter(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("ExecuteTask DoAfter: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)

	// 统计执行结果: 根据控制结果更新统计数据（控分、控合 成功次数、成功率）
	et.staticsResult(ykCfg, resultReason)
}

// CheckYkResult 检查遥控结果
func (et *ExecuteTask) CheckYkResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("ExecuteTask CheckYkResult: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)
	log.Println("检查遥控执行结果。。。")

	if et.TaskInfo == nil || et.TaskInfo.YKData.MRID == "" {
		log.Println("taskInfo.getYkData() is nil!")
		return
	}

	// 只有之前的遥控操作是成功的,才去判断关联点的状态值是否变位成功
	if resultReason.YKResult != model.YKRspResultSuccess {
		return
	}

	// 控制后实时值检查
	// 根据遥控配置表中：控后状态开关,检查关联遥信点的控后状态值
	if et.TaskInfo.YKData.CheckFlag == 1 { // 使用标志
		et.checkAfterDtValueCtrl(ykCfg, resultReason)
	}

	log.Println("检查遥控执行结果。。。完成！")
}

// setBeforeYcDtValue 设置遥控前的遥测值
func (et *ExecuteTask) setBeforeYcDtValue(resultReason *model.YKResultReason) {
	if et.TaskInfo == nil || et.TaskInfo.YKData.MRID == "" {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "任务信息或遥控数据为空"
		return
	}

	ctrlData := &et.TaskInfo.YKData
	// 如果关联点类型是遥测，则获取控制前的遥测值
	if ctrlData.AssociateMridType == 2 { // MridType.YC.GetValue() = 2
		ycDt, err := et.RedisUtil.GetYcDt(ctrlData.AssociateMrid) // 获取遥测实时数据
		if err != nil || ycDt == nil {
			reason := "从内存库获取关联[遥测实时数据]失败！"
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			reason = reason + " 唯一标识(mrid):" + ctrlData.AssociateMrid
			log.Printf("%s", reason)
			return
		}
		// 保存控制前的遥测值
		ctrlData.BeforeYcDtValue = ycDt.Value
	}
}

// staticsResult 统计执行结果
func (et *ExecuteTask) staticsResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	// TODO: 实现统计执行结果的逻辑
	log.Printf("统计执行结果: 遥控点=%s, 结果=%s", ykCfg.Description, resultReason.Reason)
}

// checkAfterDtValueCtrl 检查控制后的遥测值
func (et *ExecuteTask) checkAfterDtValueCtrl(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	ctrlData := &et.TaskInfo.YKData

	// 如果关联点ID为空，则使用遥控配置中的关联点ID
	if ctrlData.AssociateMrid == "" {
		ctrlData.AssociateMrid = ykCfg.AssociateMrid
		ctrlData.AssociateMridType = ykCfg.AssociateMridType
	}

	// 如果仍然为空，则按"未配置关联点"审计标注,不静默吞掉。
	// 审计语义：操作记录中明确"控后校验已跳过"，而不是"通过"。
	if ctrlData.AssociateMrid == "" {
		reason := fmt.Sprintf("控后校验已跳过！原因：遥控点 '%s' 未配置关联点,无法进行控后值校验。", ykCfg.Description)
		log.Printf("[checkAfterDtValueCtrl] %s", reason)
		// 不覆盖 resultReason.YKResult(默认 Success),但把 reason 透传给审计/前端,
		// 体现"未校验"语义,避免审计记录失真。
		if resultReason.Reason == "" {
			resultReason.Reason = reason
		}
		return
	}

	// 根据配置的checkFlag进行处理
	switch ykCfg.Checkflag {
	case 0: // FLAG_UNUSE = 0
		// 不进行任何控前、控后检查
		break
	case 1: // FLAG_USE = 1
		// 关联点为遥信
		if ctrlData.AssociateMridType == 1 { // MridType.YX.GetValue() = 1
			// 控制后检查
			var afterValue int
			if ctrlData.Value == 0 { // 控分（value=0）
				afterValue = 0
			} else if ctrlData.Value == 1 { // 控合（value=1）
				afterValue = 1
			} else {
				reason := fmt.Sprintf("控制前或后实时值检查失败！原因：遥信控制后检查时,发现错误值(value) '%.0f'!", ctrlData.Value)
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = reason
				reason = reason + fmt.Sprintf(" 唯一标识(mrid):%s", ctrlData.MRID)
				log.Printf("%s", reason)
				return
			}

			// 等待数据变化
			et.waitDtValueChanged(ctrlData, afterValue, resultReason)
			if resultReason.YKResult == model.YKRspResultFailed {
				reason := fmt.Sprintf("关联遥信点 '%s' 控制后的值校验不通过！", et.getScadaYxDescription(ctrlData.AssociateMrid))
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = reason
				reason = reason + fmt.Sprintf(" 唯一标识(mrid):%s", ctrlData.AssociateMrid)
				log.Printf("%s", reason)
				return
			}
		}
	}
}

// waitDtValueChanged 等待控制后关联遥信点实时值变化到期望值。
//
//   - 关联点 mrid 为空 → 直接返回（由调用方决定如何处置；当前调用方 checkAfterDtValueCtrl 已做"未关联点跳过"语义）
//   - 按 WaitResultEachSleepTimeMs 间隔轮询关联点遥信实时数据
//   - 命中期望值 → 立即返回,resultReason.YKResult 保持不变（调用方默认为 Success）
//   - 累计等待时间达到 AcqYkTimeoutExecute → 失败前再做最后一次校验,仍失败则标记 Failed 并写明原因
//   - 出现任何异常 → 标记 Failed 并写明原因
//
// 注意：仅当 AssociateMridType == 1 (YX遥信) 时由 checkAfterDtValueCtrl 调用；其他类型（遥测/计算点）
// 当前 Go 侧未启用控后轮询,后续若需支持可按相同模式扩展。
func (et *ExecuteTask) waitDtValueChanged(ctrlData *model.CtrlReqData, afterValue int, resultReason *model.YKResultReason) {
	dtDesc := getDtDescription(ctrlData.AssociateMridType, ctrlData.AssociateMrid)
	log.Printf("等待控制后,相关联的点实时值变化。%s", dtDesc)

	// 默认保持调用方传入的 resultReason.YKResult（一般是 Success）；失败时再覆盖
	if resultReason.YKResult != model.YKRspResultSuccess {
		// 调用方已经标记失败,不再轮询,直接返回
		return
	}

	count := 0
	timeoutMs := conf.AcqYkTimeoutExecute * 1000 // 秒 → 毫秒
	eachSleepMs := conf.WaitResultEachSleepTimeMs

	for {
		// 命中期望值则返回
		if et.getAndCheckDtAfterValue(ctrlData, afterValue) {
			break
		}

		// 未命中:sleep 一段再继续
		time.Sleep(time.Duration(eachSleepMs) * time.Millisecond)
		count += eachSleepMs
		if count >= timeoutMs {
			// 已超时,再做最后一次检查
			if et.getAndCheckDtAfterValue(ctrlData, afterValue) {
				break
			}
			reason := getReasonWithDescription(
				ctrlData.AssociateMridType, ctrlData.AssociateMrid,
				fmt.Sprintf(" 检查关联点 '%s' 控后值已达超时时间！", ctrlData.AssociateMrid))
			log.Printf("%s", reason) // (#17) 非常量格式串
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = reason
			return
		}
	}

	log.Printf("等待控制后,相关联的点实时值变化。。。完成！%s", dtDesc)
}

// getAndCheckDtAfterValue 检查关联点当前值是否已达到 expected afterValue
// 当前仅支持 AssociateMridType == 1 (YX遥信)：
//   - 取到遥信实时数据,且 Value == afterValue → 返回 true
//   - 取不到数据 / Value 不一致 → 返回 false
//
// 其他关联点类型（YC遥测 / CALC逻辑计算）当前 Go 侧未启用控后轮询,直接返回 false。
func (et *ExecuteTask) getAndCheckDtAfterValue(ctrlData *model.CtrlReqData, afterValue int) bool {
	switch ctrlData.AssociateMridType {
	case 1: // MridType.YX
		dtYx, err := et.RedisUtil.GetTDtYx(ctrlData.AssociateMrid)
		if err != nil || dtYx == nil {
			return false
		}
		return int(dtYx.Value) == afterValue
	default:
		return false
	}
}

// getScadaYxDescription 获取遥信描述(优先从 t_scada_yx 取,失败时回退为 mrid 本身)
func (et *ExecuteTask) getScadaYxDescription(mrid string) string {
	scadaYx, err := et.RedisUtil.GetTScadaYx(mrid)
	if err != nil || scadaYx == nil {
		return mrid
	}
	return scadaYx.Description
}

// getDtDescription 获取关联点的可读描述。
// 与 Java 参考实现对齐：按 AssociateMridType 决定点类型前缀(遥信/遥测/逻辑计算等)，
// 再带上 mrid 自身。空 mrid 时返回空字符串。
func getDtDescription(mridType int, mrid string) string {
	if mrid == "" {
		return ""
	}
	typeDesc := ""
	switch mridType {
	case 1:
		typeDesc = "遥信"
	case 2:
		typeDesc = "遥测"
	case 3:
		typeDesc = "逻辑计算"
	default:
		typeDesc = "未知"
	}
	return fmt.Sprintf("[%s]%s", typeDesc, mrid)
}

// getReasonWithDescription 用 helper 的关联点描述 + 调用方传入的格式化串拼接。
// 与 Java 参考实现对齐：Java 的 StrUtil.format 使用 '{}' 占位符,这里手动替换为 mrid。
// 调用方模板中的 '{}' 会被替换为 getDtDescription(mridType, mrid) 的返回值。
func getReasonWithDescription(mridType int, mrid, format string) string {
	dtDesc := getDtDescription(mridType, mrid)
	// 替换第一个 '{}' 为 dtDesc（与 Java StrUtil.format 单参行为一致）
	return strings.Replace(format, "{}", dtDesc, 1)
}
