package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
)

// ExecuteTask 遥控执行任务
type ExecuteTask struct {
	CtrlTask
}

// NewExecuteTask 创建新的遥控执行任务
func NewExecuteTask() *ExecuteTask {
	task := &ExecuteTask{}
	task.BaseTask.RunStatus = model.YKTaskRunStatusNotstart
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
	et.BaseTask.RunStatus = model.YKTaskRunStatusDoing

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
		et.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 从内存库读取遥控配置信息
	ykCfg, err := et.RedisUtil.GetTScadaYk(mrid)
	if err != nil {
		log.Printf("从内存库获取遥控配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取遥控配置信息失败！"
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	if ykCfg == nil {
		errMsg := operDesc + "失败！从内存库获取遥控配置信息失败！"
		log.Printf("%s 唯一标志（mrid）:%s, 任务信息=%+v", errMsg, mrid, et.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 检测该点是否为双遥控点
	ykCfg = et.CheckTwoYk(ykCfg, resultReason)
	if resultReason.YKResult != model.YKRspResultSuccess {
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 执行任务
	if !et.DoTask(ykCfg, resultReason) {
		log.Printf("执行任务失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, et.TaskInfo)
	}

	// 结果处理
	if et.BaseTask.RunStatus == model.YKTaskRunStatusDoing { // 此句不能少,因为有可能任务定时器会改变该状态
		// 返回操作结果给界面
		et.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		et.BaseTask.RunStatus = model.YKTaskRunStatusEnd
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

	// 如果仍然为空，则直接返回
	if ctrlData.AssociateMrid == "" {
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

// waitDtValueChanged 等待数据变化
func (et *ExecuteTask) waitDtValueChanged(ctrlData *model.CtrlReqData, afterValue int, resultReason *model.YKResultReason) {
	// TODO: 实现等待数据变化的逻辑
	log.Printf("等待数据变化: mrid=%s, expected value=%d", ctrlData.AssociateMrid, afterValue)
}

// getScadaYxDescription 获取遥信描述
func (et *ExecuteTask) getScadaYxDescription(mrid string) string {
	// TODO: 实现获取遥信描述的逻辑
	return mrid
}
