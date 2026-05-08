package dataquery_api

import "git.utapp.cn/das-go/internal/das-config-server/utils"

// ExportDataDTO 历史数据导出参数
type ExportDataDTO struct {
	// 厂站id
	StationId string `json:"stationId"`

	// 馈线id
	FeederId string `json:"feederId"`

	// 台区id
	RadioAreaId string `json:"radioAreaId"`

	// 设备大类(必选)
	EquipmentType int `json:"equipmentType"`

	// 设备小类
	EquipmentSmallType int `json:"equipmentSmallType"`

	// 设备id
	EquipmentId string `json:"equipmentId"`

	// 设备属性id
	EquipmentPropId string `json:"equipmentPropId"`

	// 开始时间(2023-03-09 00:00:00)
	BeginTime string `json:"beginTime"`

	// 结束时间(2023-03-09 00:00:00)
	EndTime string `json:"endTime"`

	// 页码
	PageIndex int `json:"pageIndex"`

	// 每页记录数
	PageSize int `json:"pageSize"`

	// 属性类型
	Prop string `json:"prop"`
}

// PaginateVO 分页结果对象
type PaginateVO struct {
	// 当前页
	Page int `json:"page"`

	// 每页记录数
	Rows int `json:"rows"`

	// 总记录数
	Total int `json:"total"`

	// 分页总数
	Pages int `json:"pages"`

	// 数据列表
	Data interface{} `json:"data"`
}

// HistoryRecordDataVO 历史数据记录VO
type HistoryRecordDataVO struct {
	// 设备ID
	EquipmentId string `json:"equipmentId"`

	// 设备名称
	EquipmentName string `json:"equipmentName"`

	// 台区ID
	RadioAreaId string `json:"radioAreaId"`

	// 台区名称
	RadioAreaName string `json:"radioAreaName"`

	// 馈线ID
	FeederId string `json:"feederId"`

	// 馈线名称
	FeederName string `json:"feederName"`

	// 设备属性
	EquipmentProp string `json:"equipmentProp"`

	// 时间
	TimeStr string `json:"timeStr"`

	// 值
	Value float64 `json:"value"`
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
	Value float64 `gorm:"column:VALUE" json:"value"`
}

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
