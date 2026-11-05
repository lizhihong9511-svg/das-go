package alarm_mq

// AlarmMessagePushInfo 告警推送队列
// 对应Java: AlarmMessagePushInfo
type AlarmMessagePushInfo struct {
	AlarmMessageCode
	// 告警来源
	Source string `json:"source"`
	// 告警推送消息
	Data *AlarmData `json:"data"`
}

// NewAlarmMessagePushInfo 创建告警推送消息实例
func NewAlarmMessagePushInfo() *AlarmMessagePushInfo {
	return &AlarmMessagePushInfo{
		AlarmMessageCode: AlarmMessageCode{
			Code: "AlarmEvent",
		},
	}
}

// AlarmData 告警消息内容
// 对应Java: AlarmMessagePushInfo.AlarmData
type AlarmData struct {
	// 责任区
	AreaMrid string `json:"areaMrid"`
	// 所属区域
	RegionMrid string `json:"regionMrid"`
	// 所属子区域
	SubregionMrid string `json:"subregionMrid"`
	// 厂站唯一标识
	StationMrid string `json:"stationMrid"`
	// 馈线
	FeederMrid string `json:"feederMrid"`
	// 台区
	RadioAreaMrid string `json:"radioAreaMrid"`
	// 点唯一标识
	Mrid string `json:"mrid"`
	// 点类型
	MridType int `json:"mridType"`
	// 测量类型
	MeasureType int `json:"measureType"`
	// 报警值：遥测允许小数，遥信使用 0/1。
	AlarmValue float64 `json:"alarmValue"`
	// 告警描述
	Desc string `json:"desc"`
	// 报警类型
	AlarmType int `json:"alarmType"`
	// 报警级别
	AlarmLevel int `json:"alarmLevel"`
	// 拓展信息,保留
	Extend string `json:"extend"`
	// 告警联动 0 表示不支持 1 表示支持
	JoinFlag int `json:"joinFlag"`
	// 语音告警 0 表示不支持 1 表示支持
	VoiceFlag int `json:"voiceFlag"`
	// 短信告警 0 表示不支持 1 表示支持
	SmsFlag int `json:"smsFlag"`
	// 确认标志 0 表示未确认 1 表示已确认
	AckFlag int `json:"ackFlag"`
	// 确认人,未确认的时候为空
	AckUser string `json:"ackUser"`
	// 确认时间
	AckTime int64 `json:"ackTime"`
	// 告警生成时间(毫秒时间戳)
	Time int64 `json:"time"`
	// 1 是告警 0是复归
	AlarmState int `json:"alarmState"`
	// 设备mrid
	EquipmentMrid string `json:"equipmentMrid"`
	// 二次设备mrid（二次设备转一次设备时保留原设备标识）
	SecondEquipmentMrid string `json:"secondEquipmentMrid"`
	// 设备名称
	EquipmentName string `json:"equipmentName"`
	// 业务类型
	ProfessionType int `json:"professionType"`
	// 是否推送
	PublishFlag int `json:"publishFlag"`
	// 存盘标志：1 写入历史告警，0 不保存；与 PublishFlag 的推送开关相互独立。
	AlarmSaveFlag int `json:"alarmSaveFlag"`
	// 告警类别
	AlarmCategory string `json:"alarmCategory"`
	// 详情类型,0无,1图形文件svg,2照片
	DetailType int `json:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为空
	DetailContent string `json:"detailContent"`
	// 设备小类
	EquipmentSmalltype int `json:"equipmentSmalltype"`
	// 设备大类
	EquipmentType int `json:"equipmentType"`
}
