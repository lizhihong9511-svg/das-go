// Package utils 通用工具函数
package utils

import (
	"math"
	"strconv"

	"github.com/google/uuid"
)

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// NumUtils 数值工具类
type NumUtils struct{}

// ToNumFloat32 将 *float32 转换为 float32，nil 则返回 0
func ToNumFloat32(num *float32) float32 {
	if num == nil {
		return 0.0
	}
	return *num
}

// ToNumFloat64 将 *float64 转换为 float64，nil 则返回 0
func ToNumFloat64(num *float64) float64 {
	if num == nil {
		return 0.0
	}
	return *num
}

// DoubleToFloat 将 *float64 转换为 float32，nil 则返回 0
func DoubleToFloat(num *float64) float32 {
	if num == nil {
		return 0
	}
	return float32(*num)
}

// Percent 计算百分比 (num1/num2 * 100)
// 如果 num1 == num2 返回 100
// 如果 num2 == 0 返回 nil (用 *float32 表示)
func Percent(num1, num2 *float32) *float32 {
	if num1 != nil && num2 != nil {
		if *num1 == *num2 {
			result := float32(100)
			return &result
		}
		if *num2 == 0 {
			return nil
		}
		result := *num1 / *num2 * 100
		return &result
	}
	return nil
}

// ParseFloat 解析字符串为 float32
// 如果字符串为空或解析失败返回 nil
func ParseFloat(s string) *float32 {
	if s == "" {
		return nil
	}
	val, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return nil
	}
	result := float32(val)
	return &result
}

// ReserveDecimal 四舍五入保留指定小数位
func ReserveDecimal(v *float32, num int) *float32 {
	if v == nil {
		return nil
	}
	factor := math.Pow(10, float64(num))
	result := float32(math.Round(float64(*v)*factor) / factor)
	return &result
}

// IsZeroFloat32 判断 float32 是否接近零（指定精度）
func IsZeroFloat32(v float32, scale int) bool {
	factor := math.Pow(10, float64(scale))
	return math.Abs(float64(v)) < 1/factor
}

// IsZeroFloat64 判断 float64 是否接近零（指定精度）
func IsZeroFloat64(v float64, scale int) bool {
	factor := math.Pow(10, float64(scale))
	return math.Abs(v) < 1/factor
}

// MaxFloat32Slice 获取 float32 数组中的最大值
func MaxFloat32Slice(floats []float32) float32 {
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

// AverageFloat32List 计算 float32 列表的平均值
func AverageFloat32List(numbers []*float32) float32 {
	if len(numbers) == 0 {
		return 0.0
	}
	var sum float32 = 0.0
	count := 0
	for _, number := range numbers {
		if number == nil {
			continue
		}
		sum += *number
		count++
	}
	if count == 0 {
		return 0.0
	}
	return sum / float32(count)
}

// MaxFloat32List 获取 float32 列表中的最大值
func MaxFloat32List(numbers []*float32) float32 {
	if len(numbers) == 0 {
		return 0.0
	}
	max := float32(0.0)
	for _, number := range numbers {
		if number == nil {
			continue
		}
		if *number > max {
			max = *number
		}
	}
	return max
}

// AverageFloat32 计算 float32 切片的平均值（非指针版本）
func AverageFloat32(numbers []float32) float32 {
	if len(numbers) == 0 {
		return 0.0
	}
	var sum float32 = 0.0
	for _, number := range numbers {
		sum += number
	}
	return sum / float32(len(numbers))
}
