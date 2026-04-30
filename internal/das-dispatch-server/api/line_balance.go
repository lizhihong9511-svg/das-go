package api

import "git.utapp.cn/das-go/internal/das-dispatch-server/enums"

// MockLineBalanceVO 模拟馈线主动平衡调试请求参数
// 与 Java 版本保持一致
type MockLineBalanceVO struct {
	// LineId 馈线ID
	LineId string `json:"lineId"`

	// LineName 馈线名称
	LineName string `json:"lineName"`

	// BalanceConfig 平衡配置（不用传，后端查询）
	BalanceConfig *BalanceConfig `json:"balanceConfig"`

	// IdentifyType 平衡类型（标识类型：电压合格/线路不过载/交换功率）
	// 默认：电压合格
	IdentifyType enums.IdentifyTypeEnum `json:"identifyType"`

	// MockValue 模拟值
	MockValue float32 `json:"mockValue"`

	// EquipmentStatusVOs 开关状态列表
	EquipmentStatusVOs []*SwitchEquipmentStatusVO `json:"equipmentStatusVOs"`
}
