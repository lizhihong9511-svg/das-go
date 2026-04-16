package alarm_rpc

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"

// RcvAlarmRpcOperatorInfo 告警操作函数体
type RcvAlarmRpcOperatorInfo struct {
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 时间
	Time *int64 `json:"time"`
	// 结果
	Result *int `json:"result"`
	// 原因
	Reason *string `json:"reason"`
	// 确认用户
	AckUser *string `json:"ackUser"`
	// 数据
	Data []*OperatorData `json:"data"`
}

// OperatorData 操作信息
type OperatorData struct {
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 厂站ID
	StationMrid *string `json:"stationMrid"`
	// 告警产生时间
	Time *int64 `json:"time"`
	// 告警操作结果
	Result *int `json:"result"`
	// 操作失败理由
	Reason *string `json:"reason"`
	// 告警级别
	AlarmLevel *int `json:"alarmLevel"`
	// 所属区域
	RegionMrid *string `json:"regionMrid"`
	// 所属子区域
	SubregionMrid *string `json:"subregionMrid"`
}
