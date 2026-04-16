package api

import matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"

// AlarmRequest 告警请求DTO
// @Description 告警请求类
type AlarmRequest struct {
	// 厂站唯一标识
	StationMrid string `json:"stationMrid" example:"station001"`
	// 子区域
	SubregionMrid string `json:"subregionMrid" example:"subregion001"`
	// 馈线
	FeederMrid string `json:"feederMrid" example:"feeder001"`
	// 台区
	RadioAreaMrid string `json:"radioAreaMrid" example:"radioArea001"`
	// 设备名称
	EquipmentName string `json:"equipmentName" example:"设备001"`
	// 告警类别
	AlarmCategory string `json:"alarmCategory" example:"1"`
	// 确认标志 0 表示未确认 1 表示已确认
	AckFlag *int `json:"ackFlag" example:"0"`
	// 报警类型
	AlarmType int `json:"alarmType" example:"0"`
	// 报警级别：0复归、1一级、2二级、3三级
	AlarmLevel *int `json:"alarmLevel" example:"-1"`
	// 开始时间
	StartTime string `json:"startTime" example:"2024-01-01 00:00:00"`
	// 结束时间
	EndTime string `json:"endTime" example:"2024-12-31 23:59:59"`
	// 请求方法
	Code string `json:"code" example:"queryAlarm"`
	// 设备mrids
	EquipmentMrids []string `json:"equipmentMrids" example:"[\"equip001\",\"equip002\"]"`
	// 分页参数
	matev1.PageNoAndPageSizeQuery
}
