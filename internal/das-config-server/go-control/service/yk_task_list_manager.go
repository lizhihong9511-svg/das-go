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
	mutex     sync.Mutex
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
func (m *YKTaskListManager) RemoveYKTaskByMRID(mrid string) {
	log.Printf("Removing YK task by MRID: %s", mrid)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i := len(m.ykTasks) - 1; i >= 0; i-- {
		task := m.ykTasks[i]
		if task.GetTaskInfo().YKData.MRID == mrid {
			m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
			log.Printf("Removed YK task by MRID: %s, task ID: %s", mrid, task.GetTaskInfo().TaskID)
		}
	}
}

// CheckTaskStatus 定期监测任务完成状态
func (m *YKTaskListManager) CheckTaskStatus() {
	//log.Println("Checking task status...")

	m.mutex.Lock()
	defer m.mutex.Unlock()

	ykCommonUtil := util.NewYKCommonUtil()

	for i := len(m.ykTasks) - 1; i >= 0; i-- {
		ykTask := m.ykTasks[i]
		taskInfo := ykTask.GetTaskInfo()
		mrid := taskInfo.YKData.MRID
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

			// 从监听列表中移除
			m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
			log.Printf("从监控列表中移除任务:%s,原因：任务锁定信息已过期（锁定key不存在了）！任务超时未完成！", taskInfo.TaskID)
		} else {
			// 除【遥控预置】外,如果任务未过期,但任务已经完成,也需要将任务从监听列表移除
			if ykTask.GetRunStatus() == model.YKTaskRunStatusEnd {
				// 【遥控预置】任务不能移除,因为接下来的【遥控执行】还需要用到
				if taskInfo.YKType != model.Select {
					m.ykTasks = append(m.ykTasks[:i], m.ykTasks[i+1:]...)
					log.Printf("Removed task from monitoring list: %s, reason: task completed.", taskInfo.TaskID)
				}
			}
		}
	}
}

// GetYKTaskRunStatusByTaskId 根据任务ID获取任务运行状态
func (m *YKTaskListManager) GetYKTaskRunStatusByTaskId(taskId string) model.YKTaskRunStatus {
	log.Printf("Getting YK task run status by task ID: %s", taskId)

	m.mutex.Lock()
	defer m.mutex.Unlock()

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
func (m *YKTaskListManager) StartPeriodicCheck() {
	go func() {
		ticker := time.NewTicker(5 * time.Second) // 每5秒检查一次
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				m.CheckTaskStatus()
			}
		}
	}()
}
