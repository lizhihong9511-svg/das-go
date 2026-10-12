package model

import "time"

const TableNameTDeviceHangTag = "t_device_hang_tag"

// DeviceHangTag 设备挂牌实体，对应 Java DeviceHangTag
type DeviceHangTag struct {
	// 主键ID
	Id string `gorm:"column:id;primaryKey;type:varchar(64);not null" json:"id"`
	// 设备MRID
	EquipmentMrid string `gorm:"column:equipment_mrid;type:varchar(255)" json:"equipmentMrid"`
	// 设备名称
	EquipmentName string `gorm:"column:equipment_name;type:varchar(255)" json:"equipmentName"`
	// 牌类型ID
	TagTypeId string `gorm:"column:tag_type_id;type:varchar(255)" json:"tagTypeId"`
	// 牌名称
	TagName string `gorm:"column:tag_name;type:varchar(255)" json:"tagName"`
	// 操作原因
	Reason string `gorm:"column:reason;type:varchar(255)" json:"reason"`
	// 操作人
	Operator string `gorm:"column:operator;type:varchar(255)" json:"operator"`
	// 操作时间
	OperateTime *time.Time `gorm:"column:operate_time;type:datetime" json:"operateTime"`
}

// TableName DeviceHangTag's table name
func (*DeviceHangTag) TableName() string {
	return TableNameTDeviceHangTag
}
