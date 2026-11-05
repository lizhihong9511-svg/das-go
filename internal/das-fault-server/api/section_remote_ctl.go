package api

/**
 * @author wangshuo1
 * @desc 断面遥控封锁记录表（对齐Java das-inversion SectionRemoteCtl）
 * @version 1.0
 */

// SectionRemoteCtl 断面遥控封锁记录表
// 对应 Java: ut.das.inversion.api.entity.basic.SectionRemoteCtl
type SectionRemoteCtl struct {
	// Id 唯一标识
	Id string `gorm:"column:id;primaryKey;size:64;comment:id唯一标识" json:"id,omitempty"`
	// SectionId 断面id
	SectionId string `gorm:"column:section_id;size:64;comment:断面id" json:"sectionId,omitempty"`
	// Mrid 设备id
	Mrid string `gorm:"column:mrid;size:255;comment:设备id" json:"mrid,omitempty"`
	// Status 遥控封锁状态
	Status string `gorm:"column:status;size:255;comment:遥控封锁状态" json:"status,omitempty"`
}

// TableName 表名
func (SectionRemoteCtl) TableName() string {
	return "t_section_remote_ctl"
}
