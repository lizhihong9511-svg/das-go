package dataquery_api

import "git.utapp.cn/das-go/internal/das-config-server/utils"

// HistoryRecordData 历史记录数据
type HistoryRecordData struct {
	// 设备MRID
	Mrid string `json:"mrid"`

	// 时间戳（毫秒）
	Time int64 `json:"time"`

	// 时间字符串（自动格式化）
	TimeStr string `json:"timeStr"`

	// 值
	Value float64 `json:"value"`
}

// SetTime 设置时间并自动格式化
func (h *HistoryRecordData) SetTime(time int64) {
	h.Time = time
	if time == 0 {
		return
	}
	// 自动格式化为 yyyy-MM-dd HH:mm:ss
	h.TimeStr = utils.DateFormatTimestamp(time)
}

// HistoryRecord 历史数据记录
type HistoryRecord struct {
	// 唯一标识
	RecordId string `gorm:"column:record_id" json:"recordId"`

	// 采集点（格式：mrid:prop）
	NO string `gorm:"column:NO" json:"no"`

	// 厂站
	Station string `gorm:"column:station" json:"station"`

	// 属性
	Prop string `gorm:"column:prop" json:"prop"`

	// 录入时间（毫秒时间戳）
	ReportTime int64 `gorm:"column:report_time" json:"reportTime"`

	// 采集值
	Value float64 `gorm:"column:value" json:"value"`
}

// HistoryRecordVo 历史数据记录VO
// 对应Java的 HistoryRecordVo
type HistoryRecordVo struct {
	// Data 数据列表
	Data []*HistoryRecordData `json:"data"`

	// Total 总记录数
	Total int `json:"total"`

	// Mrid 设备ID
	Mrid string `json:"mrid"`
}

// RadioAreaUserVO 台区用户聚合数据：光储充等
type RadioAreaUserVO struct {
	// 用户MRID
	Mrid string `json:"mrid"`

	// 功率值
	Value *float64 `json:"value"`
}

// RadioResourceVO 台区资源
type RadioResourceVO struct {
	// 光伏容量（kW）
	Photovoltaic *float64 `json:"photovoltaic"`

	// 储能容量（kWh）
	Storage *float64 `json:"storage"`

	// 充电桩容量（kW）
	ChargingPiles *float64 `json:"chargingPiles"`

	// 风机容量（kW）
	Wind *float64 `json:"wind"`

	// 沼气容量（kW）
	Biogas *float64 `json:"biogas"`
}
