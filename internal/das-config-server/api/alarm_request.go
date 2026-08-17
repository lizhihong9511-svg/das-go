package api

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"
	matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
)

// AlarmRequest 告警请求类
type AlarmRequest struct {
	StationMrid          string   `json:"stationMrid" binding:"omitempty"`          // 厂站唯一标识
	SubregionMrid        string   `json:"subregionMrid" binding:"omitempty"`        // 子区域
	FeederMrid           string   `json:"feederMrid" binding:"omitempty"`           // 馈线
	RadioAreaMrid        string   `json:"radioAreaMrid" binding:"omitempty"`        // 台区
	EquipmentName        string   `json:"equipmentName" binding:"omitempty"`        // 设备名称
	AlarmCategory        string   `json:"alarmCategory" binding:"omitempty"`        // 告警类别
	AckFlag              *int     `json:"ackFlag" binding:"omitempty"`              // 确认标志 0表示未确认 1表示已确认
	AlarmType            int      `json:"alarmType" binding:"omitempty"`            // 报警类型
	AlarmLevel           *int     `json:"alarmLevel" binding:"omitempty"`           // 报警级别：0复归、1一级、2二级、3三级
	StartTime            string   `json:"startTime" binding:"omitempty"`            // 开始时间
	EndTime              string   `json:"endTime" binding:"omitempty"`              // 结束时间
	Status               string   `json:"status" binding:"omitempty"`               // 状态：实时、调试、未来
	PageIndex            int      `json:"pageIndex" binding:"omitempty"`            // 页码
	PageSize             int      `json:"pageSize" binding:"omitempty"`             // 每页记录数
	Code                 string   `json:"code" binding:"omitempty"`                 // 请求方法
	EquipmentType        *int     `json:"equipment_type" binding:"omitempty"`       // 设备类型:关联设备类型id
	EquipmentMrids       []string `json:"equipmentMrids" binding:"omitempty"`       // 设备mrids
	SecondEquipmentMrids []string `json:"secondEquipmentMrids" binding:"omitempty"` // 二次设备mrids
	Keyword              string   `json:"keyword" binding:"omitempty"`              // 关键字
	RegionalAffiliation  string   `json:"regionalAffiliation" binding:"omitempty"`  // 所属区域(one:一区、three：三区)
	// 分页参数
	matev1.PageNoAndPageSizeQuery
}

// QueryHistoryAlarmRequest 查询历史告警请求参数
type QueryHistoryAlarmRequest struct {
	Page          int64  `form:"page" binding:"required"`
	Size          int64  `form:"size" binding:"required"`
	StartTime     string `form:"startTime" binding:"required"`
	EndTime       string `form:"endTime" binding:"required"`
	SubregionMrid string `form:"subregionMrid"`
	FeederMrid    string `form:"feederMrid"`
	StationMrid   string `form:"stationMrid"`
}

// FrequentAlarmQuery 频繁告警查询请求参数
type FrequentAlarmQuery struct {
	// 设备名称
	EquipmentName string `json:"equipmentName"`
	// 告警状态
	AlarmStatus *alarm_status.AlarmStatus `json:"alarmStatus"`
	// 区域
	RegionMrid string `json:"regionMrid"`
	// 子区域
	SubregionMrid string `json:"subregionMrid"`
	// 抖动发生开始时间
	JitterStartTime string `json:"jitterStartTime"`
	// 抖动发生最近一次的时间
	JitterLastUpdateTime string `json:"jitterLastUpdateTime"`
	// 页码
	Page int `json:"page" default:"1"`
	// 分页行数
	Rows int `json:"rows" default:"20"`
}
