package alarm_rpc

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"

// SetAlarmInhibitionInfo 设置告警抑制消息体
type SetAlarmInhibitionInfo struct {
	// 消息code
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 操作人
	Operator *string `json:"operator"`
	// 消息时间
	Time *int64 `json:"time"`
	// 操作时间体
	Data []*InhibitionInfo `json:"data"`
}
