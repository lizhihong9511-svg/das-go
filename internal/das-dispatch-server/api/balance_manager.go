package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// BalanceManager 平衡管理实体
type BalanceManager struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 当前平衡状态：平衡，调节中
	BalanceStatus enums.BalanceStatus `json:"balanceStatus" gorm:"column:balance_status"`

	// 调节方向
	BalanceDispatchType *enums.BalanceDispatchType `json:"balanceDispatchType" gorm:"column:balance_dispatch_type"`

	// 总的调节值
	SumCalculateBalanceValue float64 `json:"sumCalculateBalanceValue" gorm:"column:sum_calculate_balance_value"`

	// 馈线id
	FeederID string `json:"feederId" gorm:"column:feeder_id"`

	// 馈线名字
	FeederName string `json:"feederName" gorm:"column:feeder_name"`

	// 创建时间
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`

	// 更新时间
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time"`

	// 数据类型
	DataType enums.DataType `json:"dataType" gorm:"column:data_type"`

	// 管理状态
	ManagerProcessStatus enums.ManagerProcessStatusEnum `json:"managerProcessStatus" gorm:"column:manager_process_status"`
}

// TableName 指定表名
func (BalanceManager) TableName() string {
	return "t_balance_manager"
}
