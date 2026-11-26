package api

import (
	"time"
)

// CourtsPvLimit 台区光伏限功率状态（百分比控制）
// 必要性：
//  1. 现场光伏设备只能下发"占额定容量的百分比"限功率，不能直接下发功率值；
//  2. 限功率是跨轮次的黏性状态（下发后设备一直保持），必须落库才能在被控设备侧恢复，
//     否则调控结束后光伏会长期被限制在低出力。
type CourtsPvLimit struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 台区id（一个台区一条记录）
	CourtsID string `json:"courtsId" gorm:"column:courts_id;size:64;uniqueIndex"`

	// 台区名称（恢复下发时落控制日志用）
	AreaName string `json:"areaName" gorm:"column:area_name"`

	// 是否处于限功率状态
	Limited bool `json:"limited" gorm:"column:is_limited"`

	// 最近一次下发的限功率百分比（0-100，占额定容量）
	Percent float32 `json:"percent" gorm:"column:percent"`

	// 光伏额定容量（kW，百分比换算分母）
	RatedPower float32 `json:"ratedPower" gorm:"column:rated_power"`

	// 限功率目标功率（kW，= 额定容量 × 百分比，排障用）
	LimitPower float32 `json:"limitPower" gorm:"column:limit_power"`

	// 最近一次下发限功率的管理器id（失败恢复时比对用）
	ControlManageID string `json:"controlManageId" gorm:"column:control_manage_id"`

	// 首次进入限功率状态的时间（兜底恢复的计时基准）
	LimitTime *time.Time `json:"limitTime" gorm:"column:limit_time"`

	// 最近一次成功恢复的时间
	RestoreTime *time.Time `json:"restoreTime" gorm:"column:restore_time"`

	// 最近一次恢复尝试时间（恢复重试节流用）
	LastRestoreTryTime *time.Time `json:"lastRestoreTryTime" gorm:"column:last_restore_try_time"`

	// 恢复原因
	Reason string `json:"reason" gorm:"column:reason"`

	// 创建时间
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`

	// 更新时间
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (CourtsPvLimit) TableName() string {
	return "t_courts_pv_limit"
}
