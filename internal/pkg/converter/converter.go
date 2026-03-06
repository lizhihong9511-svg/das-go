package converter

import (
	"database/sql"
	"strconv"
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
