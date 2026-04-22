package alarm_statistic

// AlarmStatisticDTO 告警统计DTO
// @Description 告警列表
type AlarmStatisticDTO struct {
	// 告警时间
	// Required: true
	Time int64 `json:"time" example:"1704081600000"`
	// 告警内容
	// Required: true
	Content string `json:"content" example:"设备告警内容"`
	// 设备名称
	// Required: true
	EquipmentName string `json:"equipmentName" example:"设备001"`
	// 区域名称
	// Required: true
	RegionName string `json:"regionName" example:"区域001"`
	// 分类名称
	// Required: true
	TypeName string `json:"typeName" example:"告警分类"`
}
