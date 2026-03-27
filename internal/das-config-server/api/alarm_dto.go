package api

import matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"

// RealAlarmTotal 实时告警统计数据
type RealAlarmTotal struct {
	// 设备日异常总次数（alarmCategory = 2）
	DayAbnormalTotal int64 `json:"dayAbnormalTotal"`
	// 设备日故障总次数（alarmCategory = 1）
	DayFaultTotal int64 `json:"dayFaultTotal"`
	// 设备周异常次数
	WeekAbnormalTotal int64 `json:"weekAbnormalTotal"`
	// 设备周故障次数
	WeekFaultTotal int64 `json:"weekFaultTotal"`
	// 设备月异常次数
	MonthAbnormalTotal int64 `json:"monthAbnormalTotal"`
	// 设备月故障次数
	MonthFaultTotal int64 `json:"monthFaultTotal"`
	// 设备年异常次数
	YearAbnormalTotal int64 `json:"yearAbnormalTotal"`
	// 设备年故障次数
	YearFaultTotal int64 `json:"yearFaultTotal"`
	// 设备周正常运行率
	WeekNormalRate float64 `json:"weekNormalRate"`
	// 设备月正常运行率
	MonthNormalRate float64 `json:"monthNormalRate"`
	// 设备年正常运行率
	YearNormalRate float64 `json:"yearNormalRate"`
}

// StatisticsDetailRealAlarmVO 告警分类条件类值域对象
type StatisticsDetailRealAlarmReqPage struct {
	// 遥信mrid列表
	YxMrids []string `json:"yxMrids"`
	// 遥测mrid列表
	YcMrids []string `json:"ycMrids"`
	// 遥控mrid列表
	YkMrids []string `json:"ykMrids"`
	// 逻辑计算mrid列表
	CalcMrids []string `json:"calcMrids"`
	// 所有mridType列表
	MridTypes []int `json:"mridTypes"`
	// 所有mrid列表
	Mrids []string `json:"mrids"`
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
	AlarmLevel                    *int `json:"alarmLevel"`
	matev1.PageNoAndPageSizeQuery      //分页
}

type HistoryAlarmCondition struct {
	// 消息时间
	Time int64 `json:"time"`
	// 查询的条件数据
	Data *ConditionInfo `json:"data"`
	// 统计明细的查询条件
	DetailCondition *StatisticDetailCondition `json:"detailCondition"`
}

// ConditionInfo 查询条件
type ConditionInfo struct {
	// 点唯一ID
	Mrid string `json:"mrid"`
	// 开始时间,不能空
	BeginTime int64 `json:"beginTime"`
	// 结束时间,不能为空
	EndTime int64 `json:"endTime"`
	// 页码,不能为空
	Page int `json:"page"`
	// 每页条数,不能为空
	PageItem int `json:"pageItem"`
	// 类型列表
	TypeInfoList []TypeInfo `json:"typeInfoList"`
	// 厂站ID,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 业务类型, 可以为空
	ProfessionTypeList []int `json:"professionTypeList"`
	// 要排除的类型列表
	ExcludeTypeInfoList []TypeInfo `json:"excludeTypeInfoList"`
	// 排序方式,true:升序,false:降序
	OrderByAsc bool `json:"orderByAsc"`
	// 告警等级列表
	LevelList []int `json:"levelList"`
	// 是否统计明细
	StatisticDetailFlag bool `json:"statisticDetailFlag"`
	// 关键字
	Keyword string `json:"keyword"`
	// 区域ID
	RegionMridList []string `json:"regionMridList"`
	// 子区域ID
	SubRegionMridList []string `json:"subRegionMridList"`
}

// StatisticDetailCondition 统计明细的查询条件
type StatisticDetailCondition struct {
	// 告警类型
	Type *int `json:"type"`
	// 点类型
	MridType *int `json:"mridType"`
	// 测量类型
	MeasureType *int `json:"measureType"`
	// 告警等级
	AlarmLevel *int `json:"alarmLevel"`
	// 厂站ID,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 关键字
	Keyword string `json:"keyword"`
}

// TypeInfo 类型类
type TypeInfo struct {
	// 告警类型
	Type *int `json:"type"`
	// 点类型
	MridType *int `json:"mridType"`
	// 测量类型
	MeasureType *int `json:"measureType"`
}
