package utils

import (
	"container/heap"
	"sync"
	"time"
)

// delayedTask 延迟任务（用于优先队列）
type delayedTask struct {
	id        string
	executeAt time.Time
	handler   func()
	index     int
}

// delayedTaskHeap 延迟任务堆（最小堆）
type delayedTaskHeap []*delayedTask

func (h delayedTaskHeap) Len() int           { return len(h) }
func (h delayedTaskHeap) Less(i, j int) bool { return h[i].executeAt.Before(h[j].executeAt) }
func (h delayedTaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *delayedTaskHeap) Push(x interface{}) {
	n := len(*h)
	task := x.(*delayedTask)
	task.index = n
	*h = append(*h, task)
}
func (h *delayedTaskHeap) Pop() interface{} {
	old := *h
	n := len(old)
	task := old[n-1]
	old[n-1] = nil
	task.index = -1
	*h = old[0 : n-1]
	return task
}

// ScheduledTask 定时任务（对外暴露）
type ScheduledTask struct {
	ID    string
	Delay time.Duration
}

// scheduledExecutor 定时执行器（单例，单协程执行）
// 类似 Java 的 Executors.newSingleThreadScheduledExecutor()
type scheduledExecutor struct {
	tasks   *delayedTaskHeap
	taskMap map[string]*delayedTask
	mu      sync.RWMutex
	stopCh  chan struct{}
	// wakeCh 唤醒信号：主循环在等待堆顶任务时会睡眠在 time.After 上，
	// 期间新增的、比原堆顶更早的任务若不唤醒，就只能在旧堆顶到期后才被处理（空堆时最长延迟 1 小时）
	wakeCh  chan struct{}
	wg      sync.WaitGroup
	started bool
}

var (
	instance *scheduledExecutor
	once     sync.Once
)

// getScheduledExecutor 获取单例实例
func getScheduledExecutor() *scheduledExecutor {
	once.Do(func() {
		tasks := &delayedTaskHeap{}
		heap.Init(tasks)
		instance = &scheduledExecutor{
			tasks:   tasks,
			taskMap: make(map[string]*delayedTask),
			stopCh:  make(chan struct{}),
			wakeCh:  make(chan struct{}, 1),
		}
		instance.start()
	})
	return instance
}

// start 启动调度循环（单协程）
func (s *scheduledExecutor) start() {
	if s.started {
		return
	}
	s.started = true
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		for {
			s.mu.Lock()
			now := time.Now()

			// 执行所有到期的任务
			for s.tasks.Len() > 0 {
				task := (*s.tasks)[0]
				if task.executeAt.After(now) {
					break
				}
				heap.Pop(s.tasks)
				delete(s.taskMap, task.id)
				s.mu.Unlock()

				// 在锁外执行任务（单协程顺序执行）
				task.handler()

				s.mu.Lock()
			}

			// 计算等待时间
			var waitTime time.Duration
			if s.tasks.Len() > 0 {
				waitTime = (*s.tasks)[0].executeAt.Sub(now)
				if waitTime < 0 {
					waitTime = 0
				}
			} else {
				waitTime = time.Hour
			}
			s.mu.Unlock()

			// 等待或停止
			select {
			case <-s.stopCh:
				return
			case <-s.wakeCh:
				// 有任务新增/取消，立即回到循环顶部按新的堆顶重算等待时间
			case <-time.After(waitTime):
				// 继续循环
			}
		}
	}()
}

// Schedule 添加定时任务
func (s *scheduledExecutor) Schedule(id string, delay time.Duration, handler func()) *ScheduledTask {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果任务已存在，先移除
	if oldTask, exists := s.taskMap[id]; exists {
		heap.Remove(s.tasks, oldTask.index)
		delete(s.taskMap, id)
	}

	task := &delayedTask{
		id:        id,
		executeAt: time.Now().Add(delay),
		handler:   handler,
	}

	heap.Push(s.tasks, task)
	s.taskMap[id] = task

	// 唤醒主循环：新任务的到期时间可能早于当前堆顶，不唤醒会一直睡到旧堆顶到期
	s.signal()

	return &ScheduledTask{
		ID:    id,
		Delay: delay,
	}
}

// Cancel 取消任务
func (s *scheduledExecutor) Cancel(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task, exists := s.taskMap[id]; exists {
		heap.Remove(s.tasks, task.index)
		delete(s.taskMap, id)
		// 唤醒主循环：取消堆顶后应按新的堆顶重算等待时间
		s.signal()
		return true
	}
	return false
}

// signal 非阻塞唤醒调度循环（缓冲为1，重复信号会被合并）
func (s *scheduledExecutor) signal() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

// GetScheduler 获取调度器（类似 Java 的 getScheduler）
func GetScheduler() *scheduledExecutor {
	return getScheduledExecutor()
}

// Shutdown 优雅关闭
func Shutdown() {
	executor := getScheduledExecutor()
	close(executor.stopCh)
	executor.wg.Wait()
}
