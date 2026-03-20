package utils

import (
	"fmt"
	"time"
)

// generateUUID 生成UUID（简化实现）
func generateUUID() string {
	return fmt.Sprintf("%d-%d", time.Now().Unix(), time.Now().Nanosecond())
}
