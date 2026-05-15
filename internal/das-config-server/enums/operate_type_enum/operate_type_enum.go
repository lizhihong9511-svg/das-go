// @File operate_type_enum.go
// @Description 操作类型枚举
// @Author  AI Assistant
// @Create  2026/05/06
// @Note    对应Java: OperateTypeEnum

package operate_type_enum

// OperateTypeEnum 操作类型枚举
// 对应Java: OperateTypeEnum
type OperateTypeEnum struct {
	Value int    // 枚举值
	Name  string // 名称
}

// 预定义的操作类型枚举值
// 对应Java中的枚举定义
var (
	// CancelRemoteControl 遥控取消
	CancelRemoteControl = OperateTypeEnum{Value: 0, Name: "遥控取消"}

	// SelectControlPreset 选控预置
	SelectControlPreset = OperateTypeEnum{Value: 1, Name: "选控预置"}

	// SelectControlExecute 选控执行
	SelectControlExecute = OperateTypeEnum{Value: 2, Name: "选控执行"}

	// DirectControlPreset 直控预置
	DirectControlPreset = OperateTypeEnum{Value: 3, Name: "直控预置"}

	// DirectControlExecute 直控执行
	DirectControlExecute = OperateTypeEnum{Value: 4, Name: "直控执行"}

	// CancelSet 取消人工置数
	CancelSet = OperateTypeEnum{Value: 5, Name: "取消人工置数"}

	// Set 人工置数（需要推送SOE）
	Set = OperateTypeEnum{Value: 6, Name: "人工置数"}

	// CancelHanging 取消挂牌
	CancelHanging = OperateTypeEnum{Value: 7, Name: "取消挂牌"}

	// Hanging 挂牌
	Hanging = OperateTypeEnum{Value: 8, Name: "挂牌"}

	// BlockYX 遥信封锁
	BlockYX = OperateTypeEnum{Value: 9, Name: "遥信封锁"}

	// UnblockYX 解除遥信封锁
	UnblockYX = OperateTypeEnum{Value: 10, Name: "解除遥信封锁"}

	// TempJump 临时跳接
	TempJump = OperateTypeEnum{Value: 11, Name: "临时跳接"}

	// CancelTempJump 解除临时跳接
	CancelTempJump = OperateTypeEnum{Value: 12, Name: "解除临时跳接"}
)

// GetAllOperateTypes 获取所有操作类型
func GetAllOperateTypes() []OperateTypeEnum {
	return []OperateTypeEnum{
		CancelRemoteControl,
		SelectControlPreset,
		SelectControlExecute,
		DirectControlPreset,
		DirectControlExecute,
		CancelSet,
		Set,
		CancelHanging,
		Hanging,
		BlockYX,
		UnblockYX,
		TempJump,
		CancelTempJump,
	}
}

// FromValue 根据值获取操作类型枚举
// 对应Java: OperateTypeEnum.valueOf(int value)
func FromValue(value int) *OperateTypeEnum {
	for _, operateType := range GetAllOperateTypes() {
		if operateType.Value == value {
			return &operateType
		}
	}
	return nil
}

// GetNameByValue 根据值获取名称
func GetNameByValue(value int) string {
	if operateType := FromValue(value); operateType != nil {
		return operateType.Name
	}
	return ""
}

// IsValid 验证操作类型值是否有效
func IsValid(value int) bool {
	return FromValue(value) != nil
}
