package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// AlarmTask 告警任务包装器（对应Java的AlarmTask）
// 用于包装告警消息和实际任务，便于在拒绝策略中提取告警信息
type AlarmTask struct {
	// 告警消息
	AlarmInfo *alarm_mq.AlarmMessagePushInfo
	// 实际执行的任务
	ActualTask func()
}

// NewAlarmTask 创建新的告警任务
func NewAlarmTask(alarmInfo *alarm_mq.AlarmMessagePushInfo, task func()) *AlarmTask {
	return &AlarmTask{
		AlarmInfo:  alarmInfo,
		ActualTask: task,
	}
}

// Execute 执行任务
func (t *AlarmTask) Execute() {
	if t.ActualTask != nil {
		t.ActualTask()
	}
}

// SimpleConnectionPool Go实现的简单连接池（对应Java的SimpleConnectionPool）
// 使用goroutine和channel实现类似Java ThreadPoolExecutor的功能
type SimpleConnectionPool struct {
	// 连接池名称
	poolName string

	// 任务队列
	taskQueue chan func()

	// 连接池状态
	isShutdown int32 // 使用atomic操作: 0-运行中, 1-已关闭

	// 监控统计
	completedTaskCount atomic.Int64
	rejectedTaskCount  atomic.Int64

	// 工作goroutine管理
	wg sync.WaitGroup

	// 配置参数
	coreThreads    int          // 核心线程数（对应Java的coreThreads）
	maxThreads     int          // 最大线程数（对应Java的maxThreads）
	queueSize      int          // 队列大小（对应Java的queueSize）
	currentWorkers atomic.Int32 // 当前工作goroutine数
	activeWorkers  atomic.Int32 // 活跃工作goroutine数

	// 动态调整锁
	mu sync.RWMutex

	// 关闭超时时间
	shutdownTimeout time.Duration

	// 拒绝任务处理函数（可选）
	rejectedHandler func(task interface{})
}

// SetRejectedHandler 设置拒绝任务处理函数（对应Java的SimpleRejectedExecutionHandler）
// 当任务队列已满时，会调用此函数处理被拒绝的任务
func (pool *SimpleConnectionPool) SetRejectedHandler(handler func(task interface{})) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.rejectedHandler = handler
}

// GetRejectedHandler 获取拒绝任务处理函数
func (pool *SimpleConnectionPool) GetRejectedHandler() func(task interface{}) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.rejectedHandler
}

// PoolStatus 连接池状态信息（对应Java的PoolStatus）
type PoolStatus struct {
	PoolSize                int32 `json:"poolSize"`                // 当前线程池大小
	CorePoolSize            int   `json:"corePoolSize"`            // 核心线程数
	MaxPoolSize             int   `json:"maxPoolSize"`             // 最大线程数
	ActiveCount             int32 `json:"activeCount"`             // 活跃线程数
	CompletedTaskCount      int64 `json:"completedTaskCount"`      // 已完成任务数
	QueueSize               int   `json:"queueSize"`               // 队列当前大小
	QueueCapacity           int   `json:"queueCapacity"`           // 队列容量
	MonitoredCompletedCount int64 `json:"monitoredCompletedCount"` // 监控的已完成任务数
	RejectedCount           int64 `json:"rejectedCount"`           // 被拒绝的任务数
	IsShutdown              bool  `json:"isShutdown"`              // 是否已关闭
}

// NewSimpleConnectionPool 创建新的连接池（使用默认配置）
// 对应Java: SimpleConnectionPool(String poolName, int maxThreads)
func NewSimpleConnectionPool(poolName string, maxThreads int) *SimpleConnectionPool {
	return NewSimpleConnectionPoolWithConfig(poolName, maxThreads/2, maxThreads, maxThreads*10)
}

// NewSimpleConnectionPoolWithConfig 创建新的连接池（完整配置）
// 对应Java: SimpleConnectionPool(String poolName, int coreThreads, int maxThreads, int queueSize)
func NewSimpleConnectionPoolWithConfig(poolName string, coreThreads, maxThreads, queueSize int) *SimpleConnectionPool {
	pool := &SimpleConnectionPool{
		poolName:        poolName,
		coreThreads:     coreThreads,
		maxThreads:      maxThreads,
		queueSize:       queueSize,
		shutdownTimeout: 60 * time.Second,
	}

	// 创建任务队列
	pool.taskQueue = make(chan func(), pool.queueSize)

	// 启动核心工作goroutine
	pool.startWorkers(pool.coreThreads)

	log.Infof("简单连接池[%s]初始化完成: 核心线程=%d, 最大线程=%d, 队列大小=%d",
		poolName, coreThreads, maxThreads, queueSize)

	return pool
}

// startWorkers 启动工作goroutine
func (pool *SimpleConnectionPool) startWorkers(count int) {
	for i := 0; i < count; i++ {
		pool.wg.Add(1)
		pool.currentWorkers.Add(1)
		go pool.worker(fmt.Sprintf("%s-%d", pool.poolName, pool.currentWorkers.Load()))
	}
}

