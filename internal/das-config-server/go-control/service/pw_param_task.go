package service

import (
	"encoding/json"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"time"
)

// PWParamTask 配网参数任务
type PWParamTask struct {
	BaseTask
}

// NewPWParamTask 创建新的参数任务
func NewPWParamTask() *PWParamTask {
	return &PWParamTask{
		BaseTask: BaseTask{
			RunStatus: model.YKTaskRunStatusNotstart,
		},
	}
}

// Run 执行任务
func (pt *PWParamTask) Run() {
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

		paramReqData, ok := pt.TaskInfo.PwBaseData.(model.PWParamReqData)
		if !ok {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "参数请求数据类型转换失败"
			break
		}

		// 根据设备ID，查出设备所属RTU号
		equipment, err := pt.RedisUtil.GetTBaseEquipment(paramReqData.DeviceId)
		if err != nil || equipment == nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "未找到关联设备(" + paramReqData.DeviceId + ")！将不继续进行 " + operDesc + " 操作！"
			break
		}
		if equipment.RtuMrid == "" {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "未找到设备(" + paramReqData.DeviceId + ")所关联RTU！将不继续进行 " + operDesc + " 操作！"
			break
		}

		acqParamReqData := model.AcqPWParamReqData{
			DeviceId:   paramReqData.DeviceId,
			RtuId:      equipment.RtuMrid,
			Area:       paramReqData.Area,
			IsActivate: paramReqData.IsActivate,
			Paras:      paramReqData.Paras,
		}
		log.Printf("正在进行配网参数相关请求...%+v", acqParamReqData)

		// 开始配网参数相关请求
		pt.startPWParamReq(&acqParamReqData, operDesc, resultReason)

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

// startPWParamReq 开始配网参数相关请求
func (pt *PWParamTask) startPWParamReq(acqParamReqData *model.AcqPWParamReqData, operDesc string, resultReason *model.YKResultReason) {
	for {
		if operDesc == "" {
			operDesc = "参数操作"
		}
		callTimeout := pt.RedisUtil.GetCALLTimeout()

		// 下发参数命令到采集网关服务（通过MQTT）
		acqParamReqInfo, err := pt.MQTTProducer.SendPWParamRequest(pt.TaskInfo, acqParamReqData)
		if err != nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
			break
		}

		// 等待前置采集服务返回结果
		ykResultReason, err := pt.waitAndgetPWParamRspResult(acqParamReqInfo, callTimeout)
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

// waitAndgetPWParamRspResult 等待前置采集服务返回结果
func (pt *PWParamTask) waitAndgetPWParamRspResult(reqInfo *model.AcqPWParamReqInfo, timeout int) (*model.YKResultReason, error) {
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
		result, err := pt.RedisUtil.GetPWUpAcqRspResult(conf.RedisKeyPwparamAcqRspResult, taskId)
		if err != nil {
			log.Printf("获取参数结果失败: %v", err)
		} else if result != nil {
			// 找到结果，判断是否成功
			if result.Code == rspCode && result.Result == conf.YKRspResultSuccess {
				// 成功，解析返回数据
				pt.setPWParamReqDataResult(result.Data)
				return &model.YKResultReason{
					Reason:   "",
					YKResult: model.YKRspResultSuccess,
				}, nil
			} else {
				// 失败
				pt.setPWParamReqDataResult(result.Data)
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

// setPWParamReqDataResult 设置参数请求数据结果
func (pt *PWParamTask) setPWParamReqDataResult(data string) {
	if data == "" {
		log.Printf("data 为空！")
		return
	}
	if pt.TaskInfo == nil {
		log.Printf("taskInfo 为空！")
		return
	}
	var pwParamRspData model.PWParamRspData
	err := json.Unmarshal([]byte(data), &pwParamRspData)
	if err != nil {
		log.Printf("将参数'data'结果消息转换成对象 'PWParamRspData' 失败！%v", err)
		return
	}
	paramReqData, ok := pt.TaskInfo.PwBaseData.(model.PWParamReqData)
	if !ok {
		log.Printf("taskInfo.PwBaseData 类型转换失败")
		return
	}
	if paramReqData.DeviceId == pwParamRspData.DeviceId {
		paramReqData.Paras = pwParamRspData.Paras
		paramReqData.Area = pwParamRspData.Area
		paramReqData.IsActivate = pwParamRspData.IsActivate
		pt.TaskInfo.PwBaseData = paramReqData
	}
}
