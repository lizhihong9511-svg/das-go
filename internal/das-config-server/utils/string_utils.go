package utils

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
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

// GenerateRandomID 生成一个随机ID
// 使用时间戳和随机数组合的方式生成唯一ID
func GenerateRandomID() string {
	// 获取当前时间戳
	timestamp := time.Now().UnixNano()

	// 生成一个大随机数
	max := new(big.Int)
	max.Exp(big.NewInt(2), big.NewInt(128), nil) // 2^128 是一个非常大的数
	randomNum, err := rand.Int(rand.Reader, max)
	if err != nil {
		// 如果随机数生成失败，使用时间戳加上一个简单随机数
		return fmt.Sprintf("%d%d", timestamp, time.Now().UnixNano()%1000000)
	}

	// 组合时间戳和随机数
	return fmt.Sprintf("%d%s", timestamp, randomNum.String())
}

// ConvertParamArrayToObject 将参数数组转换为对象
// 输入是一个JSON数组字符串，数组中每个元素包含name和default字段
// 输出是一个JSON对象，以name为键，default为值
func ConvertParamArrayToObject(jsonArrayStr string) (string, error) {
	var jsonArray []map[string]interface{}

	// 解析输入的JSON数组字符串
	if err := json.Unmarshal([]byte(jsonArrayStr), &jsonArray); err != nil {
		return "", fmt.Errorf("解析JSON数组失败: %v", err)
	}

	// 创建结果映射
	result := make(map[string]interface{})

	// 遍历数组，提取name和default字段
	for _, item := range jsonArray {
		name, ok := item["name"].(string)
		if !ok {
			continue // 如果name字段不存在或不是字符串类型，跳过此项
		}

		defaultValue := item["default"]
		result[name] = defaultValue
	}

	// 将结果映射转换回JSON字符串
	resultBytes, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("转换结果为JSON失败: %v", err)
	}

	return string(resultBytes), nil
}

// Contains 判断切片是否包含字符串
func Contains(list []*string, item string) bool {
	if list == nil {
		return false
	}
	for _, s := range list {
		if *s == item {
			return true
		}
	}
	return false
}
