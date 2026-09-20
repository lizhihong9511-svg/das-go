package service

import (
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"log"
	"strings"
	"time"
)

// BatchDirectCtrlTask 批量同发直接控制任务（两阶段：批量预置 + 批量执行）
// 适用于：DirectCtrl 类型的批量同发场景（满足 ≤20ms 间隔的预置+执行）
//
// 流程：
//  1. 批量预置：1 条 MQTT 含 N 个 mrid（Type=Select），数采返回整组预置响应
//  2. 检查整组预置结果：任一失败 → 整组不下发执行 + 逆向取消已预置成功的 mrid
//  3. 批量执行：1 条 MQTT 含 N 个 mrid（Type=Execute），数采按 20ms 间隔依次执行
//  4. 同步等待整组执行响应
//
// 与逐点 DirectCtrlTask 的区别：
//   - 逐点：每个 mrid 一个 DirectCtrlTask（预置+执行两步均为单条 MQTT）
//   - 批量：1 个 BatchDirectCtrlTask 处理整组（预置阶段 1 条 MQTT，执行阶段 1 条 MQTT）
type BatchDirectCtrlTask struct {
	BaseTask
}

// NewBatchDirectCtrlTask 创建批量直接控制任务
func NewBatchDirectCtrlTask() *BatchDirectCtrlTask {
	task := &BatchDirectCtrlTask{}
	task.SetRunStatus(model.YKTaskRunStatusNotstart)
	task.BaseTask.IsDirectCtrl = true
	return task
}

