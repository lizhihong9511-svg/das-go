package service

import (
	"fmt"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"time"
)

// CtrlTask 遥控任务抽象基类
type CtrlTask struct {
	BaseTask
	// 子类可注入的扩展函数（Go 不支持 Java 式的动态方法分派，需用函数指针实现模板方法模式）
	doBeforeFunc      func(ykCfg *model.TScadaYk, resultReason *model.YKResultReason)
	doAfterFunc       func(ykCfg *model.TScadaYk, resultReason *model.YKResultReason)
	checkYkResultFunc func(ykCfg *model.TScadaYk, resultReason *model.YKResultReason)
}

// NewCtrlTask 创建新的遥控任务
func NewCtrlTask() *CtrlTask {
	task := &CtrlTask{}
	task.SetRunStatus(model.YKTaskRunStatusNotstart)
	return task
}

// DoBefore 执行任务前的操作
func (ct *CtrlTask) DoBefore(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("DoBefore not implemented for this task type")
}

// DoAfter 执行任务后的操作
func (ct *CtrlTask) DoAfter(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("DoAfter not implemented for this task type")
}

// CheckYkResult 遥控执行完后检查判断遥控结果是否真的成功
func (ct *CtrlTask) CheckYkResult(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	log.Printf("CheckYkResult not implemented for this task type")
}

// DoTask 执行任务
func (ct *CtrlTask) DoTask(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) bool {
	if ykCfg == nil {
		log.Printf("DoTask 失败: ykCfg 为空")
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "遥控配置为空，无法执行任务"
		return false
	}
	if resultReason == nil {
		log.Printf("DoTask 失败: resultReason 为空")
		return false
	}

	// 执行任务前的操作（优先使用子类注入的函数）
	if ct.doBeforeFunc != nil {
		ct.doBeforeFunc(ykCfg, resultReason)
	} else {
		ct.DoBefore(ykCfg, resultReason)
	}
	if resultReason.YKResult != model.YKRspResultSuccess {
		return false
	}

	// 执行任务逻辑
	for {
		// 检查是否挂牌且牌禁止控制操作
		ct.checkTagRights(ykCfg, resultReason)
		if resultReason.YKResult != model.YKRspResultSuccess {
			break
		}

		operDesc := ct.GetOperDesc()

		/*操作记录存入数据库*/
		ykRecordInfo := ct.GenYKRecordInfo(ykCfg, nil)
		if ykRecordInfo != nil {
			ret := ct.SaveYKRecord(ykRecordInfo)
			if !ret {
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = "保存操作记录失败！将不继续进行 " + operDesc + " 操作！"
				break
			}
		}

		// 发送遥控请求到采集服务（通过MQTT）
		acqYKReqInfo, err := ct.sendYKRequest(ykCfg)
		if err != nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
			break
		}

		// 等待采集服务返回结果
		ykResultReason, err := ct.waitAndgetYKRspResult(acqYKReqInfo, ct.TaskInfo.Timeout)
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

		// 检查遥控结果（优先使用子类注入的函数）
		if ct.checkYkResultFunc != nil {
			ct.checkYkResultFunc(ykCfg, resultReason)
		} else {
			ct.CheckYkResult(ykCfg, resultReason)
		}

		/*操作结果存入到数据库*/
		ykResultRecordInfo := ct.GenYKRecordInfo(ykCfg, resultReason)
		if ykResultRecordInfo != nil {
			ret := ct.SaveYKRecord(ykResultRecordInfo)
			if !ret {
				if resultReason.YKResult == model.YKRspResultSuccess {
					resultReason.Reason = operDesc + "成功,但保存操作结果失败！"
				} else {
					resultReason.Reason = operDesc + "失败,且保存操作结果失败！"
				}
			}
		}

		break
	}

	/*执行任务后的操作（优先使用子类注入的函数）*/
	if ct.doAfterFunc != nil {
		ct.doAfterFunc(ykCfg, resultReason)
	} else {
		ct.DoAfter(ykCfg, resultReason)
	}

	return resultReason.YKResult == model.YKRspResultSuccess
}

