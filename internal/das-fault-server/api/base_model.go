package api

import (
	"time"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 13:49
 * @desc 基础实体
 * @version 1.0
 */

// BaseModel 基础实体
type BaseModel struct {
	CreateBy   string     `gorm:"column:create_by;comment:创建人" json:"createBy,omitempty"`
	CreateTime *time.Time `gorm:"column:create_time;comment:创建时间" json:"createTime,omitempty"`
	UpdateTime *time.Time `gorm:"column:update_time;comment:更新时间" json:"updateTime,omitempty"`
	UpdateBy   string     `gorm:"column:update_by;comment:更新人" json:"updateBy,omitempty"`
}
