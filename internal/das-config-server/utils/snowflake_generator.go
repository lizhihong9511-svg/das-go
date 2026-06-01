package utils

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// Snowflake53Generator 53位安全雪花ID生成器（兼容JavaScript精度）
// 位分配：
//   - 41位时间戳（支持69年）
//   - 5位工作节点（0-31）
//   - 7位序列号（每毫秒128个ID）
type Snowflake53Generator struct {
	mutex          sync.Mutex
	epoch          int64
	workerID       int64
	lastTime       int64
	sequence       int64
	maxWorkerID    int64
	maxSequence    int64
	timestampShift int
	workerIDShift  int
}

// NewSnowflake53Generator 创建ID生成器
func NewSnowflake53Generator(workerID int64) *Snowflake53Generator {
	return NewSnowflake53GeneratorWithEpoch(workerID, 1704067200000) // 2024-01-01 00:00:00 UTC
}

// NewSnowflake53GeneratorWithEpoch 创建ID生成器（使用自定义起始时间）
func NewSnowflake53GeneratorWithEpoch(workerID, epoch int64) *Snowflake53Generator {
	maxWorkerID := int64((1 << 5) - 1) // 5 bits for worker ID
	if workerID < 0 || workerID > maxWorkerID {
		panic("Worker ID must be between 0 and " + string(rune(maxWorkerID)))
	}

	return &Snowflake53Generator{
		epoch:          epoch,
		workerID:       workerID,
		maxWorkerID:    maxWorkerID,
		maxSequence:    (1 << 7) - 1, // 7 bits for sequence
		timestampShift: 12,           // 5 bits worker + 7 bits sequence
		workerIDShift:  7,            // 7 bits sequence
	}
}

// NextID 生成下一个ID
func (s *Snowflake53Generator) NextID() (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	currentTime := s.currentTime()
	if currentTime < s.lastTime {
		return 0, errors.New("Clock moved backwards. Refusing to generate id")
	}

	if currentTime == s.lastTime {
		s.sequence = (s.sequence + 1) & s.maxSequence
		if s.sequence == 0 {
			currentTime = s.waitForNextMillis(currentTime)
		}
	} else {
		s.sequence = 0
	}

	s.lastTime = currentTime

	id := ((currentTime << s.timestampShift) |
		(s.workerID << s.workerIDShift) |
		s.sequence)

	return id, nil
}

// currentTime 获取当前时间戳（相对于起始时间）
func (s *Snowflake53Generator) currentTime() int64 {
	return time.Now().UnixMilli() - s.epoch
}

// waitForNextMillis 等待下一毫秒
func (s *Snowflake53Generator) waitForNextMillis(currentTime int64) int64 {
	newTime := s.currentTime()
	for newTime <= currentTime {
		newTime = s.currentTime()
	}
	return newTime
}

// Snowflake52Generator 52位安全雪花ID生成器（兼容JavaScript精度）
// 位分配：
//   - 41位时间戳（支持69年）
//   - 5位工作节点（0-31）
//   - 6位序列号（每毫秒64个ID）
type Snowflake52Generator struct {
	mutex          sync.Mutex
	epoch          int64
	workerID       int64
	lastTime       int64
	sequence       int64
	maxWorkerID    int64
	maxSequence    int64
	timestampShift int
	workerIDShift  int
}

// NewSnowflake52Generator 创建ID生成器
func NewSnowflake52Generator(workerID int64) *Snowflake52Generator {
	return NewSnowflake52GeneratorWithEpoch(workerID, 1704067200000) // 2024-01-01 00:00:00 UTC
}

// NewSnowflake52GeneratorWithEpoch 创建ID生成器（使用自定义起始时间）
func NewSnowflake52GeneratorWithEpoch(workerID, epoch int64) *Snowflake52Generator {
	maxWorkerID := int64((1 << 5) - 1) // 5 bits for worker ID
	if workerID < 0 || workerID > maxWorkerID {
		panic("Worker ID must be between 0 and " + string(rune(maxWorkerID)))
	}

	return &Snowflake52Generator{
		epoch:          epoch,
		workerID:       workerID,
		maxWorkerID:    maxWorkerID,
		maxSequence:    (1 << 6) - 1, // 6 bits for sequence
		timestampShift: 11,           // 5 bits worker + 6 bits sequence
		workerIDShift:  6,            // 6 bits sequence
	}
}

// NextID 生成下一个ID
func (s *Snowflake52Generator) NextID() (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	currentTime := s.currentTime()
	if currentTime < s.lastTime {
		return 0, errors.New("Clock moved backwards. Refusing to generate id")
	}

	if currentTime == s.lastTime {
		s.sequence = (s.sequence + 1) & s.maxSequence
		if s.sequence == 0 {
			currentTime = s.waitForNextMillis(currentTime)
		}
	} else {
		s.sequence = 0
	}

	s.lastTime = currentTime

	id := ((currentTime << s.timestampShift) |
		(s.workerID << s.workerIDShift) |
		s.sequence)

	return id, nil
}

// currentTime 获取当前时间戳（相对于起始时间）
func (s *Snowflake52Generator) currentTime() int64 {
	return time.Now().UnixMilli() - s.epoch
}

// waitForNextMillis 等待下一毫秒
func (s *Snowflake52Generator) waitForNextMillis(currentTime int64) int64 {
	newTime := s.currentTime()
	for newTime <= currentTime {
		newTime = s.currentTime()
	}
	return newTime
}

// 全局雪花ID生成器实例（workerID=1）
var globalSnowflakeGenerator = NewSnowflake53Generator(1)

// GenerateSnowflakeID 生成雪花ID（线程安全）
// 对应Java: IDGenerator.nextId()
func GenerateSnowflakeID() int64 {
	id, err := globalSnowflakeGenerator.NextID()
	if err != nil {
		// 如果生成失败，使用时间戳作为备用方案
		log.Errorf("生成雪花ID失败: %v，使用时间戳作为备用方案", err)
		return time.Now().UnixMilli()
	}
	return id
}

// GenerateSnowflakeIDStr 生成雪花ID字符串（线程安全）
// 对应Java: IDGenerator.nextId()
func GenerateSnowflakeIDStr() string {
	id, err := globalSnowflakeGenerator.NextID()
	if err != nil {
		// 如果生成失败，使用时间戳作为备用方案
		log.Errorf("生成雪花ID失败: %v，使用时间戳作为备用方案", err)
		return strconv.FormatInt(time.Now().UnixMilli(), 10)
	}
	return strconv.FormatInt(id, 10)
}
