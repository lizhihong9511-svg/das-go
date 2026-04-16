package alarm_rpc

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
)

// GetRealAlarmInfo 查询实时告警接口
type GetRealAlarmInfo struct {
	// 告警点列表
	Data []*AlarmValue `json:"data"`
	// 告警类型列表,可以为空
	MridType []*int `json:"mridType"`
	// 消息ID
	Code *alarm_info_code.AlarmInfoCode `json:"code"`
	// 时间
	Time *int64 `json:"time"`
	// 厂站
	StationMrid []*string `json:"stationMrid"`
	// 设备ID,可以为空
	EquipmentMridList []*string `json:"equipmentMridList"`
	// 业务类型,可以为空
	ProfessionTypeList []*int `json:"professionTypeList"`
	// 告警类别ID,可以为空
	AlarmCategoryId *string `json:"alarmCategoryId"`
}

// AlarmValue 实时告警消息的ID
type AlarmValue struct {
	// 唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
}
