package converter

import (
	"database/sql"
	"strconv"
	"time"
)

func Int64ToString(v int64) string {
	return strconv.FormatInt(v, 10)
}

func NullInt64ToString(v sql.NullInt64) string {
	if v.Valid {
		return strconv.FormatInt(v.Int64, 10)
	}
	return "0"
}

func NullStringToString(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func NullInt64ToStringPtr(v sql.NullInt64) *string {
	if v.Valid {
		s := strconv.FormatInt(v.Int64, 10)
		return &s
	}
	return nil
}
func Int64PtrToNullInt64(v *int64) sql.NullInt64 {
	if v == nil || *v == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func StringToNullString(v string) sql.NullString {
	return sql.NullString{
		String: v,
		Valid:  v != "",
	}
}
func Int64ToNullInt64(v int64) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: v, Valid: true}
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
