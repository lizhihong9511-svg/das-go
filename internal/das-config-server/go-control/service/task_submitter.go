package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"log"
	"sync"
)

// TaskSubmitter 任务提交器
type TaskSubmitter struct {
	redisUtil    *redis.Client
	mqttProducer *mqtt.Client
	taskQueue    chan YKTask
	wg           sync.WaitGroup
	MsgHandler   *MQMsgHandler
	taskManager  *YKTaskListManager
}

// NewTaskSubmitter 创建新的任务提交器
func NewTaskSubmitter(redisUtil *redis.Client, mqttProducer *mqtt.Client) *TaskSubmitter {
	ts := &TaskSubmitter{
		redisUtil:    redisUtil,
		mqttProducer: mqttProducer,
		taskQueue:    make(chan YKTask, 100), // 缓冲通道，可根据需要调整大小
		taskManager:  GetInstance(redisUtil),
	}

	// 启动工作协程处理任务
	go ts.startWorker()

	// 启动定期检查任务状态
	ts.taskManager.StartPeriodicCheck()

	return ts
}

// SubmitTask 提交任务
func (ts *TaskSubmitter) SubmitTask(task YKTask) error {
	// 设置任务所需的依赖
	task.SetRedisUtil(ts.redisUtil)
	task.SetMQTTProducer(ts.mqttProducer)

	// 将任务放入队列（注意：任务已在 MQMsgHandler 中添加到了 taskManager，此处不再重复添加）
	ts.taskQueue <- task

	return nil
}

// SubmitTasks 批量提交任务
func (ts *TaskSubmitter) SubmitTasks(tasks []YKTask) error {
	for _, task := range tasks {
		err := ts.SubmitTask(task)
		if err != nil {
			return err
		}
	}
	return nil
}

// startWorker 启动工作协程
func (ts *TaskSubmitter) startWorker() {
	for task := range ts.taskQueue {
		ts.wg.Add(1)
		go func(t YKTask) {
			defer ts.wg.Done()
			// 异常保护：与 Java try/catch 对应，确保单个任务 panic 不影响其他任务
			defer func() {
				if r := recover(); r != nil {
					log.Printf("任务执行发生 panic: %v, 任务信息=%+v", r, t.GetTaskInfo())
					t.SendToGWProxy(model.YKRspResultFailed, "任务执行失败！出现异常："+fmt.Sprintf("%v", r))
				}
			}()
			// 执行任务
			t.Run()
		}(task)
	}
}

// Close 关闭任务提交器
func (ts *TaskSubmitter) Close() {
	close(ts.taskQueue)
	ts.wg.Wait()
	// 清空任务管理器中的任务
	ts.taskManager = nil
}

// ProcessCtrlRequest 处理遥控请求
func (ts *TaskSubmitter) ProcessCtrlRequest(ctrlReqInfo *model.CtrlReqInfo) error {
	if ts.MsgHandler == nil {
		return fmt.Errorf("MsgHandler 未设置")
	}

	var tasks []YKTask
	// 将请求转换为任务列表
	result := ts.MsgHandler.convertRequestInfoToTaskList("CONTROL", ctrlReqInfo, &tasks)

	if result.YKResult != model.YKRspResultSuccess {
		return fmt.Errorf(result.Reason)
	}
	// 提交任务
	err := ts.SubmitTasks(tasks)
	if err != nil {
		log.Printf("提交任务失败: %v", err)
		return err
	}

	return nil
}
