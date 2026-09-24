package model

import "time"

const TableNameTHistoryOperate = "t_history_operate"

// HistoryOperate 历史操作记录实体，对应 Java THistoryOperate
type HistoryOperate struct {
	// 记录编号
	Id string `gorm:"column:id;primaryKey;type:varchar(64);not null" json:"id"`
	// 遥控点号
	Mrid string `gorm:"column:mrid;type:varchar(255)" json:"mrid"`
	// 遥控点描述
	Name string `gorm:"column:name;type:varchar(255)" json:"name"`
	// 操作类型
	Type int `gorm:"column:type;type:int" json:"type"`
	// 操作结果: -1-待处理, 0-失败, 1-成功, 2-超时
	Result int `gorm:"column:result;type:int" json:"result"`
	// 操作人
	Operator string `gorm:"column:operator;type:varchar(255)" json:"operator"`
	// 操作时间
	OperateTime *time.Time `gorm:"column:operate_time;type:datetime" json:"operateTime"`
	// 操作内容
	Content string `gorm:"column:content;type:text" json:"content"`
	// 设备
	EquipmentMrid string `gorm:"column:equipment_mrid;type:varchar(255)" json:"equipmentMrid"`
	// 设备名称
	EquipmentName string `gorm:"column:equipment_name;type:varchar(255)" json:"equipmentName"`
	// 厂站id
	StationMrid string `gorm:"column:station_mrid;type:varchar(255)" json:"stationMrid"`
	// 厂站名称
	StationName string `gorm:"column:station_name;type:varchar(255)" json:"stationName"`
	// 馈线id
	FeederId string `gorm:"column:feeder_id;type:varchar(255)" json:"feederId"`
	// 馈线名称
	FeederName string `gorm:"column:feeder_name;type:varchar(255)" json:"feederName"`
	// 图id
	GraphId string `gorm:"column:graph_id;type:varchar(255)" json:"graphId"`
	// 图名称
	GraphName string `gorm:"column:graph_name;type:varchar(255)" json:"graphName"`
	// 操作理由
	Reason string `gorm:"column:reason;type:varchar(255)" json:"reason"`
	// 动作/值
	Value string `gorm:"column:value;type:varchar(255)" json:"value"`
	// 设备类型
	EquipmentType int `gorm:"column:equipment_type;type:int" json:"equipmentType"`
	// 设备小类
	EquipmentSmallType int `gorm:"column:equipment_small_type;type:int" json:"equipmentSmallType"`
	// 状态：实时、调试、未来
	Status string `gorm:"column:status;type:varchar(255)" json:"status"`
	// 所属子区域id
	SubregionMrid string `gorm:"column:subregion_mrid;type:varchar(255)" json:"subregionMrid"`
	// 牌id
	TagId string `gorm:"column:tag_id;type:varchar(255)" json:"tagId"`
	// 牌名称
	TagName string `gorm:"column:tag_name;type:varchar(255)" json:"tagName"`
	// 牌类型id
	TagTypeId string `gorm:"column:tag_type_id;type:varchar(255)" json:"tagTypeId"`
	// 牌类型名称
	TagTypeName string `gorm:"column:tag_type_name;type:varchar(255)" json:"tagTypeName"`
	// 操作状态
	OperateStatus string `gorm:"column:operate_status;type:varchar(255)" json:"operateStatus"`
}

// TableName HistoryOperate's table name
func (*HistoryOperate) TableName() string {
	return TableNameTHistoryOperate
}
