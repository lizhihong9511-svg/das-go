package api

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"time"
)

// CurrentLbStatus 当前平衡状态实体
type CurrentLbStatus struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 标识类型
	IdentifyType enums.IdentifyTypeEnum `json:"identifyType" gorm:"column:identify_type"`

	// 馈线id
	FeederID string `json:"feederId" gorm:"column:feeder_id"`

	// 当前值
	CurrentValue float64 `json:"currentValue" gorm:"column:current_value"`

	// 详情
	Detail string `json:"detail" gorm:"column:detail"`

	// 创建时间
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`

	// 更新时间
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`
}

// TableName 指定表名
func (CurrentLbStatus) TableName() string {
	return "t_current_lb_status"
}
