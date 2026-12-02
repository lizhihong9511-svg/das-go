package t_frequent_alarm

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"

// GetTFrequentAlarmListReq 获取频繁告警列表请求
type GetTFrequentAlarmListReq struct {
	PageNum  int `json:"pageNum" form:"pageNum"`   // 页码
	PageSize int `json:"pageSize" form:"pageSize"` // 每页大小
}

// GetTFrequentAlarmDetailReq 获取频繁告警详情请求
type GetTFrequentAlarmDetailReq struct {
	Id int64 `json:"id" form:"id" binding:"required"` // 频繁告警ID
}

// CreateTFrequentAlarmReq 创建频繁告警请求
type CreateTFrequentAlarmReq struct {
	Id                   int64                    `json:"id"`                   // 记录编号
	RuleId               string                   `json:"ruleId"`               // 规则id
	SubstationId         string                   `json:"substationId"`         // 变电站
	SubstationName       string                   `json:"substationName"`       // 变电站名称
	LineId               string                   `json:"lineId"`               // 配电线
	LineName             string                   `json:"lineName"`             // 馈线名称
	EquipmentId          string                   `json:"equipmentId"`          // 设备id
	EquipmentName        string                   `json:"equipmentName"`        // 设备名称
	RegionMrid           string                   `json:"regionMrid"`           // 区域
	SubregionMrid        string                   `json:"subregionMrid"`        // 子区域
	YxName               string                   `json:"yxName"`               // 遥信名称
	ScadaYxId            string                   `json:"scadaYxId"`            // 遥信配置点的id
	CurrentStatus        int                      `json:"currentStatus"`        // 当前状态：1-合，0-分
	AlarmStatus          alarm_status.AlarmStatus `json:"alarmStatus"`          // 告警状态
	ActionCount          int64                    `json:"actionCount"`          // 遥信动作次数（次）
	JitterTimeLimit      int                      `json:"jitterTimeLimit"`      // 抖动时间限值（秒s）
	JitterCountLimit     int                      `json:"jitterCountLimit"`     // 抖动次数限制
	JitterStartTime      string                   `json:"jitterStartTime"`      // 抖动发生开始时间
	JitterLastUpdateTime string                   `json:"jitterLastUpdateTime"` // 抖动发生最近一次的时间
	AlarmReasonDeduction string                   `json:"alarmReasonDeduction"` // 一次设备故障可能
}

// UpdateTFrequentAlarmReq 更新频繁告警请求
type UpdateTFrequentAlarmReq struct {
	Id                   int64                    `json:"id" binding:"required"` // 记录编号
	RuleId               string                   `json:"ruleId"`                // 规则id
	SubstationId         string                   `json:"substationId"`          // 变电站
	SubstationName       string                   `json:"substationName"`        // 变电站名称
	LineId               string                   `json:"lineId"`                // 配电线
	LineName             string                   `json:"lineName"`              // 馈线名称
	EquipmentId          string                   `json:"equipmentId"`           // 设备id
	EquipmentName        string                   `json:"equipmentName"`         // 设备名称
	RegionMrid           string                   `json:"regionMrid"`            // 区域
	SubregionMrid        string                   `json:"subregionMrid"`         // 子区域
	YxName               string                   `json:"yxName"`                // 遥信名称
	ScadaYxId            string                   `json:"scadaYxId"`             // 遥信配置点的id
	CurrentStatus        int                      `json:"currentStatus"`         // 当前状态：1-合，0-分
	AlarmStatus          alarm_status.AlarmStatus `json:"alarmStatus"`           // 告警状态
	ActionCount          int64                    `json:"actionCount"`           // 遥信动作次数（次）
	JitterTimeLimit      int                      `json:"jitterTimeLimit"`       // 抖动时间限值（秒s）
	JitterCountLimit     int                      `json:"jitterCountLimit"`      // 抖动次数限制
	JitterStartTime      string                   `json:"jitterStartTime"`       // 抖动发生开始时间
	JitterLastUpdateTime string                   `json:"jitterLastUpdateTime"`  // 抖动发生最近一次的时间
	AlarmReasonDeduction string                   `json:"alarmReasonDeduction"`  // 一次设备故障可能
}
