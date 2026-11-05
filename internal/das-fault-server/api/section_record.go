package api

import (
	"time"
)

/**
 * @author wangshuo1
 * @desc 断面记录表 + 断面数据记录表（对齐Java das-inversion SectionRecord/SectionData）
 * @version 1.0
 */

// SectionRecord 断面记录表
// 对应 Java: ut.das.inversion.api.entity.SectionRecord
type SectionRecord struct {
	BaseModel // 继承基础实体

	// SectionId 断面记录唯一标识
	SectionId string `gorm:"column:section_id;primaryKey;size:64;comment:断面记录唯一标识" json:"sectionId,omitempty"`
	// SectionName 断面名称
	SectionName string `gorm:"column:section_name;size:255;comment:断面名称" json:"sectionName,omitempty"`
	// SectionDesc 断面描述
	SectionDesc string `gorm:"column:section_desc;size:255;comment:断面描述" json:"sectionDesc,omitempty"`
	// FaultId 关联事件（故障）id，逻辑外键
	FaultId string `gorm:"column:fault_id;size:255;comment:关联事件（故障）id" json:"faultId,omitempty"`
	// RelatedAccident 事件关联事件
	RelatedAccident string `gorm:"column:related_accident;size:255;comment:事件关联事件" json:"relatedAccident,omitempty"`
	// AccidentStartTime 事件时间
	AccidentStartTime *time.Time `gorm:"column:accident_start_time;comment:事件时间" json:"accidentStartTime,omitempty"`
	// AccidentEndTime 有效期
	AccidentEndTime *time.Time `gorm:"column:accident_end_time;comment:有效期" json:"accidentEndTime,omitempty"`
	// GenerateType 产生类型
	GenerateType string `gorm:"column:generate_type;size:255;comment:产生类型" json:"generateType,omitempty"`
	// DataType 数据类型说明（遥测/遥信/挂牌/遥控封锁/拓扑 斜杠拼接）
	DataType string `gorm:"column:data_type;size:255;comment:数据类型说明" json:"dataType,omitempty"`
	// GraphId 图形id
	GraphId string `gorm:"column:graph_id;size:255;comment:图形id" json:"graphId,omitempty"`
	// FeederId 馈线id
	FeederId string `gorm:"column:feeder_id;size:255;comment:馈线id" json:"feederId,omitempty"`
}

// TableName 表名
func (SectionRecord) TableName() string {
	return "t_section_record"
}

// SectionData 断面数据记录表
// 对应 Java: ut.das.inversion.api.entity.SectionData
type SectionData struct {
	BaseModel // 继承基础实体

	// DataId 断面数据唯一标识
	DataId string `gorm:"column:data_id;primaryKey;size:64;comment:断面数据唯一标识" json:"dataId,omitempty"`
	// DataName 数据名称
	DataName string `gorm:"column:data_name;size:255;comment:数据名称" json:"dataName,omitempty"`
	// SectionId 所属断面
	SectionId string `gorm:"column:section_id;size:64;comment:所属断面" json:"sectionId,omitempty"`
	// DataType 数据类型（SectionDataTypeEnum值）
	DataType string `gorm:"column:data_type;size:255;comment:数据类型" json:"dataType,omitempty"`
	// SaveTime 数据保存时间
	SaveTime *time.Time `gorm:"column:save_time;comment:数据保存时间" json:"saveTime,omitempty"`
	// Operation 数据操作（拓扑数据存快照名）
	Operation string `gorm:"column:operation;size:255;comment:数据操作" json:"operation,omitempty"`
	// GraphId 图形id
	GraphId string `gorm:"column:graph_id;size:255;comment:图形id" json:"graphId,omitempty"`
	// FeederId 馈线id
	FeederId string `gorm:"column:feeder_id;size:255;comment:馈线id" json:"feederId,omitempty"`
}

// TableName 表名
func (SectionData) TableName() string {
	return "t_section_data"
}

// SaveSectionDTO 手动保存断面请求DTO
// 对应 Java: ut.das.inversion.api.dto.basic.SaveSectionDTO
type SaveSectionDTO struct {
	// GraphId 图id
	GraphId string `json:"graphId"`
	// EquipmentIds 设备列表
	EquipmentIds []string `json:"equipmentIds"`
}
