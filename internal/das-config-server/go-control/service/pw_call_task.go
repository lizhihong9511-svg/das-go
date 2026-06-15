package service

import (
	"encoding/json"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"time"
)

// PWCallTask 配网总召任务
type PWCallTask struct {
	BaseTask
}

// NewPWCallTask 创建新的总召任务
func NewPWCallTask() *PWCallTask {
	return &PWCallTask{
		BaseTask: BaseTask{
			RunStatus: model.YKTaskRunStatusNotstart,
		},
	}
}

// Run 执行任务
func (pt *PWCallTask) Run() {
	resultReason := model.NewYKResultReason()
	operDesc := pt.GetOperDesc()
	operDescExt := "配网" + operDesc
	log.Printf("@@@@@开始执行【%s】任务@@@@@", operDescExt)

	for {
		// 检查参数
		if !pt.CheckParameters() {
			log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", pt.TaskInfo)
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
			return // Java 中使用 return
		}

		// 操作记录存入数据库
		ykRecordInfo := pt.GenYKRecordInfo(nil, nil)
		if ykRecordInfo != nil {
			ret := pt.SaveYKRecord(ykRecordInfo)
			if !ret {
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = "保存操作记录失败！将不继续进行 " + operDesc + " 操作！"
				break
			}
		}

		callReqData, ok := pt.TaskInfo.PwBaseData.(model.PWCallReqData)
		if !ok {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "总召请求数据类型转换失败"
			break
		}

		// 根据设备ID，查出设备所属RTU号
		equipment, err := pt.RedisUtil.GetTBaseEquipment(callReqData.DeviceId)
		if err != nil || equipment == nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "未找到关联设备(" + callReqData.DeviceId + ")！将不继续进行 " + operDesc + " 操作！"
			break
		}
		if equipment.RtuMrid == "" {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "未找到设备(" + callReqData.DeviceId + ")所关联RTU！将不继续进行 " + operDesc + " 操作！"
			break
		}

		acqCallReqData := model.AcqPWCallReqData{
			DeviceId: callReqData.DeviceId,
			RtuId:    equipment.RtuMrid,
			Paras:    callReqData.Paras,
		}
		log.Printf("正在进行配网总召...%+v", acqCallReqData)

		// 开始配网总召请求
		pt.startPWCallReq(&acqCallReqData, operDesc, resultReason)

		// 操作结果存入到数据库
		ykResultRecordInfo := pt.GenYKRecordInfo(nil, resultReason)
		if ykResultRecordInfo != nil {
			ret := pt.SaveYKRecord(ykResultRecordInfo)
			if !ret {
				resultReason.YKResult = model.YKRspResultFailed
				if resultReason.YKResult == model.YKRspResultSuccess {
					resultReason.Reason = operDesc + "成功,但保存操作结果失败！"
				} else {
					resultReason.Reason = operDesc + "失败,且保存操作结果失败！"
				}
			}
		}
		break
	}

	// 返回操作结果给界面
	pt.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
}

// startPWCallReq 开始配网总召请求
func (pt *PWCallTask) startPWCallReq(acqCallReqData *model.AcqPWCallReqData, operDesc string, resultReason *model.YKResultReason) {
	for {
		if operDesc == "" {
			operDesc = "总召"
		}
		callTimeout := pt.RedisUtil.GetCALLTimeout()

		// 下发总召命令到采集网关服务（通过MQTT）
		acqCallReqInfo, err := pt.MQTTProducer.SendPWCallRequest(pt.TaskInfo, acqCallReqData)
		if err != nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
			break
		}

		// 等待前置采集服务返回结果
		ykResultReason, err := pt.waitAndgetPWCallRspResult(acqCallReqInfo, callTimeout)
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
}

// waitAndgetPWCallRspResult 等待前置采集服务返回结果
func (pt *PWCallTask) waitAndgetPWCallRspResult(reqInfo *model.AcqPWCallReqInfo, timeout int) (*model.YKResultReason, error) {
	if reqInfo == nil || reqInfo.Data.DeviceId == "" {
		return nil, nil
	}

	// 预留给数采的超时要减去3-5秒左右，因为中间会损耗一些时间
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5 // 超时时间不能小于5秒
	}

	timeoutMs := timeout * 1000 // 超时时间(毫秒)

	// 轮询等待结果的逻辑
	taskId := reqInfo.TaskID
	rspCode := getRspCode(reqInfo.Code)
	startTime := time.Now()

	for {
		// 检查是否超时
		if time.Since(startTime).Milliseconds() >= int64(timeoutMs) {
			return &model.YKResultReason{
				Reason:   "等待采集服务返回结果超时",
				YKResult: model.YKRspResultTimeout,
			}, nil
		}

		// 从Redis获取结果
		result, err := pt.RedisUtil.GetPWUpAcqRspResult(conf.RedisKeyPwcallAcqRspResult, taskId)
		if err != nil {
			log.Printf("获取总召结果失败: %v", err)
		} else if result != nil {
			// 找到结果，判断是否成功
			if result.Code == rspCode && result.Result == conf.YKRspResultSuccess {
				// 成功，解析返回数据
				pt.setPWCallReqDataResult(result.Data)
				return &model.YKResultReason{
					Reason:   "",
					YKResult: model.YKRspResultSuccess,
				}, nil
			} else {
				// 失败
				pt.setPWCallReqDataResult(result.Data)
				return &model.YKResultReason{
					Reason:   result.Reason,
					YKResult: model.YKRspResultFailed,
				}, nil
			}
		}

		// 短暂休眠后继续轮询
		time.Sleep(100 * time.Millisecond)
	}
}

// setPWCallReqDataResult 设置总召请求数据结果
func (pt *PWCallTask) setPWCallReqDataResult(data string) {
	if data == "" {
		log.Printf("data 为空！")
		return
	}
	if pt.TaskInfo == nil {
		log.Printf("taskInfo 为空！")
		return
	}
	var pwCallRspData model.PWCallRspData
	err := json.Unmarshal([]byte(data), &pwCallRspData)
	if err != nil {
		log.Printf("将总召'data'结果消息转换成对象 'PWCallRspData' 失败！%v", err)
		return
	}
	callReqData, ok := pt.TaskInfo.PwBaseData.(model.PWCallReqData)
	if !ok {
		log.Printf("taskInfo.PwBaseData 类型转换失败")
		return
	}
	if callReqData.DeviceId == pwCallRspData.DeviceId {
		callReqData.Paras = pwCallRspData.Paras
		pt.TaskInfo.PwBaseData = callReqData
	}
}

// getRspCode 获取响应码
func getRspCode(code string) string {
	if len(code) > 3 && code[len(code)-3:] == "Req" {
		return code[:len(code)-3] + "Rsp"
	}
	return code
}
