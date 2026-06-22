package optimizer

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
)

// TimePeriodStrategy 时段策略
type TimePeriodStrategy struct {
	Name               string                           // 策略名称
	StartHour          int                              // 开始小时
	StartMinute        int                              // 开始分钟
	EndHour            int                              // 结束小时
	EndMinute          int                              // 结束分钟
	EnabledObjectives  map[enums.ObjectiveItem]struct{} // 启用的目标项
	EnabledConstraints map[enums.ConstraintItem]struct{} // 启用的约束项
	ObjectiveWeights   map[enums.ObjectiveItem]float64  // 目标权重
	Price              float64                          // 电价
}

// TimeSlot 时段
type TimeSlot struct {
	StartHour     int // 开始小时
	StartMinute   int // 开始分钟
	EndHour       int // 结束小时
	EndMinute     int // 结束分钟
	TotalMoments  int // 总时刻数
}
