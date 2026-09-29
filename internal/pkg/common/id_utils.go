package common

import (
	"crypto/rand"
	"fmt"
	"time"
)

// GenerateID 生成全局唯一的字符串型主键 ID。
//
// 实现：基于 Snowflake 雪花算法，与 Java cn.hutool.core.lang.Snowflake 完全兼容。
//
//			-
//			- 41 bit 时间戳相对值（毫秒，twepoch=2010-11-04 01:42:54.657 GMT）
//			- 5 bit  数据中心 ID
//			- 5 bit  工作节点 ID
//			- 12 bit 序列号（每毫秒最多 4096 个 ID）
//		  - 12 bit 序列号（每毫秒最多 4096 个 ID）
//			- 单实例：每毫秒最多 4096 个 ID，约 69 年内理论零碰撞；
//			- 多实例：通过 workerID + dataCenterID 隔离；
//			  本服务使用 workerID=2，与 das-config-server 的 workerID=1 错开；
//			- 时钟回拨：容忍 2 秒内回拨（NTP 校时）；超过则降级为纳秒时间戳。
//		  - 时钟回拨：容忍 2 秒内回拨（NTP 校时）；超过则降级为纳秒时间戳。
//		- 多实例：通过 workerID + dataCenterID 隔离；
//		  本服务使用 workerID=2，与 das-config-server 的 workerID=1 错开；
//		- 时钟回拨：容忍 2 秒内回拨（NTP 校时）；超过则降级为纳秒时间戳。
//	  - 时钟回拨：容忍 2 秒内回拨（NTP 校时）；超过则降级为纳秒时间戳。
//
// 返回示例：2104857831735414784（19 位纯数字字符串，便于直接入库到 number/bigint 列）。
//
// 旧实现为 11 位 base62 随机字符串，存在生日悖论下碰撞问题，已废弃但保留别名以兼容历史调用。
func GenerateID() string {
	return GenerateSnowflakeIDStr()
}

// ID 字符集：大小写字母 + 数字（base62），用于生成主键 ID。
const idAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// IDLength 生成的随机 ID 长度。
// 取值 11 时，单实例碰撞概率极低（约 62^11 ≈ 5.2e19）。
const IDLength = 11

// GenerateIDZM 生成一个 11 位 base62 随机字符串，用作主键 ID。
//
// 示例：zTz1Rk1bS4T
//
// 使用 crypto/rand 读取加密级随机字节，避免 math/rand 在并发场景下
// 锁竞争导致的种子冲突。若 crypto/rand 读取失败（极少发生），
// 降级为基于纳秒时间戳的备选值，保证返回值非空。
func GenerateIDZM() string {
	b := make([]byte, IDLength)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	for i := range b {
		b[i] = idAlphabet[int(b[i])%len(idAlphabet)]
	}
	return string(b)
}
