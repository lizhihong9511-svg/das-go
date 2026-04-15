package api

// StatisticsDetailRealAlarmVO 告警分类条件类值域对象
type StatisticsDetailRealAlarmVO struct {
	// 遥信mrid列表
	YxMrids map[string]bool `json:"yxMrids"`
	// 遥测mrid列表
	YcMrids map[string]bool `json:"ycMrids"`
	// 遥控mrid列表
	YkMrids map[string]bool `json:"ykMrids"`
	// 逻辑计算mrid列表
	CalcMrids map[string]bool `json:"calcMrids"`
	// 所有mridType列表
	MridTypes map[int]bool `json:"mridTypes"`
	// 所有mrid列表
	Mrids map[string]bool `json:"mrids"`
	// 告警等级(原记录)
	Level *int `json:"level"`
	// 厂站ID列表,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID列表,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 关键字
	Keyword *string `json:"keyword"`
	// 点类型
	MridType *int `json:"mridType"`
	// 告警类型
	Type *int `json:"type"`
	// 量测类型
	MeasureType *int `json:"measureType"`
	// 告警等级
	AlarmLevel *int `json:"alarmLevel"`
}

// AlarmConfirmVO 告警确认VO
type AlarmConfirmVO struct {
	// 子区域
	SubregionMrid *string `json:"subregionMrid"`
	// 确认人
	AckUser *string `json:"ackUser"`
	// 是否全部确认
	AckAll *bool `json:"ackAll"`
	// 告警确认消息列表
	AckList []*HistoryAlarmVO `json:"ackList"`
	// code
	Code *string `json:"code"`
}

// PaginateVO 手动分页类
type PaginateVO struct {
	// 当前页
	Page int `json:"page"`
	// 每页记录数
	Rows int `json:"rows"`
	// 总记录数
	Total int `json:"total"`
	// 分页总数
	Pages int `json:"pages"`
	// 数据列表
	Data interface{} `json:"data"`
}

// HistoryAlarmVO HistoryAlarmVO对象
type HistoryAlarmVO struct {
	// 历史记录ID
	Id *int64 `json:"id"`
	// 告警类型
	Type *int `json:"type"`
	// 告警类型名称
	AlarmTypeName *string `json:"alarmTypeName"`
	// 点类型
	MridType *int `json:"mridType"`
	// 点类型名称
	MridTypeName *string `json:"mridTypeName"`
	// 测量类型
	MeasureType *int `json:"measureType"`
	// 测量类型名称
	MeasureTypeName *string `json:"measureTypeName"`
	// 点标识
	Mrid *string `json:"mrid"`
	// 点名称
	MridName *string `json:"mridName"`
	// 告警时间
	Time *int64 `json:"time"`
	// 时间字符串
	TimeStr *string `json:"timeStr"`
	// 告警内容
	Content *string `json:"content"`
	// 告警确认标识
	AckFlag *int `json:"ackFlag"`
	// 告警确认人
	AckUser *string `json:"ackUser"`
	// 告警确认时间
	AckTime *int64 `json:"ackTime"`
	// 告警级别
	Level *int `json:"level"`
	// 告警级别名称
	LevelName *string `json:"levelName"`
	// 所属厂站
	StationMrid *string `json:"stationMrid"`
	// 所属厂站名称
	StationName *string `json:"stationName"`
	// 告警值
	Value *int `json:"value"`
	// 告警状态
	State *int `json:"state"`
	// 拓展字段
	Extend *string `json:"extend"`
	// 设备ID
	EquipmentMrid *string `json:"equipmentMrid"`
	// 设备名称
	EquipmentName *string `json:"equipmentName"`
	// 业务类型
	ProfessionType *int `json:"professionType"`
	// 业务类型名称
	ProfessionTypeName *string `json:"professionTypeName"`
	// 详情类型,0无,1图形文件svg,2照片
	DetailType *int `json:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为空
	DetailContent *string `json:"detailContent"`
	// 馈线id
	FeederMrid *string `json:"feederMrid"`
	// 馈线名称
	FeederName *string `json:"feederName"`
	// 台区id
	RadioAreaMrid *string `json:"radioAreaMrid"`
	// 台区名称
	RadioAreaName *string `json:"radioAreaName"`
	// 告警类别
	AlarmCategory *string `json:"alarmCategory"`
}

// ZoneAreaErrorVO 台区异常数据VO
type ZoneAreaErrorVO struct {
	// id
	Id *string `json:"id"`
	// 描述
	Desc *string `json:"desc"`
	// 发生次数
	OccurrenceTimes *string `json:"occurrenceTimes"`
	// 持续时间
	ContinuousTime *string `json:"continuousTime"`
	// 台区id
	RadioAreaMrid *string `json:"radioAreaMrid"`
}

// AlarmStatisticVO 告警统计数据VO
type AlarmStatisticVO struct {
	// 全部
	AllType *int64 `json:"allType"`
	// 事故
	Accident *int64 `json:"accident"`
	// 异常
	Abnormal *int64 `json:"abnormal"`
	// 越限
	OverLimit *int64 `json:"overLimit"`
	// 变位
	Displacement *int64 `json:"displacement"`
	// 告知
	Inform *int64 `json:"inform"`
}
