package alarm_mq

// AlarmMessageOperatorInfo 告警操作消息
// 对应Java: AlarmMessageOperatorInfo
type AlarmMessageOperatorInfo struct {
	AlarmMessageCode
	// 操作数据
	Data *OperatorInfo `json:"data"`
}

// NewAlarmMessageOperatorInfo 创建告警操作消息实例
func NewAlarmMessageOperatorInfo() *AlarmMessageOperatorInfo {
	return &AlarmMessageOperatorInfo{
		AlarmMessageCode: AlarmMessageCode{
			Code: "AlarmOperatorEvent",
		},
	}
}

// OperatorInfo 操作信息
// 对应Java: AlarmMessageOperatorInfo.OperatorInfo
type OperatorInfo struct {
	// 操作人
	Operator string `json:"operator"`
	// 操作时间(毫秒时间戳)
	Time int64 `json:"time"`
	// 操作点列表
	OperatorList []*OperatorData `json:"operatorList"`
}

// OperatorData 操作点信息
// 对应Java: AlarmMessageOperatorInfo.OperatorInfo.OperatorData
type OperatorData struct {
	// 点唯一ID
	Mrid string `json:"mrid"`
	// 点类型
	MridType int `json:"mridType"`
	// 厂站唯一ID
	StationMrid string `json:"stationMrid"`
	// 告警时间(毫秒时间戳)
	Time int64 `json:"time"`
	// 告警级别
	AlarmLevel int `json:"alarmLevel"`
	// 所属区域
	RegionMrid string `json:"regionMrid"`
	// 所属子区域
	SubregionMrid string `json:"subregionMrid"`
}
