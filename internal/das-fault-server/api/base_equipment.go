package api

// BaseEquipment 基础设备信息（对应Java的BaseFaEquipment，简化版）
// @TableName("yfk_basedata.t_base_equipment")
type BaseEquipment struct {
	MRID            string `gorm:"column:mrid;primaryKey" json:"mrid"`
	Name            string `gorm:"column:name" json:"name"`
	DebugState      string `gorm:"column:debug_state" json:"debugState"`
	OperationStatus int    `gorm:"column:operation_status" json:"operationStatus"`
	ParentMrid      string `gorm:"column:parent_mrid" json:"parentMrid"`
}

// TableName 表名
func (BaseEquipment) TableName() string {
	return "yfk_basedata.t_base_equipment"
}