// worker 工作goroutine（对应Java的线程）
func (pool *SimpleConnectionPool) worker(name string) {
	defer pool.wg.Done()

	log.Debugf("工作线程[%s]启动", name)

	for task := range pool.taskQueue {
		// 标记为活跃
		pool.activeWorkers.Add(1)

		// 执行任务（带panic恢复）
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Errorf("线程执行异常: %s, %v", name, r)
					// 打印堆栈信息
					buf := make([]byte, 4096)
					n := runtime.Stack(buf, false)
					log.Errorf("堆栈信息:\n%s", string(buf[:n]))
				}
			}()

			// 执行任务
			task()
		}()

		// 标记为非活跃
		pool.activeWorkers.Add(-1)

		// 增加完成计数
		pool.completedTaskCount.Add(1)
	}

	log.Debugf("工作线程[%s]退出", name)
}

// Execute 提交任务执行（异步）
// 对应Java: execute(Runnable task)
func (pool *SimpleConnectionPool) Execute(task func()) {
	pool.ExecuteWithInfo(nil, task)
}

// ExecuteWithInfo 提交任务执行（异步），携带任务信息
// 对应Java: execute(AlarmTask task)
func (pool *SimpleConnectionPool) ExecuteWithInfo(taskInfo interface{}, task func()) {
	if atomic.LoadInt32(&pool.isShutdown) == 1 {
		log.Warnf("连接池已关闭，拒绝新任务")
		return
	}

	if task == nil {
		log.Warnf("提交的任务为null")
		return
	}

	// 尝试提交任务
	select {
	case pool.taskQueue <- task:
		// 如果队列中有很多等待任务且当前工作goroutine数小于最大数，可以动态增加
		pool.maybeAddWorker()
	default:
		// 队列已满，拒绝任务
		count := pool.rejectedTaskCount.Add(1)
		status := pool.GetStatus()
		log.Warnf("任务被拒绝，累计拒绝数: %d, 当前线程池状态: 活跃线程=%d, 队列大小=%d, 最大线程=%d",
			count, status.ActiveCount, status.QueueSize, status.MaxPoolSize)

		// 调用拒绝任务处理函数（对应Java的SimpleRejectedExecutionHandler）
		handler := pool.GetRejectedHandler()
		if handler != nil && taskInfo != nil {
			go handler(taskInfo)
		}
	}
}

// maybeAddWorker 动态增加工作goroutine（如果需要）
func (pool *SimpleConnectionPool) maybeAddWorker() {
	pool.mu.RLock()
	defer pool.mu.RUnlock()

	// 如果队列中有等待任务且当前工作goroutine数小于最大数
	if len(pool.taskQueue) > 0 && int(pool.currentWorkers.Load()) < pool.maxThreads {
		// 尝试添加一个新的工作goroutine
		pool.wg.Add(1)
		pool.currentWorkers.Add(1)
		go pool.worker(fmt.Sprintf("%s-%d", pool.poolName, pool.currentWorkers.Load()))
	}
}

// Submit 提交任务并等待完成（同步）
// 对应Java: submit(Callable<T> task)
func (pool *SimpleConnectionPool) Submit(task func() error) error {
	if atomic.LoadInt32(&pool.isShutdown) == 1 {
		return fmt.Errorf("连接池已关闭")
	}

	done := make(chan error, 1)

	pool.Execute(func() {
		done <- task()
	})

	return <-done
}

// SubmitWithTimeout 提交任务并设置超时时间
// 对应Java: submit(Callable<T> task, long timeout, TimeUnit unit)
func (pool *SimpleConnectionPool) SubmitWithTimeout(task func() error, timeout time.Duration) error {
	if atomic.LoadInt32(&pool.isShutdown) == 1 {
		return fmt.Errorf("连接池已关闭")
	}

	done := make(chan error, 1)

	pool.Execute(func() {
		done <- task()
	})

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("任务执行超时(%v)", timeout)
	}
}

// GetStatus 获取连接池状态
// 对应Java: getStatus()
func (pool *SimpleConnectionPool) GetStatus() *PoolStatus {
	queueSize := len(pool.taskQueue)
	queueCapacity := cap(pool.taskQueue)

	status := &PoolStatus{
		PoolSize:                pool.currentWorkers.Load(),
		CorePoolSize:            pool.coreThreads,
		MaxPoolSize:             pool.maxThreads,
		ActiveCount:             pool.activeWorkers.Load(),
		CompletedTaskCount:      pool.completedTaskCount.Load(),
		QueueSize:               queueSize,
		QueueCapacity:           queueCapacity,
		MonitoredCompletedCount: pool.completedTaskCount.Load(),
		RejectedCount:           pool.rejectedTaskCount.Load(),
		IsShutdown:              atomic.LoadInt32(&pool.isShutdown) == 1,
	}

	return status
}