// sendYKRequest 发送遥控请求到采集服务
func (ct *CtrlTask) sendYKRequest(ykCfg *model.TScadaYk) (*model.AcqCtrlReqInfo, error) {
	if ykCfg == nil {
		return nil, fmt.Errorf("遥控配置为空，无法发送遥控请求")
	}
	if ct.TaskInfo == nil {
		return nil, fmt.Errorf("任务信息为空，无法发送遥控请求")
	}

	// 清空内存库中采集服务响应的遥控结果，以便后续存放采集服务响应的遥控结果
	key := conf.RedisKeyYkAcqRspResult + ":" + ykCfg.MRID
	// 检查key是否存在，存在则删除
	if ct.RedisUtil != nil {
		// 尝试获取该key，如果存在则删除
		oldResult, _ := ct.RedisUtil.GetYKAcqRspResult(ykCfg.MRID)
		if oldResult != nil {
			// key存在，删除它
			if err := ct.RedisUtil.Del(key); err != nil {
				log.Printf("删除旧的遥控结果失败, key: %s, error: %v", key, err)
			} else {
				log.Printf("已清空旧的遥控结果, key: %s", key)
			}
		}
	}

	// 组装下发到采集服务的请求数据
	var ykBaseData model.CtrlReqData
	if ct.TaskInfo.IsTwoYk { // 双遥控点
		ykBaseData = ct.TaskInfo.TwoYkData
	} else { // 普通遥控点
		ykBaseData = ct.TaskInfo.YKData
	}

	reqInfo := &model.AcqCtrlReqInfo{
		Code:   ct.TaskInfo.Code, // 应该是YK_REQ
		Time:   time.Now().UnixMilli(),
		TaskID: ct.TaskInfo.TaskID,
		Data: []model.AcqYKReqData{
			{
				MRID:  ykCfg.MRID,
				Type:  ykBaseData.Type,
				Value: int(ykBaseData.Value),
			},
		},
	}

	// 通过MQTT发送请求
	err := ct.MQTTProducer.SendYKRequest(reqInfo)
	if err != nil {
		return nil, err
	}

	log.Printf("'%s' 命令已下发到采集服务(通过MQTT), 任务ID: %s, mrid=%s",
		ct.GetOperDesc(), ct.TaskInfo.TaskID, ykCfg.MRID)

	return reqInfo, nil
}

// waitAndgetYKRspResult 等待采集服务返回结果
func (ct *CtrlTask) waitAndgetYKRspResult(reqInfo *model.AcqCtrlReqInfo, timeout int) (*model.YKResultReason, error) {
	if reqInfo == nil {
		return nil, nil
	}
	if len(reqInfo.Data) == 0 {
		return nil, nil
	}

	// 预留给数采的超时要减去3-5秒左右，因为中间会损耗一些时间
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5 // 超时时间不能小于5秒
	}

	timeoutMs := timeout * 1000 // 超时时间(毫秒)

	// 等待结果的逻辑
	mrid := reqInfo.Data[0].MRID
	// 在这里应该轮询Redis获取结果，直到超时或获取到结果
	startTime := time.Now()
	sleepMs := 100          // 初始轮询间隔 100ms
	const maxSleepMs = 1000 // 最大轮询间隔 1s
	for {
		// 检查是否超时
		if time.Since(startTime).Milliseconds() >= int64(timeoutMs) {
			return &model.YKResultReason{
				Reason:   "等待采集服务返回结果超时",
				YKResult: model.YKRspResultTimeout,
			}, nil
		}

		// 从Redis获取结果
		// 按 mrid+taskId 精确获取,避免同 mrid 并发操作的应答互相覆盖;
		// 内部会自动 fallback 到按 mrid 的旧键,兼容历史数据
		result, err := ct.RedisUtil.GetYKAcqRspResultByMRIDAndTaskID(mrid, reqInfo.TaskID)
		if err != nil {
			log.Printf("获取遥控结果失败: %v", err)
		} else if result != nil {
			// 找到结果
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

		// 轮询间隔逐步增大，减少高频轮询对 Redis 的压力
		time.Sleep(time.Duration(sleepMs) * time.Millisecond)
		if sleepMs < maxSleepMs {
			sleepMs *= 2
			if sleepMs > maxSleepMs {
				sleepMs = maxSleepMs
			}
		}
	}
}

// checkTagRights 检查挂牌权限
func (ct *CtrlTask) checkTagRights(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) {
	// 调用BaseTask中的实现
	ct.CheckTagRights(ykCfg, resultReason)
}

// sendToGWProxy 发送结果到网关代理
func (ct *CtrlTask) sendToGWProxy(result model.YKRspResult, reason string) {
	ct.SendToGWProxy(result, reason)
}
