package api

import (
	"time"
)

/**
 * @author wangshuo1
 * @desc 挂牌摘牌断面表（对齐Java das-inversion SectionDeviceHangTag）
 * @version 1.0
 */

// SectionDeviceHangTag 挂牌摘牌断面表
// 对应 Java: ut.das.inversion.api.entity.basic.SectionDeviceHangTag
type SectionDeviceHangTag struct {
	// Id 牌id
	Id string `gorm:"column:id;primaryKey;size:64;comment:牌id" json:"id,omitempty"`
	// SectionId 牌所属的断面
	SectionId string `gorm:"column:section_id;size:64;comment:牌所属的断面" json:"sectionId,omitempty"`
	// EquipmentMrid 设备
	EquipmentMrid string `gorm:"column:equipment_mrid;size:255;comment:设备" json:"equipmentMrid,omitempty"`
	// EquipmentName 设备名称
	EquipmentName string `gorm:"column:equipment_name;size:255;comment:设备名称" json:"equipmentName,omitempty"`
	// TagTypeId 牌类型id
	TagTypeId string `gorm:"column:tag_type_id;size:255;comment:牌类型id" json:"tagTypeId,omitempty"`
	// TagName 牌名称
	TagName string `gorm:"column:tag_name;size:255;comment:牌名称" json:"tagName,omitempty"`
	// Reason 操作理由
	Reason string `gorm:"column:reason;size:255;comment:操作理由" json:"reason,omitempty"`
	// Operator 操作人
	Operator string `gorm:"column:operator;size:255;comment:操作人" json:"operator,omitempty"`
	// OperateTime 操作时间
	OperateTime *time.Time `gorm:"column:operate_time;comment:操作时间" json:"operateTime,omitempty"`
}

// TableName 表名
func (SectionDeviceHangTag) TableName() string {
	return "t_section_device_hang_tag"
}

// DeviceHangTagDTO 设备挂牌查询对象
// 对应 Java: ut.das.inversion.api.dto.basic.DeviceHangTagDTO
type DeviceHangTagDTO struct {
	// SectionId 断面id
	SectionId string `json:"sectionId"`
	// EquipmentMrid 设备mrid
	EquipmentMrid string `json:"equipmentMrid"`
}
