package enums

// MockTypeEnum 仿真类型枚举
type MockTypeEnum string

const (
	// MockTypeStage 场景-仿真场景产生的记录
	MockTypeStage MockTypeEnum = "STAGE"

	// MockTypeResult 结果-仿真调控产生的记录
	MockTypeResult MockTypeEnum = "RESULT"
)
