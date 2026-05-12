package charge_status_enum

// ChargeStatusEnum 充电状态枚举
type ChargeStatusEnum string

const (
	// FREE 空闲
	FREE ChargeStatusEnum = "FREE"

	// CHARGING 充电中
	CHARGING ChargeStatusEnum = "CHARGING"

	// CHARGED 已充满
	CHARGED ChargeStatusEnum = "CHARGED"

	// FAULT 故障/暂停
	FAULT ChargeStatusEnum = "FAULT"
)

// GetLabel 获取状态标签（整型）
func (e ChargeStatusEnum) GetLabel() int {
	switch e {
	case FREE:
		return 0
	case CHARGING:
		return 1
	case CHARGED:
		return 2
	case FAULT:
		return 3
	default:
		return 0
	}
}

// GetDescription 获取状态描述
func (e ChargeStatusEnum) GetDescription() string {
	switch e {
	case FREE:
		return "空闲"
	case CHARGING:
		return "充电"
	case CHARGED:
		return "充满"
	case FAULT:
		return "暂停"
	default:
		return "未知"
	}
}

// GetByLabel 根据标签获取枚举
func GetByLabel(label int) ChargeStatusEnum {
	switch label {
	case 0:
		return FREE
	case 1:
		return CHARGING
	case 2:
		return CHARGED
	case 3:
		return FAULT
	default:
		return FREE
	}
}

// GetAll 获取所有枚举值
func GetAll() []ChargeStatusEnum {
	return []ChargeStatusEnum{
		FREE,
		CHARGING,
		CHARGED,
		FAULT,
	}
}
