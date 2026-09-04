package service

import (
	"encoding/json"
	"fmt"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	util2 "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"log"
	"strconv"
	"time"
)

// MQMsgHandler 针对从网关代理服务转发的消息（流程为：客户端界面-》网关代理-》控制服务）的处理器
type MQMsgHandler struct {
	MQProducer     *myMqtt.Client
	RedisUtil      *redis.Client
	YKPointLocker  *YKPointLocker
	TaskManager    *YKTaskListManager
	TaskSubmitter  *TaskSubmitter
	UserRpcService UserRpcService
}

// NewMQMsgHandler 创建新的消息处理器
func NewMQMsgHandler(
	mqProducer *myMqtt.Client,
	redisUtil *redis.Client,
	ykPointLocker *YKPointLocker,
	taskManager *YKTaskListManager,
	taskSubmitter *TaskSubmitter,
	userRpcService UserRpcService,
) *MQMsgHandler {
	return &MQMsgHandler{
		MQProducer:     mqProducer,
		RedisUtil:      redisUtil,
		YKPointLocker:  ykPointLocker,
		TaskManager:    taskManager,
		TaskSubmitter:  taskSubmitter,
		UserRpcService: userRpcService,
	}
}

// HandleMsg 处理消息
func (h *MQMsgHandler) HandleMsg(mqTagType string, msg string) {
	log.Printf("handle msg, mqTagType:%s, msg:%s", mqTagType, msg)

	// 解析从网关代理服务接收到的MQ信息体,转换成遥控请求对象
	var reqInfo model.ReqInfoInterface
	var err error

	switch mqTagType {
	case conf.MQTagTypeControl:
		var ctrlReqInfo model.CtrlReqInfo
		err = json.Unmarshal([]byte(msg), &ctrlReqInfo)
		reqInfo = &ctrlReqInfo
	case conf.MQTagTypePwcall:
		var pwCallReqInfo model.PWCallReqInfo
		err = json.Unmarshal([]byte(msg), &pwCallReqInfo)
		reqInfo = &pwCallReqInfo
	case conf.MQTagTypePwparam:
		var pwParamReqInfo model.PWParamReqInfo
		err = json.Unmarshal([]byte(msg), &pwParamReqInfo)
		reqInfo = &pwParamReqInfo
	case conf.MQTagTypeSetpoint:
		var setpointReqInfo model.SetpointReqInfo
		err = json.Unmarshal([]byte(msg), &setpointReqInfo)
		reqInfo = &setpointReqInfo
	default:
		log.Printf("未知 mqTagType值：'%s'! 消息=%s", mqTagType, msg)
		h.sendToGWProxy(nil, model.YKRspResultFailed, "未知 mqTagType值")
		return
	}

	if err != nil {
		log.Printf("解析消息失败! 消息=%s, 错误=%v", msg, err)
		h.sendToGWProxy(nil, model.YKRspResultFailed, fmt.Sprintf("解析请求消息失败: 出现异常->%s", err.Error()))
		return
	}

	if reqInfo == nil {
		log.Printf("解析请求消息失败: 转成的请求对象为空！ 消息=%s", msg)
		h.sendToGWProxy(nil, model.YKRspResultFailed, "解析请求消息失败: 转成的请求对象为空！")
		return
	}

	// 检查收到的请求是否已经超过最大有效时间
	if h.isRequestExpired(reqInfo) {
		log.Printf("请求消息已过期(超过 %d 秒)！过滤掉！ 请求信息=%+v", conf.MaxTaskExpireTime, reqInfo)
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, fmt.Sprintf("请求消息已过期(超过%d秒),已忽略！", conf.MaxTaskExpireTime))
		return
	}

	// 校验请求参数是否有效
	resultReason := h.checkRequestParams(reqInfo)
	if resultReason.YKResult != model.YKRspResultSuccess {
		log.Printf("校验请求参数,结果：失败! 原因: %s, 消息=%s", resultReason.Reason, msg)
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, resultReason.Reason)
		return
	}

	// 将遥控请求对象转换成任务列表
	taskList := make([]YKTask, 0)
	resultReason = h.convertRequestInfoToTaskList(mqTagType, reqInfo, &taskList)
	if resultReason.YKResult != model.YKRspResultSuccess {
		log.Printf("将请求转换成任务列表失败! 原因:%s, 消息=%s", resultReason.Reason, msg)
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, resultReason.Reason)
		return
	}

	if len(taskList) == 0 {
		log.Printf("下发的消息有误：没有解析出任何可用的任务！ ")
		h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "下发的消息有误：没有解析出任何可用的任务！")
		return
	}

	/*检查用户操作权限（与 Java: MQMsgHandler.java 186-214 对应）*/
	ykCommonUtil := util2.NewYKCommonUtil()
	if !ykCommonUtil.SkipAllUserCheck() {
		if !ykCommonUtil.SkipUserCheck(reqInfo.GetOperator()) {
			if reqInfo.GetToken() == "" {
				log.Printf("解析请求消息失败: 消息中的token值为空！")
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "解析请求消息失败: 消息中的token值为空！")
				return
			}

			/*查询当前用户信息*/
			userInfo := h.UserRpcService.GetUserInfo(reqInfo.GetToken())
			if userInfo == nil {
				log.Printf("从用户服务获取用户信息失败！用户信息为空!")
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, "通过用户服务获取用户信息失败！")
				return
			}
			for _, task := range taskList {
				task.GetTaskInfo().UserInfo = *userInfo
			}
			/*校验用户是否有控制权限*/
			resultReason = h.UserRpcService.CheckUserPermission(reqInfo.GetOperator(), reqInfo.GetToken())
			if resultReason.YKResult != model.YKRspResultSuccess {
				reason := "无权限,不允许操作！具体原因：" + resultReason.Reason
				log.Printf("%s 请求信息=%+v", reason, reqInfo)
				h.sendToGWProxy(reqInfo, model.YKRspResultFailed, reason)
				return
			}
		}
	}

	// 当前进程ID
	ykCommonUtil = util2.NewYKCommonUtil()
	var curProcessId int
	if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
		curProcessId = ykCommonUtil.GetProcessId()
	}

	var tasksToAdd []YKTask // 收集需要加入监控列表的任务，循环结束后批量添加（减少锁竞争）
	for _, task := range taskList {
		// 如果遥控类型为遥控执行,则需要判断之前是否操作过遥控预置
		taskInfo := task.GetTaskInfo()
		if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
			if taskInfo.YKType == model.Execute {
				ykLockInfo, err := h.YKPointLocker.GetYKLockInfo(taskInfo.YKData.MRID)
				if err != nil {
					log.Printf("获取锁定信息失败: %v", err)
				}
				if ykLockInfo == nil {
					reason := "执行 " + ykCommonUtil.GetOperateTypeDesc(int(model.Execute)) + " 操作前,请先执行完 " + ykCommonUtil.GetOperateTypeDesc(int(model.Select)) + " 操作！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}
				if ykLockInfo.YKType != int(model.Select) {
					reason := "正在执行 " + ykCommonUtil.GetOperateTypeDesc(ykLockInfo.YKType) + " 操作！请稍等！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}

				// 检查此次任务与之前的遥控预置任务是否是在同一个进程执行,如果不在同一个进程执行,则将本次遥控执行任务过滤掉
				if ykLockInfo.ProcessID != curProcessId {
					log.Printf("遥控执行与预置不在同一个服务进程中执行!! 过滤掉!!! ykLockInfo.ProcessID=%d, curProcessId=%d, taskInfo=%+v",
						ykLockInfo.ProcessID, curProcessId, taskInfo)
					continue
				}

				// 检查之前的遥控预置操作是否已经完成了
				hasCompletedYKSelect, err := h.YKPointLocker.CheckIfCompletedYKSelect(task, ykLockInfo)
				if err != nil {
					log.Printf("检查遥控预置完成状态失败: %v", err)
					reason := "请先完成 遥控预置 操作！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}
				if !hasCompletedYKSelect {
					reason := "请先完成 遥控预置 操作！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}
			} else {
				// 检查该遥控任务下遥控点是否被其他用户锁定
				isLocked, err := h.YKPointLocker.CheckIfPointIsLock(task)
				if err != nil {
					log.Printf("检查点锁定状态失败: %v", err)
				}
				if isLocked {
					reason := "该遥控点已经被锁定！"
					log.Printf("%s 任务信息=%+v", reason, taskInfo)
					task.SendToGWProxy(model.YKRspResultFailed, reason)
					continue // 此任务失败,继续其它任务
				}
			}

			// 锁定该遥控点
			locked, err := h.YKPointLocker.LockPoint(task)
			if err != nil {
				log.Printf("锁定遥控点失败: %v", err)
			}
			if !locked {
				reason := "锁定该遥控点失败！"
				log.Printf("%s 任务信息=%+v", reason, taskInfo)
				task.SendToGWProxy(model.YKRspResultFailed, reason)
				continue // 此任务失败,继续其它任务
			}

			// 收集到批量添加列表（循环结束后一次性加入监控列表，减少锁竞争）
			tasksToAdd = append(tasksToAdd, task)
		}

		log.Printf("准备执行任务! 任务信息=%+v", taskInfo)

		// 设置任务开始时间
		task.SetRunStatus(model.YKTaskRunStatusDoing)
		if baseTask, ok := task.(interface{ SetStartTime(int64) }); ok {
			baseTask.SetStartTime(time.Now().UnixMilli())
		}

		// 转换特殊操作人
		taskInfo.Operator = ykCommonUtil.GetOperator(reqInfo.GetOperator())

		// 提交任务
		err := h.TaskSubmitter.SubmitTask(task)
		if err != nil {
			log.Printf("提交任务失败: %v, 任务信息=%+v", err, taskInfo)
			// 提交失败：回滚该任务已加的锁，避免锁残留导致后续请求被误判为"已锁定"
			if mqTagType == conf.MQTagTypeControl || mqTagType == conf.MQTagTypeSetpoint {
				h.YKPointLocker.DelLockInfo(taskInfo.YKData.MRID)
			}
			task.SendToGWProxy(model.YKRspResultFailed, "提交任务失败："+err.Error())
			continue // 跳过当前任务，继续处理剩余任务
		}
	}

	// 批量加入定时监测任务（减少 YKTaskListManager 锁竞争）
	if len(tasksToAdd) > 0 {
		h.TaskManager.AddYKTasks(tasksToAdd)
	}
}

// isRequestExpired 判断请求是否过期
func (h *MQMsgHandler) isRequestExpired(reqInfo model.ReqInfoInterface) bool {
	curTime := time.Now().UnixMilli()
	taskTime := reqInfo.GetTime()
	diffTime := curTime - taskTime
	log.Printf("isRequestExpired: curTime=%d, taskTime=%d, diffTime=%d", curTime, taskTime, diffTime)
	// 毫秒
	return diffTime > int64(conf.MaxTaskExpireTime)*1000
}

// checkRequestParams 请求参数校验
func (h *MQMsgHandler) checkRequestParams(reqInfo model.ReqInfoInterface) *model.YKResultReason {
	if reqInfo.GetOperator() == "" {
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "解析请求消息失败: 消息中的operator值为空！",
		}
	}

	if reqInfo.GetUUID() == "" {
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "解析请求消息失败: 消息中的uuid值为空！",
		}
	}
	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}

