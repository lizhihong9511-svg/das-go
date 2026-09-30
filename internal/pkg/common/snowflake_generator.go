package common

import (
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// ----------------------------------------------------------------------------
// Java Hutool Snowflake 兼容实现
// ----------------------------------------------------------------------------
// 与 cn.hutool.core.lang.Snowflake (Hutool 5.x) 保持完全一致。
//
// 位分配 (64 bit):
//   - 1 bit  符号位 (固定为 0，表示正数)
//   - 41 bit 时间戳相对值 (相对 twepoch 的毫秒数，可用约 69 年)
//   - 5 bit  数据中心 ID (dataCenterId, 0~31)
//   - 5 bit  工作节点 ID (workerId,    0~31)
//   - 12 bit 序列号     (sequence,    0~4095, 同 ms 内自增)
//
// 默认 twepoch = 1288834974657 (Thu, 04 Nov 2010 01:42:54.657 GMT),
// 与 Java DEFAULT_TWEPOCH 完全一致，可保证跨语言生成的 ID 数值大小同一量级。
//
// 启用随机序列号上限 (randomSequenceLimit) 可避免「同 ms sequence=0」导致的偶数 ID 问题。
// ----------------------------------------------------------------------------

const (
	// DefaultTwEpoch Java Hutool 默认起始时间：Thu, 04 Nov 2010 01:42:54.657 GMT
	DefaultTwEpoch int64 = 1288834974657

	// DefaultTimeOffset Java Hutool 默认时钟回拨容忍：2 秒
	DefaultTimeOffset int64 = 2000

	workerIDBits     int64 = 5
	dataCenterIDBits int64 = 5
	sequenceBits     int64 = 12

	maxWorkerID     int64 = -1 ^ (-1 << workerIDBits)     // 31
	maxDataCenterID int64 = -1 ^ (-1 << dataCenterIDBits) // 31
	maxSequence     int64 = -1 ^ (-1 << sequenceBits)     // 4095

	workerIDShift      = sequenceBits                // 12
	dataCenterIDShift  = sequenceBits + workerIDBits // 17
	timestampLeftShift = sequenceBits + workerIDBits +
		dataCenterIDBits // 22
)

// SnowflakeGenerator 雪花 ID 生成器（线程安全、与 Hutool Snowflake 兼容）。
type SnowflakeGenerator struct {
	mu sync.Mutex

	twepoch             int64
	workerID            int64
	dataCenterID        int64
	useSystemClock      bool
	timeOffset          int64
	randomSequenceLimit int64

	sequence      int64
	lastTimestamp int64
}

// SnowflakeOption 配置函数
type SnowflakeOption func(*SnowflakeGenerator)

// WithEpoch 自定义 epoch (毫秒)。生产环境慎用：会导致历史 ID 重复。
func WithEpoch(epoch int64) SnowflakeOption {
	return func(s *SnowflakeGenerator) {
		s.twepoch = epoch
	}
}

// WithDataCenterID 设置数据中心 ID (0..31)
func WithDataCenterID(id int64) SnowflakeOption {
	return func(s *SnowflakeGenerator) {
		s.dataCenterID = id
	}
}

// WithTimeOffset 设置允许的时钟回拨毫秒数
func WithTimeOffset(offset int64) SnowflakeOption {
	return func(s *SnowflakeGenerator) {
		s.timeOffset = offset
	}
}

// WithRandomSequenceLimit 设置随机序列号上限 (>1 && < 4095),
// 用于解决「sequence=0 偶数 ID」问题。0 表示禁用。
func WithRandomSequenceLimit(limit int64) SnowflakeOption {
	return func(s *SnowflakeGenerator) {
		s.randomSequenceLimit = limit
	}
}

// NewSnowflakeGenerator 创建与 Java Hutool Snowflake 兼容的 ID 生成器。
// 默认 workerID=2（与 das-config-server 的 workerID=1 隔离）。
func NewSnowflakeGenerator(workerID int64, opts ...SnowflakeOption) *SnowflakeGenerator {
	if workerID < 0 || workerID > maxWorkerID {
		panic(fmt.Sprintf("workerID must be in [0,%d]", maxWorkerID))
	}
	s := &SnowflakeGenerator{
		twepoch:             DefaultTwEpoch,
		workerID:            workerID,
		dataCenterID:        0,
		useSystemClock:      false,
		timeOffset:          DefaultTimeOffset,
		randomSequenceLimit: 1, // 1 表示不启用随机 sequence (Java 行为)
		sequence:            0,
		lastTimestamp:       -1,
	}
	for _, opt := range opts {
		opt(s)
	}
	// dataCenterID 必须 ≤ maxDataCenterID
	if s.dataCenterID < 0 || s.dataCenterID > maxDataCenterID {
		panic(fmt.Sprintf("dataCenterID must be in [0,%d]", maxDataCenterID))
	}
	return s
}

// NextID 生成下一个 ID (int64)。线程安全。
// 完全对应 Java: cn.hutool.core.lang.Snowflake#nextId()
func (s *SnowflakeGenerator) NextID() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	timestamp := s.genTime()
	if timestamp < s.lastTimestamp {
		if s.lastTimestamp-timestamp < s.timeOffset {
			// 在容许回拨范围内 (e.g. NTP 校时): 使用上次时间
			timestamp = s.lastTimestamp
		} else {
			return 0, fmt.Errorf("clock moved backwards, refusing to generate id for %d ms",
				s.lastTimestamp-timestamp)
		}
	}

	if timestamp == s.lastTimestamp {
		// 同一毫秒内: sequence 自增
		sequence := (s.sequence + 1) & maxSequence
		if sequence == 0 {
			// 序列号溢出, 自旋等到下一毫秒
			timestamp = s.tilNextMillis(s.lastTimestamp)
		}
		s.sequence = sequence
	} else {
		// 新一毫秒: 可选用随机 sequence, 避免偶数 ID 问题
		if s.randomSequenceLimit > 1 {
			s.sequence = rand.Int63n(s.randomSequenceLimit)
		} else {
			s.sequence = 0
		}
	}

	s.lastTimestamp = timestamp

	return ((timestamp - s.twepoch) << timestampLeftShift) |
		(s.dataCenterID << dataCenterIDShift) |
		(s.workerID << workerIDShift) |
		s.sequence, nil
}

