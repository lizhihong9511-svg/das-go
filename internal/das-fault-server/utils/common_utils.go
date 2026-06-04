package utils

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

/**
 * @author wangshuo1
 * @time 2026/5/29 14:03
 * @desc
 * @version 1.0
 */

// Equals 通用相等判断
func Equals[T comparable](a, b T) bool {
	return a == b
}

func NotEquals[T comparable](a, b T) bool {
	return a != b
}

// ------------------------------ 1. 集合/切片工具------------------------------

// Contains 通用泛型：判断切片是否包含元素 (== 可比较类型)
func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// IsEmpty 判断切片是否为空 (nil / 长度0)
func IsEmpty[T any](slice []T) bool {
	return len(slice) == 0
}

// IsNotEmpty 判断切片非空
func IsNotEmpty[T any](slice []T) bool {
	return !IsEmpty(slice)
}

// ToSet 将切片转成 map 结构的 Set (O(1) 查询)
func ToSet[T comparable](slice []T) map[T]struct{} {
	set := make(map[T]struct{}, len(slice))
	for _, item := range slice {
		set[item] = struct{}{}
	}
	return set
}

// ContainsByFunc 自定义规则判断包含（如按 DTO 的 Id 判断）
func ContainsByFunc[T any](slice []T, predicate func(item T) bool) bool {
	for _, item := range slice {
		if predicate(item) {
			return true
		}
	}
	return false
}

// IntersectByFunc 通用求交集：A 与 B 的交集，通过自定义函数判断相等
func IntersectByFunc[T any](A, B []T, equal func(a, b T) bool) []T {
	var result []T
	for _, a := range A {
		// 判断 B 中是否包含 a
		if ContainsByFunc(B, func(b T) bool {
			return equal(a, b)
		}) {
			result = append(result, a)
		}
	}
	return result
}

// RemoveAllByFunc 通用批量移除：从 source 中移除所有在 toRemove 里的元素
func RemoveAllByFunc[T any](source, toRemove []T, equal func(a, b T) bool) []T {
	var result []T
	for _, item := range source {
		// 如果不在要删除的列表里，就保留
		if !ContainsByFunc(toRemove, func(t T) bool {
			return equal(item, t)
		}) {
			result = append(result, item)
		}
	}
	return result
}

// ------------------------------ 2. 字符串工具 ------------------------------

// IsBlank 字符串为空/全空格
func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// IsNotBlank 字符串非空
func IsNotBlank(s string) bool {
	return !IsBlank(s)
}

// DefaultStr 如果字符串为空，返回默认值
func DefaultStr(s, def string) string {
	if IsBlank(s) {
		return def
	}
	return s
}

// ------------------------------ 3. 数字/转换工具 ------------------------------

// ParseInt 字符串转 int，失败返回 0
func ParseInt(s string) int {
	num, _ := strconv.Atoi(s)
	return num
}

// ParseInt64 字符串转 int64，失败返回 0
func ParseInt64(s string) int64 {
	num, _ := strconv.ParseInt(s, 10, 64)
	return num
}

// ------------------------------ 4. JSON 工具------------------------------

// ToJsonString 对象转 JSON 字符串
func ToJsonString(v any) string {
	bs, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("json error: %v", err)
	}
	return string(bs)
}

// ParseJson 解析 JSON 到对象
func ParseJson(data string, v any) error {
	return json.Unmarshal([]byte(data), v)
}

// ------------------------------ 5. 指针工具 ------------------------------

// ValueOrDefault 获取指针值，nil 则返回对应类型零值
func ValueOrDefault[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
