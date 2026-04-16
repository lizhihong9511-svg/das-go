package utils

import (
	"math"
	"strconv"
	"strings"
)

// ParseLong 将对象解析为长整型
func ParseLong(obj interface{}) *int64 {
	if obj == nil {
		return nil
	}

	var s string
	switch v := obj.(type) {
	case string:
		s = v
	case int:
		s = strconv.Itoa(v)
	case int64:
		s = strconv.FormatInt(v, 10)
	case float64:
		s = strconv.FormatFloat(v, 'f', -1, 64)
	default:
		s = ""
	}

	s = strings.TrimSpace(s)
	if s == "" || s == "null" {
		return nil
	}

	result, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return &[]int64{0}[0] // 返回0的指针
	}
	return &result
}

// ToNumFloat 将浮点数转换为数字（处理nil情况）
func ToNumFloat(num *float32) float32 {
	if num == nil {
		return 0.0
	}
	return *num
}

// ToNumDouble 将双精度浮点数转换为数字（处理nil情况）
func ToNumDouble(num *float64) float64 {
	if num == nil {
		return 0.0
	}
	return *num
}

// Percent 计算百分比
func Percent(num1, num2 *float32) *float32 {
	if num1 != nil && num2 != nil {
		if math.Abs(float64(*num1-*num2)) < 1e-9 {
			result := float32(100.0)
			return &result
		}

		if math.Abs(float64(*num2)) < 1e-9 {
			return nil
		}

		result := *num1 / *num2 * 100.0
		return &result
	}
	return nil
}

// ParseFloat 解析字符串为浮点数
func ParseFloat(s string) *float32 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	result, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return nil
	}

	f32 := float32(result)
	return &f32
}

// ReserveDecimal 四舍五入保留多少位小数
func ReserveDecimal(v *float32, num int) *float32 {
	if v == nil {
		return nil
	}

	pow := math.Pow10(num)
	result := float32(math.Round(float64(*v)*pow) / pow)
	return &result
}

// Max 在浮点数组中找到最大值
func Max(floats []float32) float32 {
	if len(floats) == 0 {
		return 0
	}

	temp := float32(0)
	for _, v := range floats {
		if v > temp {
			temp = v
		}
	}
	return temp
}

// Average 计算浮点数列表的平均值
func Average(numbers []float32) float32 {
	if len(numbers) == 0 {
		return 0.0
	}

	var sum float32 = 0.0
	for _, number := range numbers {
		sum += number
	}
	return sum / float32(len(numbers))
}
