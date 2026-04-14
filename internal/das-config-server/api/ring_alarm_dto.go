package api

import matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"

// QueryRingAlarmDTO 合环告警查询请求DTO
type QueryRingAlarmDTO struct {
	// 子区域ID
	SubregionMrid string `json:"subregionMrid" example:"PD_94b780f589c05022018c4340de067cae"`
	// 厂站ID
	StationMrid string `json:"stationMrid" example:"123"`
	// 馈线ID
	FeederMrid string `json:"feederMrid" example:"123"`
	// 关键字（支持模糊搜索：设备名称、站点名称、馈线名称）
	Keyword string `json:"keyword" example:"测试"`
	// 开始时间（字符串格式：yyyy-MM-dd HH:mm:ss）
	StartTime string `json:"startTime" example:"2024-01-01 00:00:00"`
	// 结束时间（字符串格式：yyyy-MM-dd HH:mm:ss）
	EndTime string `json:"endTime" example:"2024-12-31 23:59:59"`
	// 分页参数
	matev1.PageNoAndPageSizeQuery
}
