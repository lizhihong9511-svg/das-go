package service

import (
	"log"
	"time"

	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

// BatchYKItem 批量同发任务中单个 mrid 的上下文（mrid + 遥控配置）
type BatchYKItem struct {
	Data  model.CtrlReqData
	YKCfg *model.TScadaYk
}

// BatchCtrlTask 批量同发遥控任务（单阶段：1 条 MQTT 含 N 个 mrid）
// 适用于：同 BatchGroupID 的多 mrid 需要同时到达数采（≤20ms 间隔，由数采内部定时器控制执行间隔）
// 与逐点下发的区别：
//   - 逐点：每个 mrid 独立 Task + 独立 MQTT 消息（受 worker 调度延迟影响，无法保证 ≤20ms 间隔）
//   - 批量：1 个 Task + 1 条 MQTT 消息（Data 字段含 N 个 mrid），保证同一时刻到达数采
//
// 适用场景：
//   - 对应单阶段遥控：Select（预置）/ Execute（执行）/ Cancel（取消）
//   - 不适用于 DirectCtrl（预置+执行两步制），后者由 BatchDirectCtrlTask 处理
type BatchCtrlTask struct {
	BaseTask
}

// NewBatchCtrlTask 创建批量同发遥控任务
func NewBatchCtrlTask() *BatchCtrlTask {
	task := &BatchCtrlTask{}
	task.SetRunStatus(model.YKTaskRunStatusNotstart)
	return task
}

// Run 执行任务：1 条 MQTT 同时下发整组 mrid
func (bct *BatchCtrlTask) Run() {
	if bct.TaskInfo == nil {
		log.Println("BatchCtrlTask: TaskInfo is nil!")
		return
	}

	if len(bct.TaskInfo.BatchYKData) == 0 {
		log.Println("BatchCtrlTask: BatchYKData is empty!")
		return
	}

	bct.SetRunStatus(model.YKTaskRunStatusDoing)

	resultReason := model.NewYKResultReason()
	defer bct.CleanupBatchAfterTask(resultReason)

	operDesc := bct.GetOperDesc()
	log.Printf("@@@@@开始执行【批量%s】任务，组ID=%s，组内点数=%d@@@@@",
		operDesc, bct.TaskInfo.BatchGroupID, len(bct.TaskInfo.BatchYKData))

	// 1. 参数检查
	if !bct.CheckParameters() {
		log.Printf("批量遥控参数异常, 任务信息=%+v", bct.TaskInfo)
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "批量遥控参数异常"
		bct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bct.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 2. 验证整组 mrid 都能查到遥控配置（任一失败则整组不下发）
	items := make([]BatchYKItem, 0, len(bct.TaskInfo.BatchYKData))
	for _, data := range bct.TaskInfo.BatchYKData {
		ykCfg, err := bct.RedisUtil.GetTScadaYk(data.MRID)
		if err != nil || ykCfg == nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "遥控配置缺失: mrid=" + data.MRID
			bct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
			bct.SetRunStatus(model.YKTaskRunStatusEnd)
			return
		}
		items = append(items, BatchYKItem{Data: data, YKCfg: ykCfg})
	}

	// 3. 保存整组"请求"操作记录（请求发起时立即记录）
	bct.saveBatchRecordsByResult(items, nil)

	// 4. 组装 1 条 MQTT 含整组 mrid，同时下发到数采
	acqDataList := make([]model.AcqYKReqData, 0, len(items))
	for _, it := range items {
		acqDataList = append(acqDataList, model.AcqYKReqData{
			MRID:  it.YKCfg.MRID,
			Value: int(it.Data.Value),
			Type:  it.Data.Type,
		})

		// 清空旧的数采响应结果
		// 按 taskId 区分的精确键 + 旧键一并清理
		if bct.RedisUtil != nil {
			if bct.TaskInfo.TaskID != "" {
				if err := bct.RedisUtil.DelYKAcqRspResultByMRIDAndTaskID(it.YKCfg.MRID, bct.TaskInfo.TaskID); err != nil {
					log.Printf("删除旧的遥控结果(taskId键)失败, mrid=%s, taskId=%s, error: %v",
						it.YKCfg.MRID, bct.TaskInfo.TaskID, err)
				}
			}
			// 兼容旧键
			oldResult, _ := bct.RedisUtil.GetYKAcqRspResult(it.YKCfg.MRID)
			if oldResult != nil {
				key := conf.RedisKeyYkAcqRspResult + ":" + it.YKCfg.MRID
				if err := bct.RedisUtil.Del(key); err != nil {
					log.Printf("删除旧的遥控结果失败, key: %s, error: %v", key, err)
				}
			}
		}
	}

	acqReqInfo := &model.AcqCtrlReqInfo{
		Code:   bct.TaskInfo.Code,
		Time:   time.Now().UnixMilli(),
		TaskID: bct.TaskInfo.TaskID,
		Data:   acqDataList,
	}

	if err := bct.MQTTProducer.SendYKRequest(acqReqInfo); err != nil {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = operDesc + " 失败！原因：MQTT发送失败: " + err.Error()
		bct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bct.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	log.Printf("批量%s 命令已下发到采集服务(1条MQTT), 组ID=%s, TaskID=%s, 命令内容=%+v",
		operDesc, bct.TaskInfo.BatchGroupID, bct.TaskInfo.TaskID, acqReqInfo)

	// 5. 同步等待整组响应（数采响应由 acq_service.handleYKResponse 按 mrid 写入 Redis）
	phaseResults := bct.waitBatchResults(acqReqInfo, bct.TaskInfo.Timeout, items, resultReason)

	// 6. 返回操作结果给界面
	if bct.GetRunStatus() == model.YKTaskRunStatusDoing {
		bct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bct.SetRunStatus(model.YKTaskRunStatusEnd)
	}

	// 7. 保存整组"结果"操作记录（按每个 mrid 的实际响应逐点落库，避免整组共用同一结果）
	bct.saveBatchRecordsByResult(items, phaseResults)
}

// waitBatchResults 同步等待整组 mrid 的数采响应，返回 map[mrid]AcqCtrlRspResult
// 数采响应由 acq_service.handleYKResponse 按 mrid 写入 t_tmp_yk_acq_rsp_result:{mrid}，
// 因此本方法只需逐点轮询该 Redis key 即可；未收到的 mrid 不会出现在返回结果中。
func (bct *BatchCtrlTask) waitBatchResults(reqInfo *model.AcqCtrlReqInfo, timeout int, items []BatchYKItem, resultReason *model.YKResultReason) map[string]*model.AcqCtrlRspResult {
	results := make(map[string]*model.AcqCtrlRspResult, len(items))
	if reqInfo == nil || len(reqInfo.Data) == 0 {
		return results
	}

	// 预留数采超时减 5s（参照 ctrl_task.go:202-206）
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5
	}
	timeoutMs := timeout * 1000

	startTime := time.Now()
	sleepMs := 100
	const maxSleepMs = 1000

	received := make(map[string]bool, len(items))

	for {
		if time.Since(startTime).Milliseconds() >= int64(timeoutMs) {
			resultReason.YKResult = model.YKRspResultTimeout
			resultReason.Reason = "等待批量遥控结果超时"
			return results
		}

		allDone := true
		allSuccess := true

		for _, it := range items {
			if received[it.YKCfg.MRID] {
				continue
			}
			// 按 mrid+taskId 精确获取,避免批量同发中不同任务的应答互相覆盖
			rspResult, err := bct.RedisUtil.GetYKAcqRspResultByMRIDAndTaskID(it.YKCfg.MRID, reqInfo.TaskID)
			if err != nil || rspResult == nil {
				allDone = false
				continue
			}
			received[it.YKCfg.MRID] = true
			results[it.YKCfg.MRID] = rspResult
			if rspResult.Result != conf.YKRspResultSuccess {
				allSuccess = false
			}
		}

		if allDone {
			if allSuccess {
				resultReason.YKResult = model.YKRspResultSuccess
				resultReason.Reason = "批量遥控全部成功"
			} else {
				resultReason.YKResult = model.YKRspResultFailed
				resultReason.Reason = "批量遥控部分失败"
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

// saveBatchRecordsByResult 按每个 mrid 的实际数采响应结果逐点保存操作记录
//   - results == nil：保存【请求】记录（result = 请求）
//   - results != nil：保存【结果】记录，缺失响应的 mrid 记为超时
func (bt *BaseTask) saveBatchRecordsByResult(items []BatchYKItem, results map[string]*model.AcqCtrlRspResult) {
	for _, it := range items {
		var rspResult *model.YKResultReason
		if results != nil {
			rspResult = model.NewYKResultReason()
			if rsp, ok := results[it.YKCfg.MRID]; ok {
				rspResult.YKResult = model.YKRspResult(rsp.Result)
				rspResult.Reason = rsp.Reason
			} else {
				rspResult.YKResult = model.YKRspResultTimeout
				rspResult.Reason = "未收到数采响应"
			}
		}
		bt.SaveYKRecord(bt.genBatchYKRecordInfo(it.YKCfg, rspResult, it.Data))
	}
}

// genBatchYKRecordInfo 生成批量遥控中单个 mrid 的操作记录
// 挂载在 BaseTask 上（不依赖 *BatchCtrlTask 实例），便于 BatchCtrlTask / BatchDirectCtrlTask 复用。
// 实现：临时把 TaskInfo.YKData 指向当前 mrid 的 data，复用 GenYKRecordInfo 的完整字段填充逻辑后再还原，
// 避免重复实现 操作类型 / 设备关联 / 操作内容 等逻辑而与单点下发产生偏差。
func (bt *BaseTask) genBatchYKRecordInfo(ykCfg *model.TScadaYk, ykRspResult *model.YKResultReason, data model.CtrlReqData) *model.THistoryOperate {
	if bt == nil || bt.TaskInfo == nil {
		return nil
	}
	origin := bt.TaskInfo.YKData
	bt.TaskInfo.YKData = data
	defer func() { bt.TaskInfo.YKData = origin }()
	return bt.GenYKRecordInfo(ykCfg, ykRspResult)
}

// CleanupBatchAfterTask 批量任务执行后的清理操作（按每个 mrid 清理）
// 复用 BaseTask.CleanupAfterTask 的语义：
//   - 非预置（Execute/Cancel）：移除任务队列 + 清除锁定
//   - 预置失败：移除任务队列 + 清除锁定
//   - 预置成功：保留锁定（等待 Execute）
func (bct *BatchCtrlTask) CleanupBatchAfterTask(resultReason *model.YKResultReason) {
	if bct.TaskInfo == nil {
		return
	}
	for _, data := range bct.TaskInfo.BatchYKData {
		mrid := data.MRID
		ykType := bct.TaskInfo.YKType

		if ykType != model.Select {
			if bct.TaskManager != nil {
				bct.TaskManager.RemoveYKTaskByMRID(mrid)
			}
			if bct.PointLocker != nil {
				bct.PointLocker.DelLockInfo(mrid)
			}
		} else {
			// 预置：仅失败时清理
			if resultReason == nil || resultReason.YKResult != model.YKRspResultSuccess {
				if bct.TaskManager != nil {
					bct.TaskManager.RemoveYKTaskByMRID(mrid)
				}
				if bct.PointLocker != nil {
					bct.PointLocker.DelLockInfo(mrid)
				}
			}
		}
	}
}

// 编译期断言：BatchCtrlTask 必须实现 YKTask 接口
var _ YKTask = (*BatchCtrlTask)(nil)
