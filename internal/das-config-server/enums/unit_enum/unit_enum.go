package unit_enum

import (
	"encoding/json"
	"fmt"
)

// UnitEnum 单位枚举
type UnitEnum struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

var (
	// TIMES 表示次数单位
	TIMES = UnitEnum{Label: "Times", Description: "次"}

	// MINUTES 表示分钟单位
	MINUTES = UnitEnum{Label: "Minutes", Description: "分钟"}

	// TIMESORMINUTES 表示次数/时间单位
	TIMESORMINUTES = UnitEnum{Label: "TimesOrMinutes", Description: "次数/时间"}
)

// unitEnums 单位枚举映射
var unitEnums = map[string]UnitEnum{
	"Times":          TIMES,
	"Minutes":        MINUTES,
	"TimesOrMinutes": TIMESORMINUTES,
}

// GetUnitByLabel 根据标签获取单位枚举
func GetUnitByLabel(label string) (UnitEnum, error) {
	if unit, exists := unitEnums[label]; exists {
		return unit, nil
	}
	return UnitEnum{}, fmt.Errorf("无效的 UnitEnum label: %s", label)
}

// String 返回枚举的字符串表示
func (u UnitEnum) String() string {
	return u.Label
}

// Desc 返回枚举的描述
func (u UnitEnum) Desc() string {
	return u.Description
}

func (u *UnitEnum) UnmarshalJSON(data []byte) error {
	var label string
	if err := json.Unmarshal(data, &label); err != nil {
		return err
	}
	if unit, exists := unitEnums[label]; exists {
		*u = unit
		return nil
	}
	return fmt.Errorf("无效的 UnitEnum: %s", label)
}

func (u UnitEnum) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.Label)
}
