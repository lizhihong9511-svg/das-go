package service

import (
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"strconv"
	"time"
)

// SetpointTask 设点任务
type SetpointTask struct {
	BaseTask
}

// NewSetpointTask 创建新的设点任务
func NewSetpointTask() *SetpointTask {
	task := &SetpointTask{}
	task.BaseTask.RunStatus = model.YKTaskRunStatusNotstart
	return task
}

// Run 执行设点任务
func (st *SetpointTask) Run() {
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

	// 操作记录存入数据库
	ykRecordInfo := st.GenYKRecordInfo(nil, nil)
	if ykRecordInfo != nil {
		ret := st.SaveYKRecord(ykRecordInfo)
		if !ret {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "保存操作记录失败！将不继续进行 " + operDesc + " 操作！"
			st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
			st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
			return
		}
	}

	// 从内存库读取设点配置信息
	setCfg, err := st.RedisUtil.GetTScadaSet(mrid)
	if err != nil {
		log.Printf("从内存库获取设点配置信息失败！错误: %v", err)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "从内存库获取设点配置信息失败！"
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}
	if setCfg == nil {
		errMsg := operDesc + "失败！从内存库获取【设点】配置信息失败！唯一标志（mrid）：" + mrid
		log.Printf("%s, 任务信息=%+v", errMsg, st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
		return
	}

	// 执行设点逻辑
	for {
		// 下发设点命令到采集网关服务（通过MQTT）
		acqSetpointReqInfo, err := st.sendSetpointRequest(setCfg)
		if err != nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
			break
		}

		// 等待前置采集服务返回结果
		ykResultReason, err := st.waitAndgetYKRspResult(acqSetpointReqInfo, st.TaskInfo.Timeout)
		if err != nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
			break
		}

		switch ykResultReason.YKResult {
		case model.YKRspResultFailed:
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + ykResultReason.Reason
		case model.YKRspResultSuccess:
			resultReason.YKResult = model.YKRspResultSuccess
			resultReason.Reason = operDesc + " 成功！"
		case model.YKRspResultTimeout:
			resultReason.YKResult = model.YKRspResultTimeout
			resultReason.Reason = operDesc + " 超时！"
		default:
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + ykResultReason.Reason
		}

		break
	}

	// 操作结果存入到数据库
	ykResultRecordInfo := st.GenYKRecordInfo(nil, resultReason)
	if ykResultRecordInfo != nil {
		ret := st.SaveYKRecord(ykResultRecordInfo)
		if !ret {
			if resultReason.YKResult == model.YKRspResultSuccess {
				resultReason.Reason = operDesc + "成功,但保存操作结果失败！"
			} else {
				resultReason.Reason = operDesc + "失败,且保存操作结果失败！"
			}
		}
	}

	// 结果处理
	if st.BaseTask.RunStatus == model.YKTaskRunStatusDoing {
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.BaseTask.RunStatus = model.YKTaskRunStatusEnd
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", st.TaskInfo)
	}
}

// sendSetpointRequest 发送设点请求到采集服务
func (st *SetpointTask) sendSetpointRequest(setCfg *model.TScadaSet) (*model.AcqSetpointReqInfo, error) {
	// 清空内存库中采集服务响应的设点结果
	key := conf.RedisKeyYkAcqRspResult + ":" + setCfg.MRID
	if st.RedisUtil != nil {
		oldResult, _ := st.RedisUtil.GetYKAcqRspResult(setCfg.MRID)
		if oldResult != nil {
			if err := st.RedisUtil.Del(key); err != nil {
				log.Printf("删除旧的设点结果失败, key: %s, error: %v", key, err)
			} else {
				log.Printf("已清空旧的设点结果, key: %s", key)
			}
		}
	}

	// 组装下发到采集服务的请求数据（按Type填入对应值字段，与Java端对齐）
	reqData := model.AcqSetpointReqData{
		MRID: setCfg.MRID,
		Type: st.TaskInfo.YKData.Type,
	}
	switch st.TaskInfo.YKData.Type {
	case 0:
		reqData.DecValue = st.TaskInfo.YKData.Value
	case 1:
		reqData.IntValue = int(st.TaskInfo.YKData.Value)
	case 2:
		reqData.FloatValue = float32(st.TaskInfo.YKData.Value)
	case 3:
		reqData.StrValue = strconv.FormatFloat(st.TaskInfo.YKData.Value, 'f', -1, 64)
	}

	return st.MQTTProducer.SendSetpointRequest(st.TaskInfo, &reqData)
}

// waitAndgetYKRspResult 等待采集服务返回结果
func (st *SetpointTask) waitAndgetYKRspResult(reqInfo *model.AcqSetpointReqInfo, timeout int) (*model.YKResultReason, error) {
	if reqInfo == nil || len(reqInfo.Data) == 0 {
		return nil, nil
	}

	// 预留给数采的超时要减去3-5秒左右
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5
	}
	timeoutMs := timeout * 1000

	mrid := reqInfo.Data[0].MRID
	startTime := time.Now()

	for {
		if time.Since(startTime).Milliseconds() >= int64(timeoutMs) {
			return &model.YKResultReason{
				Reason:   "等待采集服务返回结果超时",
				YKResult: model.YKRspResultTimeout,
			}, nil
		}

		result, err := st.RedisUtil.GetYKAcqRspResult(mrid)
		if err != nil {
			log.Printf("获取设点结果失败: %v", err)
		} else if result != nil {
			var ykResult model.YKRspResult
			switch result.Result {
			case conf.YKRspResultSuccess:
				ykResult = model.YKRspResultSuccess
			case conf.YKRspResultFailed:
				ykResult = model.YKRspResultFailed
			case conf.YKRspResultTimeout:
				ykResult = model.YKRspResultTimeout
			default:
				ykResult = model.YKRspResultUnknown
			}

			return &model.YKResultReason{
				Reason:   result.Reason,
				YKResult: ykResult,
			}, nil
		}

		time.Sleep(100 * time.Millisecond)
	}
}

// sendToGWProxy 发送结果到网关代理
func (st *SetpointTask) sendToGWProxy(result model.YKRspResult, reason string) {
	st.SendToGWProxy(result, reason)
}
