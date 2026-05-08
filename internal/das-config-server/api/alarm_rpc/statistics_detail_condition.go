package alarm_rpc

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
	"time"
)

// StatisticsDetailCondition 查询统计明细
// 对应Java: StatisticsDetailCondition
type StatisticsDetailCondition struct {
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 消息时间
	Time *int64 `json:"time"`
	// 查询的条件数据
	Data *string `json:"data"`
}

// NewStatisticsDetailCondition 创建统计明细查询请求
func NewStatisticsDetailCondition() *StatisticsDetailCondition {
	now := time.Now().UnixMilli()
	return &StatisticsDetailCondition{
		Code: &alarm_info_code.SELECT_STATISTICS_DETAIL,
		Time: &now,
	}
}
