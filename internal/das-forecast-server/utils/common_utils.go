// Package utils 提供 das-forecast-server 通用工具方法。
package utils

import (
	"crypto/rand"
	"fmt"
	"time"
)

// ID 字符集：大小写字母 + 数字（base62），用于生成主键 ID。
const idAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// IDLength 生成的随机 ID 长度。
// 取值 11 时，单实例碰撞概率极低（约 62^11 ≈ 5.2e19）。
const IDLength = 11

// GenerateID 生成一个 11 位 base62 随机字符串，用作主键 ID。
//
// 示例：zTz1Rk1bS4T
//
// 使用 crypto/rand 读取加密级随机字节，避免 math/rand 在并发场景下
// 锁竞争导致的种子冲突。若 crypto/rand 读取失败（极少发生），
// 降级为基于纳秒时间戳的备选值，保证返回值非空。
func GenerateID() string {
	b := make([]byte, IDLength)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	for i := range b {
		b[i] = idAlphabet[int(b[i])%len(idAlphabet)]
	}
	return string(b)
}
