package alarm_rpc

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"

// RcvAlarmInhibitionInfo 返回告警抑制操作消息结构
type RcvAlarmInhibitionInfo struct {
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 操作人
	Operator *string `json:"operator"`
	// 结果
	Result *int `json:"result"`
	// 失败的理由
	Reason *string `json:"reason"`
	// 单个抑制点结果
	Data []*InhibitionDataItem `json:"data"`
	// 消息发送时间
	Time *int64 `json:"time"`
}

// InhibitionDataItem 抑制点操作返回类型
type InhibitionDataItem struct {
	// 点唯一值
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 厂站索引
	StationMrid *string `json:"stationMrid"`
	// 点操作结果
	Result *int `json:"result"`
	// 点操作失败理由
	Reason *string `json:"reason"`
}
