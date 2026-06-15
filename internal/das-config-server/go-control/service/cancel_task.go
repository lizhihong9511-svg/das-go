package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
)

// CancelTask 取消任务
type CancelTask struct {
	CtrlTask
}

// NewCancelTask 创建新的取消任务
func NewCancelTask() *CancelTask {
	task := &CancelTask{}
	task.BaseTask.RunStatus = model.YKTaskRunStatusNotstart
	return task
}

// Run 执行任务
func (ct *CancelTask) Run() {
	if ct.TaskInfo == nil {
		log.Println("TaskInfo is nil!")
		return
	}

	mrid := ct.TaskInfo.YKData.MRID
	ct.BaseTask.RunStatus = model.YKTaskRunStatusDoing

	resultReason := model.NewYKResultReason()
	defer ct.CleanupAfterTask(resultReason)

	operDesc := ct.GetOperDesc()
	log.Printf("@@@@@开始执行【%s】任务@@@@@", operDesc)

	// 检查参数
	if !ct.CheckParameters() {
		log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", ct.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
		ct.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		ct.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 从内存库读取遥控配置信息
	ykCfg, err := ct.RedisUtil.GetTScadaYk(mrid)
	if err != nil {
		log.Printf("从内存库获取遥控配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取遥控配置信息失败！"
		ct.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		ct.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	if ykCfg == nil {
		errMsg := operDesc + "失败！从内存库获取遥控配置信息失败！"
		log.Printf("%s 唯一标志（mrid）:%s, 任务信息=%+v", errMsg, mrid, ct.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		ct.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		ct.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 检测该点是否为双遥控点
	ykCfg = ct.CheckTwoYk(ykCfg, resultReason)
	if resultReason.YKResult != model.YKRspResultSuccess {
		ct.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		ct.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 执行任务
	if !ct.DoTask(ykCfg, resultReason) {
		log.Printf("执行任务失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, ct.TaskInfo)
	}

	// 结果处理
	if ct.BaseTask.RunStatus == model.YKTaskRunStatusDoing { // 此句不能少,因为有可能任务定时器会改变该状态
		// 返回操作结果给界面
		ct.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		ct.BaseTask.RunStatus = model.YKTaskRunStatusEnd
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", ct.TaskInfo)
	}

	// 业务执行完后,主动将监听队列中的与该点相关的所有任务都移除
	// 已由 defer 保证执行
}

// DoBefore 执行任务前的操作
func (ct *CancelTask) DoBefore(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("CancelTask DoBefore: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)
	// 取消任务不需要特殊处理
}

// DoAfter 执行任务后的操作
func (ct *CancelTask) DoAfter(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("CancelTask DoAfter: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)
	// 取消任务不需要特殊处理
}

// CheckYkResult 检查遥控结果
func (ct *CancelTask) CheckYkResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("CancelTask CheckYkResult: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)
	// 取消任务不需要特殊处理
}
