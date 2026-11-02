package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/config"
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
	workerCount  int

	// taskManagerStop 持有 YKTaskListManager 周期检查 goroutine 的 stop channel,
	// Close 时关闭它,使周期检查 goroutine 能够退出,避免泄漏。
	taskManagerStop chan struct{}

	// closeOnce 保证 Close 幂等,避免重复 close 导致 panic。
	closeOnce sync.Once
}

// NewTaskSubmitter 创建新的任务提交器
// 队列大小与 worker 数量通过 yaml 配置读取（control.task-queue-size / control.task-worker-count），
// 未配置时使用 config.DefaultTaskQueueSize / config.DefaultTaskWorkerCount。
func NewTaskSubmitter(redisUtil *redis.Client, mqttProducer *mqtt.Client) *TaskSubmitter {
	queueSize := config.GetTaskQueueSize()
	workerCount := config.GetTaskWorkerCount()

	ts := &TaskSubmitter{
		redisUtil:    redisUtil,
		mqttProducer: mqttProducer,
		taskQueue:    make(chan YKTask, queueSize),
		taskManager:  GetInstance(redisUtil),
		workerCount:  workerCount,
	}

	log.Printf("任务提交器初始化: 队列容量=%d, worker数量=%d", queueSize, workerCount)

	// 启动固定数量的工作协程处理任务（限制并发数，避免无限制创建 goroutine）
	// wg.Add 必须在 goroutine 外部调用，避免与 Close 中的 wg.Wait 并发导致竞态
	for i := 0; i < ts.workerCount; i++ {
		ts.wg.Add(1)
		go ts.startWorker()
	}

	// 启动定期检查任务状态,持有其 stop channel,Close 时一并停止,避免 goroutine 泄漏
	ts.taskManagerStop = ts.taskManager.StartPeriodicCheck()

	return ts
}

// SubmitTask 提交任务
func (ts *TaskSubmitter) SubmitTask(task YKTask) error {
	// 设置任务所需的依赖
	task.SetRedisUtil(ts.redisUtil)
	task.SetMQTTProducer(ts.mqttProducer)

	// 非阻塞写入：队列满时立即返回错误，避免阻塞调用方（HandleMsg 的消息处理线程），
	// 否则大批量请求时任务队列写满会导致消息处理线程卡死，进而无法接收新的遥控请求。
	// 调用方（MQMsgHandler）在收到错误后需负责回滚已加的锁。
	select {
	case ts.taskQueue <- task:
		return nil
	default:
		return fmt.Errorf("任务队列已满，当前容量 %d，请稍后重试", cap(ts.taskQueue))
	}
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

// startWorker 工作协程：从队列取出任务并执行。
// worker 数量由 workerCount 固定，因此同时执行的任务数被限制在 workerCount 以内，
// 从根本上避免无限制创建 goroutine 导致的资源耗尽。
func (ts *TaskSubmitter) startWorker() {
	defer ts.wg.Done()
	for task := range ts.taskQueue {
		func(t YKTask) {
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
//
// 关闭顺序(自下而上):
//  1. 先发信号给 YKTaskListManager 的周期检查 goroutine,使其退出,避免泄漏。
//  2. 关闭 taskQueue,worker 拉完剩余任务后退出。
//  3. wg.Wait() 等所有 worker 完成当前任务。
//
// Close 是幂等的,使用 sync.Once 防止并发调用时重复 close 通道导致 panic。
func (ts *TaskSubmitter) Close() {
	ts.closeOnce.Do(func() {
		if ts.taskManagerStop != nil {
			close(ts.taskManagerStop)
			ts.taskManagerStop = nil
		}
		close(ts.taskQueue)
		ts.wg.Wait()
		// 清空任务管理器中的任务
		ts.taskManager = nil
	})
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
		// (#17) 非常量格式串:result.Reason 含 % 时输出错乱,统一按纯文本格式化
		return fmt.Errorf("%s", result.Reason)
	}
	// 提交任务
	err := ts.SubmitTasks(tasks)
	if err != nil {
		log.Printf("提交任务失败: %v", err)
		return err
	}

	return nil
}
