package alarm_mq

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"

// AlarmMessageJoinCtrlInfo 告警联动推送消息
// 对应Java: AlarmMessageJoinCtrlInfo
type AlarmMessageJoinCtrlInfo struct {
	AlarmMessageCode
	// 联动数据实例
	Data *JoinData `json:"data"`
}

// NewAlarmMessageJoinCtrlInfo 创建告警联动消息实例
func NewAlarmMessageJoinCtrlInfo() *AlarmMessageJoinCtrlInfo {
	return &AlarmMessageJoinCtrlInfo{
		AlarmMessageCode: AlarmMessageCode{
			Code: alarm_info_code.ALARM_JOIN_CTRL.Code,
		},
	}
}

// JoinData 联动数据
// 对应Java: AlarmMessageJoinCtrlInfo.JoinData
type JoinData struct {
	// 厂站唯一ID
	StationMrid string `json:"stationMrid"`
	// 设备ID
	EquipmentMrid string `json:"equipmentMrid"`
	// 点类型
	MridType int `json:"mridType"`
	// 点唯一ID
	Mrid string `json:"mrid"`
	// 表码值
	AlarmState int `json:"alarmState"`
	// 告警值：保留遥测小数。
	AlarmValue float64 `json:"alarmValue"`
	// 告警时间(毫秒时间戳),用于匹配历史记录
	Time int64 `json:"time"`
	// 详情类型,0无,1图形文件svg,2照片
	DetailType int `json:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为完整路径
	DetailContent string `json:"detailContent"`
}
