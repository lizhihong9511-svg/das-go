package enums

import (
	"database/sql/driver"
	"fmt"
)

// BalanceStatus 平衡状态枚举
type BalanceStatus string

const (
	// BalanceStatusHasBalance 已经是平衡状态
	BalanceStatusHasBalance BalanceStatus = "HAS_BALANCE"
	// BalanceStatusNoBalance 未平衡状态
	BalanceStatusNoBalance BalanceStatus = "NO_BALANCE"
	// BalanceStatusNoBalanceHandling 未平衡处于调节平衡中
	BalanceStatusNoBalanceHandling BalanceStatus = "NO_BALANCE_HANDLING"
)

// Value 实现 driver.Valuer 接口
func (b BalanceStatus) Value() (driver.Value, error) {
	return string(b), nil
}

// Scan 实现 sql.Scanner 接口
func (b *BalanceStatus) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		*b = BalanceStatus(v)
	case []byte:
		*b = BalanceStatus(string(v))
	default:
		return fmt.Errorf("cannot scan type %T into BalanceStatus", value)
	}
	return nil
}

// DataType 数据类型枚举
type DataType string

const (
	DataTypeHistoryPointCount DataType = "HISTORY_POINT_COUNT" // 历史点计算
	DataTypeMock              DataType = "MOCK"                // 模拟的
)

// Value 实现 driver.Valuer 接口
func (d DataType) Value() (driver.Value, error) {
	return string(d), nil
}

// Scan 实现 sql.Scanner 接口
func (d *DataType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		*d = DataType(v)
	case []byte:
		*d = DataType(string(v))
	default:
		return fmt.Errorf("cannot scan type %T into DataType", value)
	}
	return nil
}

// ManagerProcessStatusEnum 管理状态枚举
type ManagerProcessStatusEnum string

const (
	ManagerStatusDataInit   ManagerProcessStatusEnum = "DATA_INIT"   // 数据初始化
	ManagerStatusInProgress ManagerProcessStatusEnum = "IN_PROGRESS" // 进行中
	ManagerStatusCompleted  ManagerProcessStatusEnum = "COMPLETED"   // 流程已经完成
	ManagerStatusFailed     ManagerProcessStatusEnum = "FAILED"      // 失败
)

// Value 实现 driver.Valuer 接口
func (m ManagerProcessStatusEnum) Value() (driver.Value, error) {
	return string(m), nil
}

// Scan 实现 sql.Scanner 接口
func (m *ManagerProcessStatusEnum) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		*m = ManagerProcessStatusEnum(v)
	case []byte:
		*m = ManagerProcessStatusEnum(string(v))
	default:
		return fmt.Errorf("cannot scan type %T into ManagerProcessStatusEnum", value)
	}
	return nil
}
