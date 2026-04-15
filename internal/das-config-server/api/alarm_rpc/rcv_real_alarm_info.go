package alarm_rpc

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
)

// RcvRealAlarmInfo 实时告警返回格式
type RcvRealAlarmInfo struct {
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 时间
	Time *int64 `json:"time"`
	// 结果
	Result *int `json:"result"`
	// 理由
	Reason *string `json:"reason"`
	// 告警列表
	Data []*api.AlarmData `json:"data"`
}
