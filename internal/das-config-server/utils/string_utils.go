package utils

import (
	"encoding/json"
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

// IsJSONStr 检查字符串是否为有效的JSON格式
// 参数 s: 待检查的字符串
// 返回: 如果是有效的JSON格式返回true，否则返回false
func IsJSONStr(s string) bool {
	if s == "" {
		return false
	}

	// 去除首尾空格
	s = strings.TrimSpace(s)

	// 尝试解析JSON
	var js json.RawMessage
	return json.Unmarshal([]byte(s), &js) == nil
}