// SetMaxThreads 动态调整最大线程数
// 对应Java: setMaxThreads(int maxThreads)
func (pool *SimpleConnectionPool) SetMaxThreads(maxThreads int) {
	if maxThreads > 0 && maxThreads != pool.maxThreads {
		oldMax := pool.maxThreads
		pool.mu.Lock()
		pool.maxThreads = maxThreads
		pool.mu.Unlock()
		log.Infof("动态调整最大线程数: %d -> %d", oldMax, maxThreads)
	}
}

// SetCoreThreads 动态调整核心线程数
// 对应Java: setCoreThreads(int coreThreads)
func (pool *SimpleConnectionPool) SetCoreThreads(coreThreads int) {
	if coreThreads > 0 && coreThreads != pool.coreThreads {
		oldCore := pool.coreThreads
		pool.mu.Lock()
		pool.coreThreads = coreThreads
		pool.mu.Unlock()
		log.Infof("动态调整核心线程数: %d -> %d", oldCore, coreThreads)
	}
}

// Shutdown 优雅关闭
// 对应Java: shutdown()
func (pool *SimpleConnectionPool) Shutdown() {
	pool.ShutdownWithTimeout(pool.shutdownTimeout)
}

// ShutdownWithTimeout 优雅关闭（带超时）
// 对应Java: shutdown(long timeout, TimeUnit unit)
func (pool *SimpleConnectionPool) ShutdownWithTimeout(timeout time.Duration) {
	if !atomic.CompareAndSwapInt32(&pool.isShutdown, 0, 1) {
		return // 已经关闭
	}

	log.Infof("开始关闭连接池...")

	// 关闭任务队列，不再接受新任务
	close(pool.taskQueue)

	// 等待所有任务完成
	done := make(chan struct{})
	go func() {
		pool.wg.Wait()
		close(done)
	}()

	// 等待超时
	select {
	case <-done:
		log.Infof("连接池关闭完成")
	case <-time.After(timeout):
		log.Warnf("连接池关闭超时，强制关闭")
		pool.ShutdownNow()
	}
}

// ShutdownNow 立即关闭
// 对应Java: shutdownNow()
func (pool *SimpleConnectionPool) ShutdownNow() {
	if !atomic.CompareAndSwapInt32(&pool.isShutdown, 0, 1) {
		return // 已经关闭
	}

	log.Infof("立即关闭连接池")

	// 关闭任务队列
	close(pool.taskQueue)

	// 不等待未完成的任务，直接返回
	// 注意：这会导致未完成的任务丢失
}

// IsShutdown 检查连接池是否已关闭
func (pool *SimpleConnectionPool) IsShutdown() bool {
	return atomic.LoadInt32(&pool.isShutdown) == 1
}

// GetQueueUsage 获取队列使用率
// 对应Java: getQueueUsage()
func (pool *SimpleConnectionPool) GetQueueUsage() float64 {
	status := pool.GetStatus()
	if status.QueueCapacity > 0 {
		return float64(status.QueueSize) / float64(status.QueueCapacity)
	}
	return 0
}

// GetPoolUsage 获取线程池使用率
// 对应Java: getPoolUsage()
func (pool *SimpleConnectionPool) GetPoolUsage() float64 {
	status := pool.GetStatus()
	if status.CorePoolSize > 0 {
		return float64(status.ActiveCount) / float64(status.CorePoolSize)
	}
	return 0
}

// RejectedTaskHandler 创建拒绝任务处理器（对应Java的SimpleRejectedExecutionHandler）
// Redis重试队列Key
const RedisRejectedKey = "alarm:rejected:task:queue"

// CreateAlarmRejectedHandler 创建告警任务拒绝处理器
// 当任务被拒绝时，将告警消息存入Redis重试队列
func CreateAlarmRejectedHandler() func(task interface{}) {
	return func(task interface{}) {
		// 提取告警任务
		alarmTask, ok := task.(*AlarmTask)
		if !ok || alarmTask == nil || alarmTask.AlarmInfo == nil {
			log.Error("无法提取被拒绝任务中的告警消息")
			return
		}

		alarmInfo := alarmTask.AlarmInfo
		if alarmInfo.Data == nil {
			log.Error("告警消息数据为空")
			return
		}

		// 获取Redis DB0实例
		redisMgr := datasource.GetRedisManager()
		if redisMgr == nil {
			log.Error("Redis管理器未初始化")
			return
		}

		redisClient, err := redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
			return
		}

		// 序列化告警数据
		alarmDataJson, err := json.Marshal(alarmInfo.Data)
		if err != nil {
			log.Errorf("序列化告警消息失败: %v", err)
			return
		}

		// 存入Redis重试队列（使用LPush，FIFO顺序）
		ctx := context.Background()
		err = redisClient.Client.LPush(ctx, RedisRejectedKey, string(alarmDataJson)).Err()
		if err != nil {
			log.Errorf("存入被拒绝任务到Redis失败: %v", err)
			return
		}

		log.Infof("被拒绝的告警消息已存入Redis重试队列，mrid=%s", alarmInfo.Data.Mrid)
	}
}
