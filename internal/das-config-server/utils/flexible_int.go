package utils

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
)

// FlexibleInt 灵活的整型类型，支持从字符串或数字解析
// 用于处理前端可能传递字符串格式的整型参数
type FlexibleInt int

// UnmarshalJSON 实现json.Unmarshaler接口
// 支持从字符串或数字自动转换为整型
func (fi *FlexibleInt) UnmarshalJSON(data []byte) error {
	// 尝试直接解析为数字
	var num float64
	if err := json.Unmarshal(data, &num); err == nil {
		*fi = FlexibleInt(int(num))
		return nil
	}

	// 尝试解析为字符串，然后转换为数字
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		if str == "" {
			*fi = 0
			return nil
		}
		val, err := strconv.Atoi(str)
		if err != nil {
			return err
		}
		*fi = FlexibleInt(val)
		return nil
	}

	return &json.UnmarshalTypeError{
		Value: string(data),
		Type:  nil,
	}
}

// MarshalJSON 实现json.Marshaler接口
func (fi FlexibleInt) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(fi))
}

// ToInt 转换为int
func (fi FlexibleInt) ToInt() int {
	return int(fi)
}

// Value 实现driver.Valuer接口，用于GORM数据库操作
func (fi FlexibleInt) Value() (driver.Value, error) {
	return int64(fi), nil
}

// Scan 实现sql.Scanner接口，用于GORM数据库操作
func (fi *FlexibleInt) Scan(value interface{}) error {
	if value == nil {
		*fi = 0
		return nil
	}

	switch v := value.(type) {
	case int64:
		*fi = FlexibleInt(int(v))
	case int32:
		*fi = FlexibleInt(int(v))
	case int16:
		*fi = FlexibleInt(int(v))
	case int8:
		*fi = FlexibleInt(int(v))
	case int:
		*fi = FlexibleInt(v)
	case uint64:
		*fi = FlexibleInt(int(v))
	case uint32:
		*fi = FlexibleInt(int(v))
	case uint16:
		*fi = FlexibleInt(int(v))
	case uint8:
		*fi = FlexibleInt(int(v))
	case float64:
		*fi = FlexibleInt(int(v))
	case float32:
		*fi = FlexibleInt(int(v))
	case []byte:
		val, err := strconv.Atoi(string(v))
		if err != nil {
			return err
		}
		*fi = FlexibleInt(val)
	case string:
		val, err := strconv.Atoi(v)
		if err != nil {
			return err
		}
		*fi = FlexibleInt(val)
	default:
		return fmt.Errorf("cannot scan type %T into FlexibleInt", value)
	}

	return nil
}