// convertRequestInfoToTaskList 遥控请求对象, 封装成任务队列
func (h *MQMsgHandler) convertRequestInfoToTaskList(mqTagType string, reqInfo model.ReqInfoInterface, taskList *[]YKTask) *model.YKResultReason {
	log.Printf("convertRequestInfoToTaskList:reqInfo=%+v", reqInfo)

	switch mqTagType {
	case conf.MQTagTypeControl:
		ctrlReqInfo, ok := reqInfo.(*model.CtrlReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}

		for _, data := range ctrlReqInfo.Data {
			var ykType model.YKReqType
			var timeout int
			var ykTask YKTask

			switch data.Type {
			case int(model.Select): // 遥控预置
				ykType = model.Select
				// 获取执行超时时间作为预置超时时间
				timeout = h.RedisUtil.GetYkExecuteTimeout()
				ykTask = NewSelectTask()
				ykTask.SetMQTTProducer(h.MQProducer)
				ykTask.SetRedisUtil(h.RedisUtil)
				ykTask.SetTaskManager(h.TaskManager)
				ykTask.SetPointLocker(h.YKPointLocker)
			case int(model.Execute): // 遥控执行
				ykType = model.Execute
				timeout = h.RedisUtil.GetYkExecuteTimeout()
				ykTask = NewExecuteTask()
				ykTask.SetMQTTProducer(h.MQProducer)
				ykTask.SetRedisUtil(h.RedisUtil)
				ykTask.SetTaskManager(h.TaskManager)
				ykTask.SetPointLocker(h.YKPointLocker)
			case int(model.Directctrl): // 直接控制
				ykType = model.Directctrl
				// 包含预置和执行
				timeout = h.RedisUtil.GetYkExecuteTimeout() * 2
				ykTask = NewDirectCtrlTask()
				ykTask.SetMQTTProducer(h.MQProducer)
				ykTask.SetRedisUtil(h.RedisUtil)
				ykTask.SetTaskManager(h.TaskManager)
				ykTask.SetPointLocker(h.YKPointLocker)
			case int(model.Cancel): // 遥控取消
				ykType = model.Cancel
				timeout = conf.YKTimeoutCancel
				ykTask = NewCancelTask()
				ykTask.SetMQTTProducer(h.MQProducer)
				ykTask.SetRedisUtil(h.RedisUtil)
				ykTask.SetTaskManager(h.TaskManager)
				ykTask.SetPointLocker(h.YKPointLocker)
			default:
				log.Printf("无效 yktype:%d!, reqInfo=%+v", data.Type, reqInfo)
				return &model.YKResultReason{
					YKResult: model.YKRspResultFailed,
					Reason:   "消息中的type值无效！",
				}
			}

			if ykTask != nil {
				// 任务信息
				if data.OutTime > timeout {
					timeout = data.OutTime
				}
				taskInfo := h.createTaskInfo(ykType, reqInfo, timeout)
				taskInfo.YKData = data
				ykTask.SetTaskInfo(taskInfo)
				*taskList = append(*taskList, ykTask)
			}
		}
	case conf.MQTagTypeManset:
		// TODO: 实现人工置数任务转换
	case conf.MQTagTypeHangtag:
		// TODO: 实现挂牌任务转换
	case conf.MQTagTypeSetpoint:
		setpointReqInfo, ok := reqInfo.(*model.SetpointReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}

		for _, data := range setpointReqInfo.Data {
			// 校验设点类型：0=小数,1=整型,2=浮点,3=位串
			if data.Type != 0 && data.Type != 1 && data.Type != 2 && data.Type != 3 {
				log.Printf("无效输入参数 type:%d!, reqInfo=%+v", data.Type, reqInfo)
				return &model.YKResultReason{
					YKResult: model.YKRspResultFailed,
					Reason:   "消息中的type值无效！",
				}
			}

			// 根据 type 将对应值转换到 Value
			switch data.Type {
			case 0: // Dec
				data.Value = data.DecValue
			case 1: // Int
				data.Value = float64(data.IntValue)
			case 2: // Float
				data.Value = float64(data.FloatValue)
			case 3: // Str
				if data.StrValue != "" {
					if v, err := strconv.ParseFloat(data.StrValue, 64); err == nil {
						data.Value = v
					} else {
						log.Printf("位串值无法解析为数字，mrid=%s, strValue=%s", data.MRID, data.StrValue)
						data.Value = 0
					}
				} else {
					data.Value = 0
				}
			}

			// 设置设点名,后续保存操作历史记录时用
			if data.Name == "" {
				scadaSet, _ := h.RedisUtil.GetTScadaSet(data.MRID)
				if scadaSet != nil {
					data.Name = scadaSet.Name
				}
			}

			ykType := model.Setpoint
			timeout := h.RedisUtil.GetSetpointTimeout()
			taskInfo := h.createTaskInfo(ykType, reqInfo, timeout)
			taskInfo.YKData = model.CtrlReqData{
				MRID:  data.MRID,
				Value: data.Value,
				Type:  data.Type,
				Name:  data.Name,
			}
			setpointTask := NewSetpointTask()
			setpointTask.SetMQTTProducer(h.MQProducer)
			setpointTask.SetRedisUtil(h.RedisUtil)
			setpointTask.SetTaskManager(h.TaskManager)
			setpointTask.SetPointLocker(h.YKPointLocker)
			setpointTask.SetTaskInfo(taskInfo)
			*taskList = append(*taskList, setpointTask)
		}
	case conf.MQTagTypeFangwu:
		// TODO: 实现防误任务转换
	case conf.MQTagTypePwcall:
		pwCallReqInfo, ok := reqInfo.(*model.PWCallReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}
		var reqType model.YKReqType
		callTimeout := h.RedisUtil.GetCALLTimeout()
		switch pwCallReqInfo.Code {
		case conf.YkCodePwCallYxReq:
			reqType = model.PWCallYx
		case conf.YkCodePwCallYcReq:
			reqType = model.PWCallYc
		default:
			log.Printf("不支持 code '%s'! reqInfo=%+v", pwCallReqInfo.Code, reqInfo)
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "不支持的功能码'code' ！",
			}
		}
		taskInfo := h.createTaskInfo(reqType, reqInfo, callTimeout)
		taskInfo.PwBaseData = pwCallReqInfo.Data
		pwCallTask := NewPWCallTask()
		pwCallTask.SetMQTTProducer(h.MQProducer)
		pwCallTask.SetRedisUtil(h.RedisUtil)
		pwCallTask.SetTaskManager(h.TaskManager)
		pwCallTask.SetPointLocker(h.YKPointLocker)
		pwCallTask.SetTaskInfo(taskInfo)
		*taskList = append(*taskList, pwCallTask)
	case conf.MQTagTypePwparam:
		pwParamReqInfo, ok := reqInfo.(*model.PWParamReqInfo)
		if !ok {
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "请求类型转换失败",
			}
		}
		var reqType model.YKReqType
		callTimeout := h.RedisUtil.GetCALLTimeout()
		switch pwParamReqInfo.Code {
		case conf.YkCodePwParamGetReq:
			reqType = model.PWParamGet
		case conf.YkCodePwParamSetReq:
			reqType = model.PWParamSet
		case conf.YkCodePwParamActivateReq:
			reqType = model.PWParamActivate
		case conf.YkCodePwParamCancelReq:
			reqType = model.PWParamCancel
		default:
			log.Printf("不支持 code '%s'! reqInfo=%+v", pwParamReqInfo.Code, reqInfo)
			return &model.YKResultReason{
				YKResult: model.YKRspResultFailed,
				Reason:   "不支持的功能码'code' ！",
			}
		}
		taskInfo := h.createTaskInfo(reqType, reqInfo, callTimeout)
		taskInfo.PwBaseData = pwParamReqInfo.Data
		pwParamTask := NewPWParamTask()
		pwParamTask.SetMQTTProducer(h.MQProducer)
		pwParamTask.SetRedisUtil(h.RedisUtil)
		pwParamTask.SetTaskManager(h.TaskManager)
		pwParamTask.SetPointLocker(h.YKPointLocker)
		pwParamTask.SetTaskInfo(taskInfo)
		*taskList = append(*taskList, pwParamTask)
	default:
		log.Printf("未知 mqTagType '%s'! reqInfo=%+v", mqTagType, reqInfo)
		return &model.YKResultReason{
			YKResult: model.YKRspResultFailed,
			Reason:   "未知 'mqTagType' ！",
		}
	}

	return &model.YKResultReason{
		YKResult: model.YKRspResultSuccess,
		Reason:   "",
	}
}

