package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"log"
	"sync"
	"time"
)

// YKTaskListManager 遥控任务列表管理
//
// F9 修复:数据结构由 []YKTask 改为 map[string]YKTask(TaskID 作 key),
//   - AddYKTask / AddYKTasks 去重:O(n) → O(1)
//   - RemoveYKTaskByTaskId:O(n) → O(1) delete
//   - GetYKTaskRunStatusByTaskId:O(n) → O(1) map 查询
//   - RemoveYKTaskByMRID 仍需遍历(按 MRID 索引,map 不支持),但删除本身 O(1)
type YKTaskListManager struct {
	redisUtil *redis.Client
	ykTasks   map[string]YKTask // key = TaskInfo.TaskID
	mutex     sync.RWMutex
}

var (
	instance *YKTaskListManager
	once     sync.Once
)

// GetInstance 获取单例实例
func GetInstance(redisUtil *redis.Client) *YKTaskListManager {
	once.Do(func() {
		instance = &YKTaskListManager{
			redisUtil: redisUtil,
			ykTasks:   make(map[string]YKTask),
		}
	})
	return instance
}

// AddYKTask 添加任务到监听列表
func (m *YKTaskListManager) AddYKTask(ykTask YKTask) {
	log.Printf("Adding YK task: %+v", ykTask)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	taskID := ykTask.GetTaskInfo().TaskID
	if taskID == "" {
		log.Printf("[F9] AddYKTask 警告: taskID 为空,跳过(避免 map key 为空串)")
		return
	}
	if _, exists := m.ykTasks[taskID]; !exists {
		m.ykTasks[taskID] = ykTask
		log.Printf("Added YK task: %+v", ykTask)
	}
}

// AddYKTasks 批量添加任务到监听列表(只获取一次写锁,O(n) 不再 O(n²))
func (m *YKTaskListManager) AddYKTasks(ykTasks []YKTask) {
	if len(ykTasks) == 0 {
		return
	}
	log.Printf("Adding %d YK tasks", len(ykTasks))

	m.mutex.Lock()
	defer m.mutex.Unlock()

	added := 0
	for _, ykTask := range ykTasks {
		taskID := ykTask.GetTaskInfo().TaskID
		if taskID == "" {
			continue
		}
		if _, exists := m.ykTasks[taskID]; !exists {
			m.ykTasks[taskID] = ykTask
			added++
		}
	}
	log.Printf("Added YK tasks, new: %d, total: %d", added, len(m.ykTasks))
}

// RemoveYKTask 从监听列表移除任务(按 TaskID 精确匹配)
func (m *YKTaskListManager) RemoveYKTask(ykTask YKTask) {
	taskID := ykTask.GetTaskInfo().TaskID
	if taskID == "" {
		log.Printf("[F9] RemoveYKTask 警告: taskID 为空,无法定位")
		return
	}
	log.Printf("Removing YK task: taskID=%s", taskID)

	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.ykTasks, taskID)
}

// RemoveYKTaskByTaskId 从监听列表移除指定任务ID相关的任务
func (m *YKTaskListManager) RemoveYKTaskByTaskId(taskId string) {
	if taskId == "" {
		return
	}
	log.Printf("Removing YK task by task ID: %s", taskId)

	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.ykTasks, taskId)
}

// RemoveYKTaskByMRID 从监听列表移除该点相关的所有任务
// 支持批量任务:检查 BatchYKData 中是否包含该 MRID
// 注:map 无法按 value 索引,需遍历收集待删 key,再 delete。遍历本身 O(n),
//
//	但 delete 单个 key O(1),整体 O(n) 优于原 O(n) append+slice。
func (m *YKTaskListManager) RemoveYKTaskByMRID(mrid string) {
	log.Printf("Removing YK task by MRID: %s", mrid)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for taskID, task := range m.ykTasks {
		taskInfo := task.GetTaskInfo()
		if taskInfo.YKData.MRID == mrid {
			delete(m.ykTasks, taskID)
			log.Printf("Removed YK task by MRID: %s, task ID: %s", mrid, taskID)
			continue
		}
		// 批量任务:检查 BatchYKData 中是否包含该 MRID
		for _, data := range taskInfo.BatchYKData {
			if data.MRID == mrid {
				delete(m.ykTasks, taskID)
				log.Printf("Removed batch YK task by MRID: %s, task ID: %s", mrid, taskID)
				break
			}
		}
	}
}

