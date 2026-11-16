package api

import (
	"time"
)

/**
 * @author wangshuo1
 * @desc 断面遥测/遥信数据表（对齐Java das-inversion SectionYcData/SectionYxData）
 * @version 1.0
 */

// SectionYcData 遥测数据断面表
// 对应 Java: ut.das.inversion.api.entity.SectionYcData
type SectionYcData struct {
	// Id 唯一标识
	Id string `gorm:"column:id;primaryKey;size:64;comment:id唯一标识" json:"id,omitempty"`
	// SectionId 断面id
	SectionId string `gorm:"column:section_id;size:64;comment:断面id" json:"sectionId,omitempty"`
	// Mrid 点id
	Mrid string `gorm:"column:mrid;size:255;comment:点id" json:"mrid,omitempty"`
	// MridName 测点名
	MridName string `gorm:"column:mrid_name;size:255;comment:测点名" json:"mridName,omitempty"`
	// EquipmentName 设备名称
	EquipmentName string `gorm:"column:equipment_name;size:255;comment:设备名称" json:"equipmentName,omitempty"`
	// Time 时间戳（毫秒）
	Time *int64 `gorm:"column:time;comment:时间戳" json:"time,omitempty"`
	// TimeStr 时间格式
	TimeStr *time.Time `gorm:"column:time_str;comment:时间格式" json:"timeStr,omitempty"`
	// Value 采集值
	Value *float64 `gorm:"column:value;comment:采集值" json:"value,omitempty"`
	// QualityCode 质量码
	QualityCode string `gorm:"column:quality_code;size:255;comment:质量码" json:"qualityCode,omitempty"`
}

// TableName 表名
func (SectionYcData) TableName() string {
	return "t_section_yc_data"
}

// SectionYxData 遥信数据断面表
// 对应 Java: ut.das.inversion.api.entity.SectionYxData
type SectionYxData struct {
	// Id 唯一标识
	Id string `gorm:"column:id;primaryKey;size:64;comment:id唯一标识" json:"id,omitempty"`
	// SectionId 断面id
	SectionId string `gorm:"column:section_id;size:64;comment:断面id" json:"sectionId,omitempty"`
	// Mrid 点id
	Mrid string `gorm:"column:mrid;size:255;comment:点id" json:"mrid,omitempty"`
	// MridName 测点名
	MridName string `gorm:"column:mrid_name;size:255;comment:测点名" json:"mridName,omitempty"`
	// EquipmentName 设备名称
	EquipmentName string `gorm:"column:equipment_name;size:255;comment:设备名称" json:"equipmentName,omitempty"`
	// Time 时间戳（毫秒）
	Time *int64 `gorm:"column:time;comment:时间戳" json:"time,omitempty"`
	// TimeStr 时间格式
	TimeStr *time.Time `gorm:"column:time_str;comment:时间格式" json:"timeStr,omitempty"`
	// Value 采集值
	Value *float64 `gorm:"column:value;comment:采集值" json:"value,omitempty"`
	// YxDtStatus 是否遥信封锁（"true"/"false"）
	YxDtStatus string `gorm:"column:yx_dt_status;size:255;comment:是否遥信封锁" json:"yxDtStatus,omitempty"`
	// QualityCode 质量码
	QualityCode string `gorm:"column:quality_code;size:255;comment:质量码" json:"qualityCode,omitempty"`
}

// TableName 表名
func (SectionYxData) TableName() string {
	return "t_section_yx_data"
}

// SectionYxDataDTO 断面遥信数据查询/修改对象
// 对应 Java: ut.das.inversion.api.dto.SectionYxDataDTO
type SectionYxDataDTO struct {
	// SectionId 断面id
	SectionId string `json:"sectionId"`
	// EquipmentId 设备id（模糊匹配mrid）
	EquipmentId string `json:"equipmentId"`
	// Mrid 测点mrid
	Mrid string `json:"mrid"`
	// MridName 测点名（模糊匹配）
	MridName string `json:"mridName"`
	// EquipmentName 设备名称（模糊匹配）
	EquipmentName string `json:"equipmentName"`
	// RecoveryStep 自愈步骤
	RecoveryStep string `json:"recoveryStep"`
	// Type 类型
	Type string `json:"type"`
	// BeginTime 开始时间（yyyy-MM-dd HH:mm:ss）
	BeginTime string `json:"beginTime"`
	// EndTime 结束时间（yyyy-MM-dd HH:mm:ss）
	EndTime string `json:"endTime"`
	// Value 遥信值
	Value *float64 `json:"value"`
	// QualityCode 质量码（指针区分未传与空串，对齐Java null语义）
	QualityCode *string `json:"qualityCode"`
}
