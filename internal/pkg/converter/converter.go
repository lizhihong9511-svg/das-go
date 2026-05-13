package converter

import (
	"strconv"
	"time"
)

func Int64ToString(v int64) string {
	return strconv.FormatInt(v, 10)
}

// StringPtr 将 string 转换为 *string
func StringPtr(s string) *string {
	return &s
}

// StringValue 将 *string 转换为 string，nil 时返回空字符串
func StringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// IntPtr 将 int 转换为 *int
func IntPtr(i int) *int {
	return &i
}

// IntValue 将 *int 转换为 int，nil 时返回 0
func IntValue(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

// Int64Ptr 将 int64 转换为 *int64
func Int64Ptr(i int64) *int64 {
	return &i
}

func Float64Value(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
func Float64Prt(v float64) *float64 {
	return &v
}

// Int64Value 将 *int64 转换为 int64，nil 时返回 0
func Int64Value(i *int64) int64 {
	if i == nil {
		return 0
	}
	return *i
}

// TimePtr 将 time.Time 转换为 *time.Time
func TimePtr(t time.Time) *time.Time {
	return &t
}

// TimeValue 将 *time.Time 转换为 time.Time，nil 时返回零值
func TimeValue(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