// CheckTaskStatus 定期监测任务完成状态
// 优化:先读锁复制 values 成 slice,释放锁后访问 Redis,最后写锁批量 remove。
// F9 修复:复制对象由 len(m.ykTasks) 改为收集 map values(顺序无关,仅快照)。
func (m *YKTaskListManager) CheckTaskStatus() {
	// 1. 读锁快速复制任务列表(map values → slice,O(n) 但持锁时间极短)
	m.mutex.RLock()
	tasksCopy := make([]YKTask, 0, len(m.ykTasks))
	for _, t := range m.ykTasks {
		tasksCopy = append(tasksCopy, t)
	}
	m.mutex.RUnlock()

	if len(tasksCopy) == 0 {
		return
	}

	ykCommonUtil := util.NewYKCommonUtil()
	var toRemove []string // 收集需要移除的任务ID

	// 2. 遍历复制的列表,访问 Redis(不持锁,避免阻塞 AddYKTask)
	for i := len(tasksCopy) - 1; i >= 0; i-- {
		ykTask := tasksCopy[i]
		taskInfo := ykTask.GetTaskInfo()

		// (#16) 收集该任务涉及的全部遥控点:单点任务为 YKData.MRID,批量任务为 BatchYKData 各项。
		// 原实现只检查第一个点的锁,其余点的锁过期/缺失被漏检,批量任务的超时/残留全部失真。
		mrids := make([]string, 0, 1+len(taskInfo.BatchYKData))
		if taskInfo.YKData.MRID != "" {
			mrids = append(mrids, taskInfo.YKData.MRID)
		}
		for _, data := range taskInfo.BatchYKData {
			if data.MRID != "" {
				mrids = append(mrids, data.MRID)
			}
		}

		log.Printf("Checking task status: taskInfo=%+v, runStatus=%d", taskInfo, ykTask.GetRunStatus())

		// 检查Redis中的任务锁定信息是否过期(key不存在了),如果过期了则将任务从监听列表中移除
		// 同时如果对应的任务未完成,则发送超时提示到界面
		// (#16) 逐点检查全部锁键:批量任务逐点持锁,任一点锁缺失(或检查出错)即视为
		// 任务锁定信息过期——部分点锁已失效说明任务无法正常完成,必须整单移除并提示超时。
		allLocked := len(mrids) > 0
		var keyErr error
		for _, mrid := range mrids {
			hasKey, err := m.redisUtil.HasKey(ykCommonUtil.GetYkLockKey(mrid))
			if err != nil {
				keyErr = err
				allLocked = false
				break
			}
			if !hasKey {
				allLocked = false
				break
			}
		}
		if keyErr != nil {
			log.Printf("Error checking key existence: %v", keyErr)
		}
		if keyErr != nil || !allLocked {
			// 任务锁定信息已过期
			if ykTask.GetRunStatus() != model.YKTaskRunStatusEnd { // 任务未完成,但已经超时,提示操作超时到界面
				ykTask.SetRunStatus(model.YKTaskRunStatusTimeout) // 设置为超时
				ykOperation := ykCommonUtil.GetYkOperationDesc(int(taskInfo.YKType))
				reason := ykOperation + " 在规定时间(" + fmt.Sprintf("%d", taskInfo.Timeout) + " 秒)内未完成,操作已超时！"
				ykTask.SendToGWProxy(model.YKRspResultFailed, reason)
				log.Printf("%s", reason) // (#17) 非常量格式串
			}
			toRemove = append(toRemove, taskInfo.TaskID)
		} else {
			// 除【遥控预置】外,如果任务未过期,但任务已经完成,也需要将任务从监听列表移除
			if ykTask.GetRunStatus() == model.YKTaskRunStatusEnd {
				// 【遥控预置】任务不能移除,因为接下来的【遥控执行】还需要用到
				if taskInfo.YKType != model.Select {
					toRemove = append(toRemove, taskInfo.TaskID)
				}
			}
		}
	}

	// 3. 写锁批量移除(F9 修复:直接 delete,O(1) 替代原 O(n) slice append)
	if len(toRemove) > 0 {
		m.mutex.Lock()
		defer m.mutex.Unlock()
		for _, taskId := range toRemove {
			if _, exists := m.ykTasks[taskId]; exists {
				delete(m.ykTasks, taskId)
				log.Printf("从监控列表中移除任务:%s,原因:任务锁定信息已过期或已完成", taskId)
			}
		}
	}
}

// GetYKTaskRunStatusByTaskId 根据任务ID获取任务运行状态
// F9 修复:O(n) 线性扫描 → O(1) map 查询
func (m *YKTaskListManager) GetYKTaskRunStatusByTaskId(taskId string) model.YKTaskRunStatus {
	log.Printf("Getting YK task run status by task ID: %s", taskId)

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if ykTask, ok := m.ykTasks[taskId]; ok {
		return ykTask.GetRunStatus()
	}
	return model.YKTaskRunStatusNotstart // 对应Java中的 Notstart
}

// StartPeriodicCheck 启动定期检查任务状态的goroutine
//
// 返回 stop channel,调用方需在服务优雅退出时 close(stop),否则周期检查 goroutine 会
// 持续运行,任何 ControlService 单例重建或热重启场景都会叠加 goroutine 泄漏。
func (m *YKTaskListManager) StartPeriodicCheck() chan struct{} {
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Second) // 每5秒检查一次
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				m.CheckTaskStatus()
			case <-stop:
				log.Printf("[YKTaskListManager] 周期检查 goroutine 收到停止信号,退出")
				return
			}
		}
	}()
	return stop
}
