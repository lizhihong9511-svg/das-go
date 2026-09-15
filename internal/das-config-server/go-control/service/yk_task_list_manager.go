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
type YKTaskListManager struct {
	redisUtil *redis.Client
	ykTasks   []YKTask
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
			ykTasks:   make([]YKTask, 0),
		}
	})
	return instance
}

// AddYKTask 添加任务到监听列表
func (m *YKTaskListManager) AddYKTask(ykTask YKTask) {
	log.Printf("Adding YK task: %+v", ykTask)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查任务是否已存在
	exists := false
	for _, task := range m.ykTasks {
		if task == ykTask {
			exists = true
			break
		}
	}

	if !exists {
		m.ykTasks = append(m.ykTasks, ykTask)
		log.Printf("Added YK task: %+v", ykTask)
	}
}

// AddYKTasks 批量添加任务到监听列表（只获取一次写锁）
func (m *YKTaskListManager) AddYKTasks(ykTasks []YKTask) {
	if len(ykTasks) == 0 {
		return
	}
	log.Printf("Adding %d YK tasks", len(ykTasks))

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, ykTask := range ykTasks {
		exists := false
		for _, task := range m.ykTasks {
			if task == ykTask {
				exists = true
				break
			}
		}
		if !exists {
			m.ykTasks = append(m.ykTasks, ykTask)
		}
	}
	log.Printf("Added YK tasks, total: %d", len(m.ykTasks))
}

// RemoveYKTask 从监听列表移除任务
func (m *YKTaskListManager) RemoveYKTask(ykTask YKTask) {
	log.Printf("Removing YK task: %+v", ykTask)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i, task := range m.ykTasks {
		if task == ykTask {
			m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
			log.Printf("Removed YK task: %+v", ykTask)
			break
		}
	}
}

// RemoveYKTaskByTaskId 从监听列表移除指定任务ID相关的任务
func (m *YKTaskListManager) RemoveYKTaskByTaskId(taskId string) {
	log.Printf("Removing YK task by task ID: %s", taskId)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i := len(m.ykTasks) - 1; i >= 0; i-- {
		task := m.ykTasks[i]
		if task.GetTaskInfo().TaskID == taskId {
			m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
			log.Printf("Removed YK task by task ID: %s", taskId)
		}
	}
}

// RemoveYKTaskByMRID 从监听列表移除该点相关的所有任务
// 支持批量任务：检查 BatchYKData 中是否包含该 MRID
func (m *YKTaskListManager) RemoveYKTaskByMRID(mrid string) {
	log.Printf("Removing YK task by MRID: %s", mrid)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i := len(m.ykTasks) - 1; i >= 0; i-- {
		task := m.ykTasks[i]
		taskInfo := task.GetTaskInfo()
		if taskInfo.YKData.MRID == mrid {
			m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
			log.Printf("Removed YK task by MRID: %s, task ID: %s", mrid, taskInfo.TaskID)
			continue
		}
		// 批量任务：检查 BatchYKData 中是否包含该 MRID
		for _, data := range taskInfo.BatchYKData {
			if data.MRID == mrid {
				m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
				log.Printf("Removed batch YK task by MRID: %s, task ID: %s", mrid, taskInfo.TaskID)
				break
			}
		}
	}
}

// CheckTaskStatus 定期监测任务完成状态
// 优化：先读锁复制列表，释放锁后访问 Redis，最后写锁批量移除，避免持锁期间阻塞 AddYKTask
func (m *YKTaskListManager) CheckTaskStatus() {
	// 1. 读锁快速复制任务列表
	m.mutex.RLock()
	tasksCopy := make([]YKTask, len(m.ykTasks))
	copy(tasksCopy, m.ykTasks)
	m.mutex.RUnlock()

	if len(tasksCopy) == 0 {
		return
	}

	ykCommonUtil := util.NewYKCommonUtil()
	var toRemove []string // 收集需要移除的任务ID

	// 2. 遍历复制的列表，访问 Redis（不持锁，避免阻塞 AddYKTask）
	for i := len(tasksCopy) - 1; i >= 0; i-- {
		ykTask := tasksCopy[i]
		taskInfo := ykTask.GetTaskInfo()

		// 取该任务用于检查锁定的 MRID：批量任务取 BatchYKData[0]，单点取 YKData.MRID
		mrid := taskInfo.YKData.MRID
		if mrid == "" && len(taskInfo.BatchYKData) > 0 {
			mrid = taskInfo.BatchYKData[0].MRID
		}
		ykLockKey := ykCommonUtil.GetYkLockKey(mrid)

		log.Printf("Checking task status: taskInfo=%+v, runStatus=%d", taskInfo, ykTask.GetRunStatus())

		// 检查Redis中的任务锁定信息是否过期（key不存在了），如果过期了则将任务从监听列表中移除
		// 同时如果对应的任务未完成，则发送超时提示到界面
		hasKey, err := m.redisUtil.HasKey(ykLockKey)
		if err != nil {
			log.Printf("Error checking key existence: %v", err)
		}
		if err != nil || !hasKey {
			// 任务锁定信息已过期
			if ykTask.GetRunStatus() != model.YKTaskRunStatusEnd { // 任务未完成,但已经超时,提示操作超时到界面
				ykTask.SetRunStatus(model.YKTaskRunStatusTimeout) // 设置为超时
				ykOperation := ykCommonUtil.GetYkOperationDesc(int(taskInfo.YKType))
				reason := ykOperation + " 在规定时间(" + fmt.Sprintf("%d", taskInfo.Timeout) + " 秒)内未完成,操作已超时！"
				ykTask.SendToGWProxy(model.YKRspResultFailed, reason)
				log.Printf(reason)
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

	// 3. 写锁批量移除（持锁时间极短）
	if len(toRemove) > 0 {
		m.mutex.Lock()
		defer m.mutex.Unlock()
		for _, taskId := range toRemove {
			for i := len(m.ykTasks) - 1; i >= 0; i-- {
				if m.ykTasks[i].GetTaskInfo().TaskID == taskId {
					m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
					log.Printf("从监控列表中移除任务:%s,原因：任务锁定信息已过期或已完成", taskId)
					break
				}
			}
		}
	}
}

// GetYKTaskRunStatusByTaskId 根据任务ID获取任务运行状态
func (m *YKTaskListManager) GetYKTaskRunStatusByTaskId(taskId string) model.YKTaskRunStatus {
	log.Printf("Getting YK task run status by task ID: %s", taskId)

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, ykTask := range m.ykTasks {
		taskInfo := ykTask.GetTaskInfo()
		if taskInfo.TaskID == taskId {
			log.Printf("Found task. ykTask = %+v", ykTask)
			return ykTask.GetRunStatus()
		}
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
