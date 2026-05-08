package alarm_mq

import "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"

// HistoryAlarmMqReqInfo 历史告警记录MQ请求消息
// 对应Java: HistoryAlarmMqReqInfo
type HistoryAlarmMqReqInfo struct {
	// 命令码
	Code string `json:"code"`
	// 时间戳(毫秒,相对于UTC时间)
	Time int64 `json:"time"`
	// 操作人
	Operator string `json:"operator"`
	// 用于返回的唯一标识
	UUID string `json:"uuid"`
	// 操作用户token
	Token string `json:"token"`
	// 数据列表
	Data []*t_history_alarm.THistoryAlarm `json:"data"`
}

// NewHistoryAlarmMqReqInfo 创建历史告警MQ请求消息实例
func NewHistoryAlarmMqReqInfo() *HistoryAlarmMqReqInfo {
	return &HistoryAlarmMqReqInfo{
		Operator: "@@ALARM@@",
	}
}
