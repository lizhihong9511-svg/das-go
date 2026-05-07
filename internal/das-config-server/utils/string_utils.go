package utils

import (
	"strconv"
	"strings"
)

// PtrToString 将字符串转换为字符串指针
func PtrToString(s string) *string {
	return &s
}

// SplitAndTrim 切割字符串并去除空格
func SplitAndTrim(s, sep string) []string {
	if s == "" {
		return []string{}
	}

	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

// SplitToSlice 简单的字符串切割
func SplitToSlice(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, sep)
}

// ... existing code ...

// Int32ToString 将int32转换为字符串
func Int32ToString(i int32) string {
	return strconv.FormatInt(int64(i), 10)
}
