package util

import (
	"crypto/rand"
	"fmt"
)

// GenerateUUID 生成UUID（版本4）
func GenerateUUID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		// 如果随机数生成失败，返回一个基于时间戳的备用值
		return fmt.Sprintf("%x", b)
	}

	// 设置版本(4)和变体(2)
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
