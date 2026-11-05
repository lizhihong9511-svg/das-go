package service

import (
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"strconv"
	"strings"
	"time"
)

// SetpointTask 设点任务
type SetpointTask struct {
	BaseTask
}

// NewSetpointTask 创建新的设点任务
func NewSetpointTask() *SetpointTask {
	task := &SetpointTask{}
	task.SetRunStatus(model.YKTaskRunStatusNotstart)
	return task
}

// Run 执行设点任务
func (st *SetpointTask) Run() {
	if st.TaskInfo == nil {
		log.Println("TaskInfo is nil!")
		return
	}

	// 批量同发：同 BatchGroupID 的多个 mrid 合并为 1 条 MQTT 同时下发（满足 ≤20ms 间隔）
	if len(st.TaskInfo.BatchYKData) > 0 {
		st.runBatch()
		return
	}

	st.runSingle()
}

// runSingle 执行单点设点任务（原有逐点下发逻辑）
func (st *SetpointTask) runSingle() {
	mrid := st.TaskInfo.YKData.MRID
	st.SetRunStatus(model.YKTaskRunStatusDoing)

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
		st.SetRunStatus(model.YKTaskRunStatusEnd)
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
			st.SetRunStatus(model.YKTaskRunStatusEnd)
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
		st.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}
	if setCfg == nil {
		errMsg := operDesc + "失败！从内存库获取【设点】配置信息失败！唯一标志（mrid）：" + mrid
		log.Printf("%s, 任务信息=%+v", errMsg, st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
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
	if st.GetRunStatus() == model.YKTaskRunStatusDoing {
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", st.TaskInfo)
	}
}

// sendSetpointRequest 发送设点请求到采集服务
func (st *SetpointTask) sendSetpointRequest(setCfg *model.TScadaSet) (*model.AcqSetpointReqInfo, error) {
	// 清空内存库中采集服务响应的设点结果
	st.clearAcqRspResult(setCfg.MRID)

	// 组装下发到采集服务的请求数据（按Type填入对应值字段，与Java端对齐）
	reqData := st.buildAcqSetpointReqData(setCfg.MRID, st.TaskInfo.YKData)

	return st.MQTTProducer.SendSetpointRequest(st.TaskInfo, []model.AcqSetpointReqData{reqData})
}

// buildAcqSetpointReqData 组装单个 mrid 的下发数据（按 Type 填入对应值字段，与 Java 端对齐）
func (st *SetpointTask) buildAcqSetpointReqData(mrid string, data model.CtrlReqData) model.AcqSetpointReqData {
	reqData := model.AcqSetpointReqData{
		MRID: mrid,
		Type: data.Type,
	}
	switch data.Type {
	case 0:
		reqData.DecValue = data.Value
	case 1:
		reqData.IntValue = int(data.Value)
	case 2:
		reqData.FloatValue = float32(data.Value)
	case 3:
		reqData.StrValue = strconv.FormatFloat(data.Value, 'f', -1, 64)
	}
	return reqData
}

// clearAcqRspResult 清空内存库中该 mrid 上一次的采集服务设点结果，避免读到脏数据
// 同时清理按 taskId 的精确键(避免并发操作覆盖错乱)和旧键(兼容历史数据)
func (st *SetpointTask) clearAcqRspResult(mrid string) {
	if st.RedisUtil == nil {
		return
	}
	taskId := st.TaskInfo.TaskID

	// 1) 清理按 taskId 的精确键
	if taskId != "" {
		if err := st.RedisUtil.DelYKAcqRspResultByMRIDAndTaskID(mrid, taskId); err != nil {
			log.Printf("删除旧的设点结果(taskId键)失败, mrid=%s, taskId=%s, error: %v", mrid, taskId, err)
		}
	}

	// 2) 兼容旧键(按 mrid)也清理,防止历史脏数据
	oldResult, _ := st.RedisUtil.GetYKAcqRspResult(mrid)
	if oldResult == nil {
		return
	}
	key := conf.RedisKeyYkAcqRspResult + ":" + mrid
	if err := st.RedisUtil.Del(key); err != nil {
		log.Printf("删除旧的设点结果失败, key: %s, error: %v", key, err)
	} else {
		log.Printf("已清空旧的设点结果, key: %s", key)
	}
}

// runBatch 执行批量同发设点任务
// 同 BatchGroupID 的 N 个 mrid 装进 1 条 MQTT 同时下发到数采，再逐点等待响应。
// 结果处理：逐点写 t_history_operate；统一结果通过 sendToGWProxy 下发，
// 由 RspInfoFactory 按 BatchYKData 展开为 N 条响应，从而让前端推送与同步接口都能逐点拿到结果。
func (st *SetpointTask) runBatch() {
	st.SetRunStatus(model.YKTaskRunStatusDoing)

	resultReason := model.NewYKResultReason()
	defer st.CleanupAfterTask(resultReason)

	operDesc := st.GetOperDesc()
	log.Printf("@@@@@开始执行【%s】任务(批量同发, 组ID=%s, 组内点数=%d)@@@@@",
		operDesc, st.TaskInfo.BatchGroupID, len(st.TaskInfo.BatchYKData))

	// 检查参数
	if !st.CheckParameters() {
		log.Printf("检查出参数异常,请查看后端服务是否正常启动！ 任务信息=%+v", st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "检查出参数异常,请查看后端服务是否正常启动！"
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 逐点校验设点配置：配置缺失的点不下发，但不阻塞其余点（记录中标记为失败）
	items := make([]BatchSetpointItem, 0, len(st.TaskInfo.BatchYKData))
	acqReqDataList := make([]model.AcqSetpointReqData, 0, len(st.TaskInfo.BatchYKData))
	for _, data := range st.TaskInfo.BatchYKData {
		setCfg, err := st.RedisUtil.GetTScadaSet(data.MRID)
		if err != nil || setCfg == nil {
			log.Printf("批量同发设点跳过下发：从内存库获取设点配置信息失败！mrid=%s, err=%v", data.MRID, err)
			items = append(items, BatchSetpointItem{Data: data})
			continue
		}
		items = append(items, BatchSetpointItem{Data: data, SetCfg: setCfg})
		acqReqDataList = append(acqReqDataList, st.buildAcqSetpointReqData(setCfg.MRID, data))
	}

	if len(acqReqDataList) == 0 {
		errMsg := operDesc + "失败！从内存库获取【设点】配置信息失败！组ID：" + st.TaskInfo.BatchGroupID
		log.Printf("%s, 任务信息=%+v", errMsg, st.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = errMsg
		st.saveBatchSetpointRecords(items, nil)
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 操作记录存入数据库（逐点落"请求"记录），并清空每个 mrid 上一次的设点结果
	for _, it := range items {
		st.SaveYKRecord(st.genBatchSetpointRecordInfo(it.Data, nil))
		if it.SetCfg != nil {
			st.clearAcqRspResult(it.SetCfg.MRID)
		}
	}

	// 1 条 MQTT 含整组 mrid，同时下发到数采
	acqSetpointReqInfo, err := st.MQTTProducer.SendSetpointRequest(st.TaskInfo, acqReqDataList)
	if err != nil {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = operDesc + " 失败！原因：" + err.Error()
		st.saveBatchSetpointRecords(items, nil)
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	log.Printf("批量%s 命令已下发到采集服务(1条MQTT), 组ID=%s, TaskID=%s, 点数=%d",
		operDesc, st.TaskInfo.BatchGroupID, st.TaskInfo.TaskID, len(acqReqDataList))

	// 同步等待整组响应
	results := st.waitBatchSetpointResults(acqSetpointReqInfo, st.TaskInfo.Timeout, items, resultReason)

	// 逐点保存"结果"操作记录
	st.saveBatchSetpointRecords(items, results)

	// 返回操作结果给界面
	if st.GetRunStatus() == model.YKTaskRunStatusDoing {
		st.sendToGWProxy(resultReason.YKResult, resultReason.Reason)
		st.SetRunStatus(model.YKTaskRunStatusEnd)
	} else {
		log.Printf("任务运行结果被定时器设置为已超时(任务)! 任务信息=%+v", st.TaskInfo)
	}
}

// BatchSetpointItem 批量同发设点中单个 mrid 的上下文（mrid + 设点配置）
type BatchSetpointItem struct {
	Data   model.CtrlReqData
	SetCfg *model.TScadaSet
}

// waitBatchSetpointResults 同步等待整组 mrid 的采集服务响应
// 数采响应按 mrid 写入 t_tmp_yk_acq_rsp_result:{mrid}，因此逐点轮询该 key 即可；
// 未收到的 mrid 不会出现在返回结果中。同时按整组情况汇总 resultReason。
func (st *SetpointTask) waitBatchSetpointResults(reqInfo *model.AcqSetpointReqInfo, timeout int, items []BatchSetpointItem, resultReason *model.YKResultReason) map[string]*model.AcqCtrlRspResult {
	results := make(map[string]*model.AcqCtrlRspResult, len(items))
	if reqInfo == nil || len(reqInfo.Data) == 0 {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "批量设点未下发任何点位"
		return results
	}

	// 预留给数采的超时要减去3-5秒左右
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5
	}
	timeoutMs := int64(timeout) * 1000

	operDesc := st.GetOperDesc()
	startTime := time.Now()
	sleepMs := 100
	const maxSleepMs = 1000

	for {
		if time.Since(startTime).Milliseconds() >= timeoutMs {
			resultReason.YKResult = model.YKRspResultTimeout
			resultReason.Reason = operDesc + " 超时！"
			return results
		}

		allDone := true
		for _, it := range items {
			// 配置缺失的点未下发，无需等待其响应
			if it.SetCfg == nil {
				continue
			}
			mrid := it.SetCfg.MRID
			if _, ok := results[mrid]; ok {
				continue
			}
			// (#10) 改用 mrid+TaskID 精确键:旧键仅按 mrid 索引,并发设点时可能读到其他任务的响应;
			// 数采未写精确键时 getByMRIDAndTaskID 会回退旧键,行为与旧实现一致,无兼容风险
			rspResult, err := st.RedisUtil.GetYKAcqRspResultByMRIDAndTaskID(mrid, reqInfo.TaskID)
			if err != nil {
				log.Printf("获取设点结果失败, mrid=%s, err=%v", mrid, err)
				allDone = false
				continue
			}
			if rspResult == nil {
				allDone = false
				continue
			}
			results[mrid] = rspResult
		}

		if allDone {
			successCount := 0
			failedReasons := make([]string, 0)
			timeoutCount := 0
			for _, it := range items {
				if it.SetCfg == nil {
					failedReasons = append(failedReasons, it.Data.MRID+" 设点配置缺失")
					continue
				}
				rspResult := results[it.SetCfg.MRID]
				switch rspResult.Result {
				case conf.YKRspResultSuccess:
					successCount++
				case conf.YKRspResultTimeout:
					timeoutCount++
				default:
					failedReasons = append(failedReasons, rspResult.Reason)
				}
			}

			switch {
			case len(failedReasons) > 0:
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = operDesc + " 失败！失败点数=" + strconv.Itoa(len(failedReasons)) +
					"/" + strconv.Itoa(len(items)) + ", 原因：" + strings.Join(failedReasons, ";")
			case timeoutCount > 0:
				resultReason.YKResult = model.YKRspResultTimeout
				resultReason.Reason = operDesc + " 超时！超时点数=" + strconv.Itoa(timeoutCount) +
					"/" + strconv.Itoa(len(items))
			default:
				resultReason.YKResult = model.YKRspResultSuccess
				resultReason.Reason = operDesc + " 成功！成功点数=" + strconv.Itoa(successCount) +
					"/" + strconv.Itoa(len(items))
			}
			return results
		}

		time.Sleep(time.Duration(sleepMs) * time.Millisecond)
		if sleepMs < maxSleepMs {
			sleepMs *= 2
			if sleepMs > maxSleepMs {
				sleepMs = maxSleepMs
			}
		}
	}
}

// saveBatchSetpointRecords 逐点保存批量同发设点的操作记录
//   - results == nil：保存【请求】记录
//   - results != nil：保存【结果】记录，缺失响应的 mrid 记为超时，配置缺失的 mrid 记为失败
func (st *SetpointTask) saveBatchSetpointRecords(items []BatchSetpointItem, results map[string]*model.AcqCtrlRspResult) {
	for _, it := range items {
		var rspResult *model.YKResultReason
		if results != nil {
			rspResult = model.NewYKResultReason()
			switch {
			case it.SetCfg == nil:
				rspResult.YKResult = model.YKRspResultFailed
				rspResult.Reason = "从内存库获取设点配置信息失败"
			default:
				if rsp, ok := results[it.SetCfg.MRID]; ok {
					rspResult.YKResult = model.YKRspResult(rsp.Result)
					rspResult.Reason = rsp.Reason
				} else {
					rspResult.YKResult = model.YKRspResultTimeout
					rspResult.Reason = "未收到数采响应"
				}
			}
		}
		st.SaveYKRecord(st.genBatchSetpointRecordInfo(it.Data, rspResult))
	}
}

// genBatchSetpointRecordInfo 生成批量同发设点中单个 mrid 的操作记录
// 复用 genBatchYKRecordInfo 的"临时替换 TaskInfo.YKData"技巧；
// 设点不使用 TScadaYk，因此 ykCfg 传 nil（与单点设点 GenYKRecordInfo(nil, ...) 一致）。
func (st *SetpointTask) genBatchSetpointRecordInfo(data model.CtrlReqData, rspResult *model.YKResultReason) *model.THistoryOperate {
	return st.genBatchYKRecordInfo(nil, rspResult, data)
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

		result, err := st.RedisUtil.GetYKAcqRspResultByMRIDAndTaskID(mrid, reqInfo.TaskID)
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
