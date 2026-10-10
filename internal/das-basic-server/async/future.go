package async

import (
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// FutureManager 异步Future管理器，模拟Java CompletableFuture<Boolean> + Guava Cache
// 单例模式，service和mqhandler包均可引用
type FutureManager struct {
	mu                   sync.RWMutex
	pendingRequests      map[string]chan bool         // uuid -> 单条Future channel
	pendingBatchRequests map[string]map[string]string // batchUuid -> mrid -> recordId
	pendingFailReasons   map[string]string            // uuid -> 失败原因
}

var (
	instance *FutureManager
	once     sync.Once
)

// GetFutureManager 获取FutureManager单例
func GetFutureManager() *FutureManager {
	once.Do(func() {
		instance = &FutureManager{
			pendingRequests:      make(map[string]chan bool),
			pendingBatchRequests: make(map[string]map[string]string),
			pendingFailReasons:   make(map[string]string),
		}
	})
	return instance
}

// Put 注册单条请求Future，5分钟后自动过期
func (fm *FutureManager) Put(uuid string, ch chan bool) {
	fm.mu.Lock()
	fm.pendingRequests[uuid] = ch
	fm.mu.Unlock()

	// 5分钟后自动清理（模拟Guava Cache expireAfterWrite）
	time.AfterFunc(5*time.Minute, func() {
		fm.mu.Lock()
		delete(fm.pendingRequests, uuid)
		fm.mu.Unlock()
	})
}

// Get 获取单条请求Future
func (fm *FutureManager) Get(uuid string) chan bool {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	return fm.pendingRequests[uuid]
}

// Complete 完成单条请求Future并清理
func (fm *FutureManager) Complete(uuid string, result bool) {
	fm.mu.Lock()
	ch, ok := fm.pendingRequests[uuid]
	if ok {
		delete(fm.pendingRequests, uuid)
	}
	fm.mu.Unlock()

	if ok {
		select {
		case ch <- result:
		default:
			log.Warnf("Future channel写入阻塞，uuid=%s", uuid)
		}
	}
}

// PutBatch 注册批量请求映射，5分钟后自动过期
func (fm *FutureManager) PutBatch(batchUuid string, mridMap map[string]string) {
	fm.mu.Lock()
	fm.pendingBatchRequests[batchUuid] = mridMap
	fm.mu.Unlock()

	// 5分钟后自动清理
	time.AfterFunc(5*time.Minute, func() {
		fm.mu.Lock()
		delete(fm.pendingBatchRequests, batchUuid)
		fm.mu.Unlock()
	})
}

// GetBatch 获取批量请求映射
func (fm *FutureManager) GetBatch(batchUuid string) map[string]string {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	return fm.pendingBatchRequests[batchUuid]
}

// PutFailReason 缓存失败原因，5分钟后自动过期
func (fm *FutureManager) PutFailReason(uuid, reason string) {
	fm.mu.Lock()
	fm.pendingFailReasons[uuid] = reason
	fm.mu.Unlock()

	time.AfterFunc(5*time.Minute, func() {
		fm.mu.Lock()
		delete(fm.pendingFailReasons, uuid)
		fm.mu.Unlock()
	})
}

// GetFailReason 获取失败原因
func (fm *FutureManager) GetFailReason(uuid string) string {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	return fm.pendingFailReasons[uuid]
}

// InvalidateBatch 清理批量请求映射
func (fm *FutureManager) InvalidateBatch(batchUuid string) {
	fm.mu.Lock()
	delete(fm.pendingBatchRequests, batchUuid)
	fm.mu.Unlock()
}
