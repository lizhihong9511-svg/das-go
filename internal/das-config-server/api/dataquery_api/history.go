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
	// 唯一标识（雪花算法ID）
	RecordID int64 `gorm:"column:record_id" json:"recordId"`

	// 采集点（格式：mrid:prop）
	No string `gorm:"column:NO" json:"no"`

	// 厂站
	Station string `gorm:"column:station" json:"station"`

	// 属性
	Prop string `gorm:"column:prop" json:"prop"`

	// 录入时间（毫秒时间戳）
	ReportTime int64 `gorm:"column:report_time" json:"reportTime"`

	// 采集值（可空）
	Value *float64 `gorm:"column:VALUE" json:"value"`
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

type StatisticsDigitalVO struct {
	Mrid        string `json:"mrid" form:"mrid"`
	Id          int64  `json:"id" form:"id"`
	Name        string `json:"name" form:"name"`
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	Digit1Count int64  `json:"digit1Count" form:"digit1Count"`
	Digit0Count int64  `json:"digit0Count" form:"digit0Count"`
	D0to1Count  int64  `json:"d0to1Count" form:"d0to1Count"`
	D1to0Count  int64  `json:"d1to0Count" form:"d1to0Count"`
	Date        string `json:"date" form:"date"`
	DateStr     string `json:"dateStr" form:"dateStr"`
}

type QueryRespThrift struct {
	Code      string                `json:"code" form:"code"`
	Result    int                   `json:"result" form:"result"`
	Reason    string                `json:"reason" form:"reason"`
	BeginTime string                `json:"beginTime" form:"beginTime"`
	EndTime   string                `json:"endTime" form:"endTime"`
	Data      []StatisticsDigitalVO `json:"data" form:"data"`
	Page      int64                 `json:"page" form:"page"`
	PageItem  int64                 `json:"pageItem" form:"pageItem"`
	Total     int64                 `json:"total" form:"total"`
	Pages     int64                 `json:"pages" form:"pages"`
}

type GwMetaHistoryRecord struct {
	Mrid    string  `json:"mrid"`
	Time    int64   `json:"time"`
	TimeStr string  `json:"timeStr"`
	Value   float64 `json:"value"`
}
