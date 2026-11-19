package api

// HistoryOperateQueryDTO 历史操作记录查询参数，对应 Java THistoryOperateDTO + PageDTO
type HistoryOperateQueryDTO struct {
	// 当前页数(默认为1)
	PageIndex int `json:"pageIndex" form:"pageIndex"`
	// 每页长度(默认为10)
	PageSize int `json:"pageSize" form:"pageSize"`
	// 遥控点号
	Mrid string `json:"mrid" form:"mrid"`
	// 操作类型
	Type string `json:"type" form:"type"`
	// 操作人
	Operator string `json:"operator" form:"operator"`
	// 起始时间
	BeginTime string `json:"beginTime" form:"beginTime"`
	// 结束时间
	EndTime string `json:"endTime" form:"endTime"`
	// 子区域id
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"`
	// 查询列表长度
	ListLength int `json:"listLength" form:"listLength"`
	// 设备id
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	// 厂站id
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	// 馈线id
	FeederMrid string `json:"feederMrid" form:"feederMrid"`
}

// HistoryOperateVO 历史操作记录返回对象，对应 Java THistoryOperateVO
type HistoryOperateVO struct {
	// 记录编号
	Id string `json:"id"`
	// 点id
	Mrid string `json:"mrid"`
	// 点名称
	Name string `json:"name"`
	// 操作类型
	Type string `json:"type"`
	// 操作人
	Operator string `json:"operator"`
	// 操作时间
	OperateTime string `json:"operateTime"`
	// 操作内容
	Content string `json:"content"`
	// 设备
	EquipmentMrid string `json:"equipmentMrid"`
	// 设备名称
	EquipmentName string `json:"equipmentName"`
	// 厂站id
	StationMrid string `json:"stationMrid"`
	// 厂站名称
	StationName string `json:"stationName"`
	// 馈线id
	FeederId string `json:"feederId"`
	// 馈线名称
	FeederName string `json:"feederName"`
	// 图id
	GraphId string `json:"graphId"`
	// 图名称
	GraphName string `json:"graphName"`
	// 操作理由
	Reason string `json:"reason"`
	// 动作/值
	Value string `json:"value"`
	// 设备类型
	EquipmentType int `json:"equipmentType"`
	// 设备小类
	EquipmentSmallType int `json:"equipmentSmallType"`
	// 牌id
	TagId string `json:"tagId"`
	// 牌名称
	TagName string `json:"tagName"`
	// 牌类型id
	TagTypeId string `json:"tagTypeId"`
	// 牌类型名称
	TagTypeName string `json:"tagTypeName"`
}
