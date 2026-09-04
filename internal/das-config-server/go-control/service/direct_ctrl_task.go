package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
)

// DirectCtrlTask 直接控制任务
type DirectCtrlTask struct {
	BaseTask
}

// NewDirectCtrlTask 创建新的直接控制任务
func NewDirectCtrlTask() *DirectCtrlTask {
	task := &DirectCtrlTask{}
	task.BaseTask.RunStatus = model.YKTaskRunStatusNotstart
	return task
}

// Run 执行任务
func (dt *DirectCtrlTask) Run() {
	if dt.TaskInfo == nil {
		log.Println("TaskInfo is nil!")
		return
	}

	mrid := dt.TaskInfo.YKData.MRID
	dt.BaseTask.RunStatus = model.YKTaskRunStatusDoing

	resultReason := model.NewYKResultReason()
	defer dt.CleanupAfterTask(resultReason)

	operDesc := dt.GetOperDesc()
	log.Printf("@@@@@开始执行【%s】任务@@@@@", operDesc)

	// 检查参数
	if !dt.CheckParameters() {
		log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", dt.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 从内存库读取遥控配置信息
	ykCfg, err := dt.RedisUtil.GetTScadaYk(mrid)
	if err != nil {
		log.Printf("从内存库获取遥控配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取遥控配置信息失败！"
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	if ykCfg == nil {
		errMsg := operDesc + "失败! 从内存库获取遥控配置信息失败！"
		log.Printf("%s 任务信息=%+v", errMsg, dt.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 检测该点是否为双遥控点
	ykCfg = dt.CheckTwoYk(ykCfg, resultReason)
	if resultReason.YKResult != model.YKRspResultSuccess {
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 直接控制由： 预置(或预置)+执行 两个操作组合而成。
	// 注意：直接控制必须是：预置(或预置)+执行 两个操作组合而成,不受遥控配置表中的【控制方式】影响
	selectTask := NewSelectTask()   // 遥控预置任务
	executeTask := NewExecuteTask() // 遥控执行任务

	// 复制任务信息
	selectTask.SetTaskInfo(dt.TaskInfo)
	executeTask.SetTaskInfo(dt.TaskInfo)

	// 设置为直接控制模式
	selectTask.SetDirectCtrl(true)
	selectTask.TaskInfo.YKType = model.Select
	selectTask.TaskInfo.YKData.Type = int(model.Select)

	// 遥控预置
	selectTask.SetRedisUtil(dt.RedisUtil)
	selectTask.SetMQTTProducer(dt.MQTTProducer)

	result := selectTask.DoTask(ykCfg, resultReason)
	if !result {
		log.Printf("遥控预置失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, dt.TaskInfo)
		// 返回操作结果给界面
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 如果预置成功，则执行执行任务
	if resultReason.YKResult == model.YKRspResultSuccess {
		executeTask.SetRedisUtil(dt.RedisUtil)
		executeTask.SetMQTTProducer(dt.MQTTProducer)

		// 设置为直接控制模式
		executeTask.SetDirectCtrl(true)
		executeTask.TaskInfo.YKType = model.Execute
		executeTask.TaskInfo.YKData.Type = int(model.Execute)

		result = executeTask.DoTask(ykCfg, resultReason)
		if !result {
			log.Printf("遥控执行失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, dt.TaskInfo)
		}
	}

	// 结果处理
	if dt.BaseTask.RunStatus == model.YKTaskRunStatusDoing { // 此句不能少,因为有可能任务定时器会改变该状态
		// 返回操作结果给界面
		dt.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		dt.BaseTask.RunStatus = model.YKTaskRunStatusEnd
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", dt.TaskInfo)
	}

	// 业务执行完后,主动将监听队列中的与该点相关的所有任务都移除
	// 已由 defer 保证执行
}

// DoTask 执行任务
// 注意：DirectCtrlTask 不遵循 CtrlTask 的模板方法模式（DoBefore/doTask/DoAfter 链路）。
// 其执行入口是 Run()，Run 内部自行组合 SelectTask.DoTask 与 ExecuteTask.DoTask 完成"预置+执行"。
// 本方法直接转发到 Run，仅用于满足 YKTask 接口的潜在统一调用入口。
// 禁止在 Run() 内部再回调本方法，否则会形成无限递归。
func (dt *DirectCtrlTask) DoTask(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) bool {
	// 直接调用Run方法，因为直接控制任务的逻辑比较特殊
	dt.Run()
	return resultReason.YKResult == model.YKRspResultSuccess
}