// Run 执行批量直接控制（两阶段）
func (bdct *BatchDirectCtrlTask) Run() {
	if bdct.TaskInfo == nil {
		log.Println("BatchDirectCtrlTask: TaskInfo is nil!")
		return
	}
	if len(bdct.TaskInfo.BatchYKData) == 0 {
		log.Println("BatchDirectCtrlTask: BatchYKData is empty!")
		return
	}

	bdct.SetRunStatus(model.YKTaskRunStatusDoing)

	resultReason := model.NewYKResultReason()
	defer bdct.CleanupBatchAfterTask(resultReason)

	log.Printf("@@@@@开始执行【批量直控】任务，组ID=%s，组内点数=%d@@@@@",
		bdct.TaskInfo.BatchGroupID, len(bdct.TaskInfo.BatchYKData))

	// 1. 参数检查
	if !bdct.CheckParameters() {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "批量直控参数异常"
		bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bdct.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 2. 验证整组 mrid 都能查到遥控配置
	items := make([]BatchYKItem, 0, len(bdct.TaskInfo.BatchYKData))
	allSkipSelect := true // 是否整组所有点都配置为 YKControlTypeDirect(2)（跳过预置只执行）
	for _, data := range bdct.TaskInfo.BatchYKData {
		ykCfg, err := bdct.RedisUtil.GetTScadaYk(data.MRID)
		if err != nil || ykCfg == nil {
			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "遥控配置缺失: mrid=" + data.MRID
			bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
			bdct.SetRunStatus(model.YKTaskRunStatusEnd)
			return
		}
		// 特殊情况：YKControlTypeDirect(2) 表示跳过预置只执行,与单点 DirectCtrlTask 行为一致
		if ykCfg.ControlType != int(model.YKControlTypeDirect) {
			allSkipSelect = false
		}
		items = append(items, BatchYKItem{Data: data, YKCfg: ykCfg})
	}
	if allSkipSelect {
		log.Printf("批量直控任务: 检测到整组所有点均为 YKControlTypeDirect(2)（跳过预置只执行）,将跳过批量预置阶段,仅执行批量执行阶段。 组ID=%s, 组内点数=%d",
			bdct.TaskInfo.BatchGroupID, len(items))
	}

	// 3. 阶段1：批量预置（1 条 MQTT 含 N 个 Type=Select 的 mrid）
	//    仅当整组并非全部 YKControlTypeDirect(2) 时执行;否则跳过预置直接进入执行阶段。
	if !allSkipSelect {
		//    使用独立的 TaskID 后缀区分预置和执行两个阶段的响应
		//    保存整组【预置-请求】操作记录（直控预置的"请求/成功"记录按 Java 语义不落库，
		//    由 genBatchYKRecordInfo → GenYKRecordInfo 内部过滤，仅预置异常时才落库）
		bdct.saveBatchPhaseRecords(items, model.Select, nil)
		selectTaskID := bdct.TaskInfo.TaskID + "-select"
		if !bdct.sendBatchPhase(items, selectTaskID, int(model.Select), resultReason) {
			log.Printf("批量预置下发失败, 组ID=%s, 原因=%s", bdct.TaskInfo.BatchGroupID, resultReason.Reason)
			bdct.saveBatchPhaseRecords(items, model.Select, allFailedPhaseResults(items, resultReason.Reason))
			bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
			bdct.SetRunStatus(model.YKTaskRunStatusEnd)
			return
		}

		// 4. 同步等待整组预置响应
		selectResults := bdct.waitBatchPhaseResults(items, selectTaskID, bdct.TaskInfo.Timeout)
		successMRIDs, failedMRIDs := bdct.analyzeBatchPhaseResults(selectResults, items)
		// 保存整组【预置-结果】操作记录（按每个 mrid 的实际响应逐点落库）
		bdct.saveBatchPhaseRecords(items, model.Select, selectResults)
		if len(failedMRIDs) > 0 {
			// 任一预置失败 → 整组不下发执行 + 逆向取消已成功预置的 mrid
			log.Printf("批量预置部分失败, 组ID=%s, 失败=%v, 成功=%v",
				bdct.TaskInfo.BatchGroupID, failedMRIDs, successMRIDs)

			if len(successMRIDs) > 0 {
				log.Printf("开始逆向取消已预置成功的 mrid=%v", successMRIDs)
				bdct.cancelBatchSelected(successMRIDs, items)
			}

			resultReason.YKResult = model.YKRspResultFailed
			resultReason.Reason = "批量预置失败: " + joinMRIDs(failedMRIDs)
			bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
			bdct.SetRunStatus(model.YKTaskRunStatusEnd)
			return
		}

		log.Printf("批量预置全部成功, 组ID=%s, 进入批量执行阶段", bdct.TaskInfo.BatchGroupID)
	} else {
		log.Printf("批量直控任务: 已跳过批量预置阶段(整组 YKControlTypeDirect(2)),直接进入批量执行阶段。 组ID=%s", bdct.TaskInfo.BatchGroupID)
	}

	// 5. 阶段2：批量执行（1 条 MQTT 含 N 个 Type=Execute 的 mrid）
	//    保存整组【执行-请求】操作记录
	bdct.saveBatchPhaseRecords(items, model.Execute, nil)
	executeTaskID := bdct.TaskInfo.TaskID + "-execute"
	if !bdct.sendBatchPhase(items, executeTaskID, int(model.Execute), resultReason) {
		log.Printf("批量执行下发失败, 组ID=%s, 原因=%s", bdct.TaskInfo.BatchGroupID, resultReason.Reason)
		bdct.saveBatchPhaseRecords(items, model.Execute, allFailedPhaseResults(items, resultReason.Reason))
		bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bdct.SetRunStatus(model.YKTaskRunStatusEnd)
		return
	}

	// 6. 同步等待整组执行响应
	executeResults := bdct.waitBatchPhaseResults(items, executeTaskID, bdct.TaskInfo.Timeout)
	_, execFailedMRIDs := bdct.analyzeBatchPhaseResults(executeResults, items)
	// 保存整组【执行-结果】操作记录（按每个 mrid 的实际响应逐点落库）
	bdct.saveBatchPhaseRecords(items, model.Execute, executeResults)

	if len(execFailedMRIDs) > 0 {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = "批量执行失败: " + joinMRIDs(execFailedMRIDs)
	} else {
		resultReason.YKResult = model.YKRspResultSuccess
		resultReason.Reason = "批量直控全部成功"
	}

	// 7. 返回操作结果给界面
	if bdct.GetRunStatus() == model.YKTaskRunStatusDoing {
		bdct.BaseTask.SendToGWProxy(resultReason.YKResult, resultReason.Reason)
		bdct.SetRunStatus(model.YKTaskRunStatusEnd)
	}
}

// sendBatchPhase 下发批量预置或批量执行阶段的 MQTT（1 条消息含 N 个 mrid）
func (bdct *BatchDirectCtrlTask) sendBatchPhase(items []BatchYKItem, taskID string, phaseType int, resultReason *model.YKResultReason) bool {
	operDesc := "预置"
	if phaseType == int(model.Execute) {
		operDesc = "执行"
	}

	acqDataList := make([]model.AcqYKReqData, 0, len(items))
	for _, it := range items {
		acqDataList = append(acqDataList, model.AcqYKReqData{
			MRID:  it.YKCfg.MRID,
			Value: int(it.Data.Value),
			Type:  phaseType,
		})

		// 清空旧的数采响应结果
		// 按 taskId 区分的精确键 + 旧键一并清理
		if bdct.RedisUtil != nil {
			if taskID != "" {
				if err := bdct.RedisUtil.DelYKAcqRspResultByMRIDAndTaskID(it.YKCfg.MRID, taskID); err != nil {
					log.Printf("删除旧的遥控结果(taskId键)失败, mrid=%s, taskId=%s, error: %v",
						it.YKCfg.MRID, taskID, err)
				}
			}
			// 兼容旧键
			oldResult, _ := bdct.RedisUtil.GetYKAcqRspResult(it.YKCfg.MRID)
			if oldResult != nil {
				key := conf.RedisKeyYkAcqRspResult + ":" + it.YKCfg.MRID
				if err := bdct.RedisUtil.Del(key); err != nil {
					log.Printf("删除旧的遥控结果失败, key: %s, error: %v", key, err)
				}
			}
		}
	}

	acqReqInfo := &model.AcqCtrlReqInfo{
		Code:   bdct.TaskInfo.Code,
		Time:   time.Now().UnixMilli(),
		TaskID: taskID,
		Data:   acqDataList,
	}

	if err := bdct.MQTTProducer.SendYKRequest(acqReqInfo); err != nil {
		resultReason.YKResult = model.YKRspResultFailed
		resultReason.Reason = operDesc + " 失败！原因：MQTT发送失败: " + err.Error()
		return false
	}

	log.Printf("批量%s 命令已下发(1条MQTT), 组ID=%s, TaskID=%s, 命令内容=%+v",
		operDesc, bdct.TaskInfo.BatchGroupID, taskID, acqReqInfo)
	return true
}

// waitBatchPhaseResults 同步等待整组 mrid 在指定阶段（预置/执行）的数采响应
// 返回 map[mrid]AcqCtrlRspResult，未收到的 mrid 不在 map 中
func (bdct *BatchDirectCtrlTask) waitBatchPhaseResults(items []BatchYKItem, taskID string, timeout int) map[string]*model.AcqCtrlRspResult {
	result := make(map[string]*model.AcqCtrlRspResult, len(items))

	// 预留数采超时减 5s
	timeout = timeout - 5
	if timeout < 5 {
		timeout = 5
	}
	timeoutMs := timeout * 1000

	startTime := time.Now()
	sleepMs := 100
	const maxSleepMs = 1000

	for {
		if time.Since(startTime).Milliseconds() >= int64(timeoutMs) {
			log.Printf("等待批量结果超时, TaskID=%s", taskID)
			return result
		}

		allDone := true
		for _, it := range items {
			if _, ok := result[it.YKCfg.MRID]; ok {
				continue
			}
			// 按 mrid+taskId 精确获取,避免直接控制批量任务中不同阶段的应答互相覆盖
			rspResult, err := bdct.RedisUtil.GetYKAcqRspResultByMRIDAndTaskID(it.YKCfg.MRID, taskID)
			if err != nil || rspResult == nil {
				allDone = false
				continue
			}
			result[it.YKCfg.MRID] = rspResult
		}

		if allDone {
			return result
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

// analyzeBatchPhaseResults 分析整组响应结果，返回成功/失败 mrid 列表
func (bdct *BatchDirectCtrlTask) analyzeBatchPhaseResults(results map[string]*model.AcqCtrlRspResult, items []BatchYKItem) (successMRIDs []string, failedMRIDs []string) {
	for _, it := range items {
		rsp, ok := results[it.YKCfg.MRID]
		if !ok {
			// 未收到响应视为失败
			failedMRIDs = append(failedMRIDs, it.YKCfg.MRID)
			continue
		}
		if rsp.Result == conf.YKRspResultSuccess {
			successMRIDs = append(successMRIDs, it.YKCfg.MRID)
		} else {
			failedMRIDs = append(failedMRIDs, it.YKCfg.MRID)
		}
	}
	return
}

// cancelBatchSelected 逆向取消已成功预置的 mrid（避免设备处于"预置态"等待执行）
// 采用 1 条 MQTT 含 N 个 Cancel 类型的 mrid 进行批量取消
func (bdct *BatchDirectCtrlTask) cancelBatchSelected(mrids []string, items []BatchYKItem) {
	if len(mrids) == 0 {
		return
	}

	// 构造 items 子集（仅含需取消的 mrid）
	cancelItems := make([]BatchYKItem, 0, len(mrids))
	for _, it := range items {
		for _, mrid := range mrids {
			if it.YKCfg.MRID == mrid {
				cancelItems = append(cancelItems, it)
				break
			}
		}
	}

	cancelTaskID := bdct.TaskInfo.TaskID + "-cancel"
	resultReason := model.NewYKResultReason()
	bdct.sendBatchPhase(cancelItems, cancelTaskID, int(model.Cancel), resultReason)
	log.Printf("批量逆向取消已下发, 组ID=%s, TaskID=%s, 取消数=%d",
		bdct.TaskInfo.BatchGroupID, cancelTaskID, len(cancelItems))

	// 等待逆向取消响应（不阻塞主流程，仅记录）
	bdct.waitBatchPhaseResults(cancelItems, cancelTaskID, bdct.TaskInfo.Timeout)
}

// joinMRIDs 用逗号拼接 mrid 列表（用于失败原因拼接）
func joinMRIDs(mrids []string) string {
	return strings.Join(mrids, ",")
}

// saveBatchPhaseRecords 为整组 mrid 保存某一阶段（预置/执行）的操作记录
//   - results == nil：保存【请求】记录（result = 请求）
//   - results != nil：按每个 mrid 的实际数采响应逐点保存【结果】记录，缺失响应记为超时
//
// 注意：genBatchYKRecordInfo 依赖 TaskInfo.YKType 推导操作类型，而批量直控任务的 YKType 是
// Directctrl（在 GenYKRecordInfo 中没有对应的操作类型，会得到 -1），
// 因此这里临时把 YKType 切换为 Select/Execute，与逐点 DirectCtrlTask 拆分为
// SelectTask + ExecuteTask 的做法保持一致。
func (bdct *BatchDirectCtrlTask) saveBatchPhaseRecords(items []BatchYKItem, phaseType model.YKReqType, results map[string]*model.AcqCtrlRspResult) {
	if bdct.TaskInfo == nil {
		return
	}
	originYKType := bdct.TaskInfo.YKType
	bdct.TaskInfo.YKType = phaseType
	defer func() { bdct.TaskInfo.YKType = originYKType }()

	bdct.BaseTask.saveBatchRecordsByResult(items, results)
}

// allFailedPhaseResults 构造整组失败结果，用于下发失败时补记结果记录
func allFailedPhaseResults(items []BatchYKItem, reason string) map[string]*model.AcqCtrlRspResult {
	results := make(map[string]*model.AcqCtrlRspResult, len(items))
	for _, it := range items {
		results[it.YKCfg.MRID] = &model.AcqCtrlRspResult{
			MRID:   it.YKCfg.MRID,
			Result: conf.YKRspResultFailed,
			Reason: reason,
		}
	}
	return results
}

// CleanupBatchAfterTask 批量直控任务执行后的清理（按每个 mrid 清理，复用 BaseTask 语义）
func (bdct *BatchDirectCtrlTask) CleanupBatchAfterTask(resultReason *model.YKResultReason) {
	if bdct.TaskInfo == nil {
		return
	}
	for _, data := range bdct.TaskInfo.BatchYKData {
		mrid := data.MRID
		// 直控结束（无论成功失败），都需要移除任务队列 + 清除锁定
		if bdct.TaskManager != nil {
			bdct.TaskManager.RemoveYKTaskByMRID(mrid)
		}
		if bdct.PointLocker != nil {
			bdct.PointLocker.DelLockInfo(mrid)
		}
	}
}

// 编译期断言：BatchDirectCtrlTask 必须实现 YKTask 接口
var _ YKTask = (*BatchDirectCtrlTask)(nil)
