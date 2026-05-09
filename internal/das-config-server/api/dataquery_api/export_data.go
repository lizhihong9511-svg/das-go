package dataquery_api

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
