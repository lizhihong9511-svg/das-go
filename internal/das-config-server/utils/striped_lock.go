package utils

import (
	"runtime"
	"sync"
)

// StripedLock 分条锁实现（对应Java的StripedLock）
// 使用多个锁来减少竞争，提高并发性能
type StripedLock struct {
	// 锁数组
	locks []sync.Mutex
	// 锁的数量
	size int
}

// 全局分条锁实例
var globalStripedLock *StripedLock

// init 初始化全局分条锁
func init() {
	// 根据CPU核心数确定条带数
	cores := runtime.NumCPU()
	globalStripedLock = NewStripedLock(cores * 2)
}

// NewStripedLock 创建新的分条锁
// 对应Java: Striped.lock(CORES * 2)
func NewStripedLock(size int) *StripedLock {
	if size <= 0 {
		size = runtime.NumCPU() * 2
	}

	locks := make([]sync.Mutex, size)
	return &StripedLock{
		locks: locks,
		size:  size,
	}
}

// GetLock 根据资源ID获取对应的锁
// 对应Java: ACTION_LOCKS.get(resourceId)
func (sl *StripedLock) GetLock(resourceId string) *sync.Mutex {
	// 使用hashCode对锁数量取模，确定使用哪个锁
	index := sl.hashCode(resourceId) % sl.size
	return &sl.locks[index]
}

// hashCode 计算字符串的hash值
func (sl *StripedLock) hashCode(s string) int {
	// 使用Java String.hashCode()的算法
	hash := 0
	for _, c := range s {
		hash = 31*hash + int(c)
	}
	// 确保返回正数
	if hash < 0 {
		hash = -hash
	}
	return hash
}

// GetGlobalStripedLock 获取全局分条锁实例
func GetGlobalStripedLock() *StripedLock {
	return globalStripedLock
}