// genTime 取当前毫秒时间戳
func (s *SnowflakeGenerator) genTime() int64 {
	if s.useSystemClock {
		// 预留: 可接入 SystemClock (Hutool 风格); 当前直接走 time.Now()
		return time.Now().UnixMilli()
	}
	return time.Now().UnixMilli()
}

// tilNextMillis 自旋等到下一毫秒
func (s *SnowflakeGenerator) tilNextMillis(lastTimestamp int64) int64 {
	timestamp := s.genTime()
	for timestamp == lastTimestamp {
		timestamp = s.genTime()
	}
	if timestamp < lastTimestamp {
		panic(fmt.Sprintf("clock moved backwards during tilNextMillis, %d vs %d",
			timestamp, lastTimestamp))
	}
	return timestamp
}

// ParseID 反解 ID, 返回 (生成时间, 数据中心ID, 工作节点ID, sequence)
func (s *SnowflakeGenerator) ParseID(id int64) (genTime time.Time, dcID, wID, seq int64) {
	genMillis := (id >> timestampLeftShift) + s.twepoch
	dcID = (id >> dataCenterIDShift) & maxDataCenterID
	wID = (id >> workerIDShift) & maxWorkerID
	seq = id & maxSequence
	return time.UnixMilli(genMillis).UTC(), dcID, wID, seq
}

// GetGenerateDateTime 反解 ID 的生成时间 (UTC)
func (s *SnowflakeGenerator) GetGenerateDateTime(id int64) time.Time {
	millis := (id >> timestampLeftShift) + s.twepoch
	return time.UnixMilli(millis).UTC()
}

// ----------------------------------------------------------------------------
// 全局默认生成器
// ----------------------------------------------------------------------------
// workerID=2: 与 das-config-server 的 workerID=1 隔离,
// 保证两服务在同一毫秒内产出不同的 ID (低 12 位+5 位 worker 不同)。
//
// dataCenterID=0: 单机房部署时所有服务用同一 DC, 跨机房请按需调整。
// ----------------------------------------------------------------------------

var globalSnowflake = NewSnowflakeGenerator(2)

// GenerateSnowflakeID 生成雪花 ID (int64)。
// 对应 Java: cn.hutool.core.lang.Snowflake#nextId()
// 理论零碰撞 (workerID 隔离 + 12-bit sequence)。
func GenerateSnowflakeID() int64 {
	id, err := globalSnowflake.NextID()
	if err != nil {
		// 时钟回拨时降级为纳秒时间戳, 极高概率仍唯一 (纳秒精度远高于毫秒)
		log.Errorf("生成雪花 ID 失败: %v, 使用时间戳作为备用方案", err)
		return time.Now().UnixNano()
	}
	return id
}

// GenerateSnowflakeIDStr 生成雪花 ID 字符串 (19 位纯数字)。
// 示例: 2104857831735414784。理论零碰撞。
func GenerateSnowflakeIDStr() string {
	id, err := globalSnowflake.NextID()
	if err != nil {
		log.Errorf("生成雪花 ID 失败: %v, 使用时间戳作为备用方案", err)
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return strconv.FormatInt(id, 10)
}

// GenerateSnowflakeIDWithError 同 GenerateSnowflakeID, 但返回错误。
// 调用方可在需要区分「正常生成」与「降级」时选用。
func GenerateSnowflakeIDWithError() (int64, error) {
	return globalSnowflake.NextID()
}

// 防止 errors 包导入被 IDE 误删 (上面 NextID 已使用)
var _ = errors.New