// createTaskInfo 创建任务信息
func (h *MQMsgHandler) createTaskInfo(ykType model.YKReqType, reqInfo model.ReqInfoInterface, timeout int) *model.YKTaskInfo {
	taskInfo := &model.YKTaskInfo{}
	taskInfo.Code = reqInfo.GetCode()
	taskInfo.Time = reqInfo.GetTime()
	taskInfo.Operator = reqInfo.GetOperator()
	taskInfo.UUID = reqInfo.GetUUID()
	taskInfo.Token = reqInfo.GetToken()
	taskInfo.YKType = ykType
	taskInfo.Timeout = timeout
	taskInfo.TaskID = util2.GenerateUUID()

	return taskInfo
}

// sendToGWProxy 通过MQ将结果发送给网关代理服务,再由网关代理服务转发给界面
func (h *MQMsgHandler) sendToGWProxy(reqInfo model.ReqInfoInterface, result model.YKRspResult, reason string) {
	log.Printf("sendToGWProxy:result=%+v,reason=%s", result, reason)
	if reqInfo == nil {
		log.Printf("reqInfo is null! skip!")
		return
	}

	rspInfo := NewRspInfoFactory().CreateCtrlRspInfo(&model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Code:     reqInfo.GetCode(),
			Time:     reqInfo.GetTime(),
			UUID:     reqInfo.GetUUID(),
			Operator: reqInfo.GetOperator(),
		},
	}, &model.YKResultReason{
		YKResult: result,
		Reason:   reason,
	})

	// 发送结果到网关代理服务
	// 使用 MQTT 客户端的 Publish 方法发送响应
	err := h.MQProducer.Publish(conf.MqTopicControlRespond, rspInfo)
	if err != nil {
		log.Printf("发送结果到网关代理服务失败: %v", err)
		return
	}
}
