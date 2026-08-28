package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
)

// SelectTask 遥控预置任务
type SelectTask struct {
	CtrlTask
}

// NewSelectTask 创建新的遥控预置任务
func NewSelectTask() *SelectTask {
	task := &SelectTask{}
	task.BaseTask.RunStatus = model.YKTaskRunStatusNotstart
	// 注入子类实现的扩展函数（Go 静态方法分派需要函数指针实现多态）
	task.doBeforeFunc = task.DoBefore
	task.doAfterFunc = task.DoAfter
	task.checkYkResultFunc = task.CheckYkResult
	return task
}

// Run 执行任务
func (st *SelectTask) Run() {
	if st.TaskInfo == nil {
		log.Println("TaskInfo is nil!")
		return
	}

	mrid := st.TaskInfo.YKData.MRID
	st.BaseTask.RunStatus = model.YKTaskRunStatusDoing

	resultReason := model.NewYKResultReason()
	defer st.CleanupAfterTask(resultReason)

	operDesc := st.GetOperDesc()
	log.Printf("@@@@@开始执行【%s】任务@@@@@", operDesc)

	// 检查参数
	if !st.CheckParameters() {
		log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 从内存库读取遥控配置信息
	ykCfg, err := st.RedisUtil.GetTScadaYk(mrid)
	if err != nil {
		log.Printf("从内存库获取遥控配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取遥控配置信息失败！"
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	if ykCfg == nil {
		errMsg := operDesc + "失败！从内存库获取遥控配置信息失败！"
		log.Printf("%s 唯一标志（mrid）:%s, 任务信息=%+v", errMsg, mrid, st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 检测该点是否为双遥控点
	ykCfg = st.CheckTwoYk(ykCfg, resultReason)
	if resultReason.YKResult != model.YKRspResultSuccess {
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 执行任务
	if !st.DoTask(ykCfg, resultReason) {
		log.Printf("执行任务失败! 失败原因=%s, 任务信息=%+v", resultReason.Reason, st.TaskInfo)
	}

	// 结果处理
	if st.BaseTask.RunStatus == model.YKTaskRunStatusDoing { // 此句不能少,因为有可能任务定时器会改变该状态
		// 返回操作结果给界面
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", st.TaskInfo)
	}

	// 除遥控预置外,全部业务执行完后,主动将监听队列中的与该点相关的所有任务都移除
	// 已由 defer 保证执行
}

// DoBefore 执行任务前的操作
func (st *SelectTask) DoBefore(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	if st.TaskInfo == nil {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "任务信息不能为空"
		return
	}

	log.Printf("SelectTask DoBefore: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)

	// 统计执行次数: 统计遥控操作次数(总次数,控分、控合次数)
	st.staticsCount(ykCfg)

	// 控0、控1允许操作条件校验
	if !st.OffOnAllowCheck(ykCfg, resultReason) {
		return
	}

	// 判断是否需要防误校验,要则调用防误服务
	equipmentMrid := ykCfg.EquipmentMrid
	if equipmentMrid != "" {
		equipment, err := st.RedisUtil.GetTBaseEquipment(equipmentMrid)
		if err != nil {
			log.Printf("获取设备信息失败: %v", err)
		} else if equipment != nil && equipment.FwCheckFlag == 1 { // FLAG_USE = 1
			// TODO: 实现防误校验逻辑
			log.Printf("需要进行防误校验，设备: %s", equipment.Description)
		}
	}

	// 检查ykCfg的FwFlag字段，判断是否需要进行防误校验
	if ykCfg.FwFlag == 1 { // FLAG_USE = 1
		if equipmentMrid == "" {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "防误校验失败！原因：未找到关联设备！"
			return
		}
		if equipmentMrid != "" {
			// TODO: 实现防误校验逻辑
			log.Printf("开始进行防误校验...防误点mrid: %s", equipmentMrid)
		}
	}

	// 判断是否要触发联动,要则发送联动信息给联动服务
	//if ykCfg.JoinFlag == 1 { // FLAG_USE = 1
	//	// TODO: 发送联动信息
	//	log.Printf("发送联动信息给联动服务")
	//}

	// 判断是否双席操作,要则发送mqtt消息通知监护人
	if st.TaskInfo.YKData.Extend != "" && st.TaskInfo.YKData.Extend == "1" { // FLAG_USE = 1
		// TODO: 发送MQTT消息
		log.Printf("发送MQTT消息通知监护人")
	}
}

// DoAfter 执行任务后的操作
func (st *SelectTask) DoAfter(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("SelectTask DoAfter: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)

	// 注意：直接控制时,程序执行完"选择（预置）"后会自动进行"执行"操作,所以无需重新锁定该点
	if !st.IsDirectCtrl {
		// 非直接控制时,重新更新锁定信息中的超时时间,以便有充足的时间等待用户下一步遥控执行操作时进行校验
		if resultReason.YKResult == model.YKRspResultSuccess {
			// TODO: 实现重置锁定信息超时时间的逻辑
			log.Printf("更新锁定信息中的超时时间")
		}
	}

	// 遥控预置：1、如果失败,也需要统计成功次数、成功率; 2、如果成功,则在遥控执行时再统计成功次数、成功率;
	if resultReason.YKResult != model.YKRspResultSuccess {
		// TODO: 实现统计结果的逻辑
		st.staticsResult(ykCfg, resultReason)
	}
}

// CheckYkResult 检查遥控结果
func (st *SelectTask) CheckYkResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("SelectTask CheckYkResult: ykCfg=%+v, resultReason=%+v", ykCfg, resultReason)
}

// staticsCount 统计执行次数
func (st *SelectTask) staticsCount(ykCfg *model.TScadaYk) {
	// TODO: 实现统计逻辑
	log.Printf("统计遥控操作次数: 遥控点=%s", ykCfg.Description)
}

// staticsResult 统计结果
func (st *SelectTask) staticsResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	// TODO: 实现统计结果逻辑
	log.Printf("统计遥控操作结果: 遥控点=%s, 结果=%s", ykCfg.Description, resultReason.Reason)
}
