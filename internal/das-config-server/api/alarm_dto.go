package api

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/Interval_unit_enum"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
)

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
	// 消息ID
	Code *string `json:"code"`
	// 消息时间
	Time *int64 `json:"time"`
	// 查询的条件数据
	Data *ConditionInfo `json:"data"`
	// 统计明细的查询条件
	DetailCondition *StatisticDetailCondition `json:"detailCondition"`
}

// ConditionInfo 查询条件
type ConditionInfo struct {
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 开始时间,不能空
	BeginTime *int64 `json:"beginTime"`
	// 结束时间,不能为空
	EndTime *int64 `json:"endTime"`
	// 页码,不能为空
	Page *int `json:"page"`
	// 每页条数,不能为空
	PageItem *int `json:"pageItem"`
	// 类型列表
	TypeInfoList []*TypeInfo `json:"typeInfoList"`
	// 厂站ID,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 业务类型, 可以为空
	ProfessionTypeList []int `json:"professionTypeList"`
	// 要排除的类型列表
	ExcludeTypeInfoList []*TypeInfo `json:"excludeTypeInfoList"`
	// 排序方式,true:升序,false:降序
	OrderByAsc *bool `json:"orderByAsc"`
	// 告警等级列表
	LevelList []int `json:"levelList"`
	// 是否统计明细
	StatisticDetailFlag *bool `json:"statisticDetailFlag"`
	// 关键字
	Keyword *string `json:"keyword"`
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
	Keyword *string `json:"keyword"`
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

// GetHistoryAlarmInfo 查询历史告警消息结构体
type GetHistoryAlarmInfo struct {
	// 消息ID
	Code *string `json:"code"`
	// 消息时间
	Time *int64 `json:"time"`
	// 查询的条件数据
	Data *GetHistoryAlarmInfoConditionInfo `json:"data"`
}

// GetHistoryAlarmInfoConditionInfo 查询条件
type GetHistoryAlarmInfoConditionInfo struct {
	// 开始时间,可为空
	BeginTime *int64 `json:"beginTime"`
	// 结束时间, 可为空
	EndTime *int64 `json:"endTime"`
	// 页码,可为空
	Page *int `json:"page"`
	// 页码个数, 可为空
	PageItem *int `json:"pageItem"`
	// 告警类型
	Type *int `json:"type"`
	// 量测类型
	MeasureType *int `json:"measureType"`
	// 点唯一ID列表
	PointCombo *GetHistoryAlarmInfoPointCombo `json:"pointCombo"`
	// 厂站ID,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 业务类型, 可以为空
	ProfessionTypeList []int `json:"professionTypeList"`
	// 区域ID
	RegionMridList []string `json:"regionMridList"`
	// 子区域ID
	SubRegionMridList []string `json:"subRegionMridList"`
}

// GetHistoryAlarmInfoPointCombo 点类型
type GetHistoryAlarmInfoPointCombo struct {
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
}

// FrequentAlarmDTO 频繁告警DTO
type FrequentAlarmDTO struct {
	// 记录编号
	Id *int64 `json:"id"`
	// 变电站
	SubstationId *string `json:"substationId"`
	// 变电站名称
	SubstationName *string `json:"substationName"`
	// 配电线
	LineId *string `json:"lineId"`
	// 馈线名称
	LineName *string `json:"lineName"`
	// 设备id
	EquipmentId *string `json:"equipmentId"`
	// 设备名称
	EquipmentName *string `json:"equipmentName"`
	// 遥信名称
	YxName *string `json:"yxName"`
	// 遥信配置点的id
	ScadaYxId *string `json:"scadaYxId"`
	// 当前状态：1-合，0-分
	CurrentStatus *int `json:"currentStatus"`
	// 告警状态
	AlarmStatus *alarm_status.AlarmStatus `json:"alarmStatus"`
	// 遥信动作次数（次）
	ActionCount *int64 `json:"actionCount"`
	// 抖动时间限值（秒s）
	JitterTimeLimit *int `json:"jitterTimeLimit"`
	// 抖动次数限制
	JitterCountLimit *int `json:"jitterCountLimit"`
	// 抖动发生开始时间
	JitterStartTime *string `json:"jitterStartTime"`
	// 抖动发生最近一次的时间
	JitterLastUpdateTime *string `json:"jitterLastUpdateTime"`
}

// IntelligentAlarmRuleDTO 智能告警规则DTO
type IntelligentAlarmRuleDTO struct {
	// 记录编号
	Id *string `json:"id"`
	// 告警名称
	AlarmName *string `json:"alarmName"`
	// 告警描述
	AlarmDescription *string `json:"alarmDescription"`
	// 关联设备类型
	RelatedDeviceType *int `json:"relatedDeviceType"`
	// 关联设备类型
	RelatedDeviceTypeName *string `json:"relatedDeviceTypeName"`
	// 关联点告警类型
	RelatedPointAlarmType *alarm_type_enum.AlarmTypeEnum `json:"relatedPointAlarmType"`
	// 关联点告警类型描述
	RelatedPointAlarmTypeDesc *string `json:"relatedPointAlarmTypeDesc"`
	// 合并时间间隔
	MergeIntervalTimes *int `json:"mergeIntervalTimes"`
	// 合并时间间隔单位
	IntervalUnit *Interval_unit_enum.IntervalUnitEnum `json:"intervalUnit"`
	// 动作次数
	ActionCount *int `json:"actionCount"`
	// 动作时限（秒）
	ActionTimeLimit *int `json:"actionTimeLimit"`
	// 事件等级
	EventLevel *string `json:"eventLevel"`
	// 告警方式
	AlarmMethod *string `json:"alarmMethod"`
	// 是否启用
	EnableFlag *bool `json:"enableFlag"`
}

// TBasicAlarmDTO 基础告警DTO
type TBasicAlarmDTO struct {
	// 置位置数总数
	SetTotal *int64 `json:"setTotal"`
	// 挂牌总数
	TagTotal *int64 `json:"tagTotal"`
	// 跳接总数
	JumpTotal *int64 `json:"jumpTotal"`
	// 遥信封锁总数
	YxBlockTotal *int64 `json:"yxBlockTotal"`
	// 告警抑制总数
	AlarmSuppressTotal *int64 `json:"alarmSuppressTotal"`
	// 告警总数
	AlarmTotal *int64 `json:"alarmTotal"`
	// 列表条数
	ListTotal *int `json:"listTotal"`
	// 告警详情列表
	BasicAlarmList []*t_basic_alarm.TBasicAlarm `json:"basicAlarmList"`
}

// StatisticsDetailDto 统计历史告警明细条件类
type StatisticsDetailDto struct {
	// 统计点mrid
	Mrid *string `json:"mrid"`
	// 当前页
	Page *int `json:"page"`
	// 每页记录数
	Rows *int `json:"rows"`
	// 厂站ID列表,可以为空标识查询所有厂站
	StationMridList []string `json:"stationMridList"`
	// 设备ID列表,可以为空
	EquipmentMridList []string `json:"equipmentMridList"`
	// 关键字
	Keyword *string `json:"keyword"`
	// 设备大类
	EquipClass *int `json:"equipClass"`
	// 设备小类
	EquipType *int `json:"equipType"`
	// 点类型
	MridType *int `json:"mridType"`
	// 告警类型
	Type *int `json:"type"`
	// 量测类型
	MeasureType *int `json:"measureType"`
	// 告警等级
	AlarmLevel *int `json:"alarmLevel"`
	// 开始时间
	BeginTime *int64 `json:"beginTime"`
	// 结束时间
	EndTime *int64 `json:"endTime"`
}

// RealTimeDTO 实时数据DTO
type RealTimeDTO struct {
	// 当前页
	Page *int `json:"page"`
	// 每页记录数
	Rows *int `json:"rows"`
	// 设备mrids
	MridList []string `json:"mridList"`
}

// AlarmStatisticDto 告警统计DTO
type AlarmStatisticDto struct {
	// 告警时间
	Time *int64 `json:"time"`
	// 告警内容
	Content *string `json:"content"`
	// 设备名称
	EquipmentName *string `json:"equipmentName"`
	// 区域名称
	RegionName *string `json:"regionName"`
	// 分类名称
	TypeName *string `json:"typeName"`
}

// ZoneErrorDTO 台区异常DTO
type ZoneErrorDTO struct {
	// 开始时间
	StartTime *string `json:"startTime"`
	// 结束时间
	EndTime *string `json:"endTime"`
	// 台区id列表
	ZoneList []string `json:"zoneList"`
}

// PageDTO 分页DTO
type PageDTO struct {
	// 页码
	Page *int `json:"page"`
	// 每页记录数
	Rows *int `json:"rows"`
}
type PageQueryDTO struct {
	// 页码
	Page *int64 `json:"page" form:"page"`
	// 每页记录数
	Rows    *int64 `json:"rows" form:"rows"`
	Keyword string `json:"keyword" form:"keyword"`
}

// YxInfo 遥信数据类
type YxInfo struct {
	// 唯一ID
	Mrid *string `json:"mrid"`
	// 遥信值
	Value *int `json:"value"`
	// 质量码
	Quality *int `json:"quality"`
	// 设备mrid
	EquipmentMrid *string `json:"equipmentMrid"`
	// 类型
	Type *int `json:"type"`
	// 上个遥信信号的时间
	LastTime *int64 `json:"lastTime"`
}

// YxChangeInfo 遥信变化信息
type YxChangeInfo struct {
	// 命令码
	Code *string `json:"code"`
	// 时间戳(秒+毫秒,相对于UTC时间)
	Time *int64 `json:"time"`
	// 用于返回的唯一标识
	Uuid *string `json:"uuid"`
	// 数据列表
	Data []*YxInfo `json:"data"`
}

// TBasicAlarmQueryDTO 基础告警查询DTO
type TBasicAlarmQueryDTO struct {
	// 当前页
	Page *int `json:"page"`
	// 每页记录数
	Rows *int `json:"rows"`
	// 所属子区域
	SubregionMrid *string `json:"subregionMrid"`
	// 所属厂站
	StationMrid *string `json:"stationMrid"`
	// 所属馈线
	FeederMrid *string `json:"feederMrid"`
	// 所属台区
	RadioAreaMrid *string `json:"radioAreaMrid"`
	// 告警类型
	OperationType *int `json:"operationType"`
	// 告警状态
	AlarmState *int `json:"alarmState"`
	// 关键字(设备名称)
	Keyword *string `json:"keyword"`
}

// BasicAlarmMqReqInfo.BasicData 告警数据内部类
type BasicAlarmMqReqInfoBasicData struct {
	// 告警等级
	AlarmLevel *int `json:"alarmLevel"`
	// 告警状态
	AlarmState *int `json:"alarmState"`
	// 告警类型
	AlarmType *int `json:"alarmType"`
	// 告警值
	AlarmValue *int `json:"alarmValue"`
	// 设备id
	EquipmentMrid *string `json:"equipmentMrid"`
	// 设备名称
	EquipmentName *string `json:"equipmentName"`
	// 厂站id
	StationMrid *string `json:"stationMrid"`
	// 馈线id
	FeederMrid *string `json:"feederMrid"`
	// 图形id
	GraphId *string `json:"graphId"`
	// 操作告警类型
	OperationType *int `json:"operationType"`
	// 操作人名字
	OperatorName *string `json:"operatorName"`
	// 是否发布
	PublishFlag *int `json:"publishFlag"`
	// 台区id
	RadioAreaMrid *string `json:"radioAreaMrid"`
	// 子区域id
	SubregionMrid *string `json:"subregionMrid"`
	// 操作告警时间
	Time *string `json:"time"`
	// 告警描述
	Desc *string `json:"desc"`
}

// BasicAlarmMqReqInfo 基础告警MQ请求信息
type BasicAlarmMqReqInfo struct {
	// 识别码
	Code *string `json:"code"`
	// 告警数据
	Data *BasicAlarmMqReqInfoBasicData `json:"data"`
	// 来源
	Source *string `json:"source"`
	// 时间戳
	Time *int64 `json:"time"`
}

// SwitchDTO Switch节点传输对象
type SwitchDTO struct {
	// 是否断开
	IsOpen *bool `json:"isOpen"`
	// 设备子类型ID
	PsrTypeId *string `json:"psrTypeId"`
	// 父容器ID
	EquipmentContainerId *string `json:"equipmentContainerId"`
	// 点位ID
	PointId *string `json:"pointId"`
	// 点位类型ID
	PointTypeId *int `json:"pointTypeId"`
	// 是否常开
	IsNormalOpen *bool `json:"isNormalOpen"`
}

// MemInhibitionDataInfo 告警抑制数据信息
// 用来记录实时库中关于告警抑制相关的数据，定时向实时库取以及拿当前的数据
// 对应Java: MemInhibitionDataInfo
type MemInhibitionDataInfo struct {
	// 需要设置的告警抑制时间，由客户端发送过来
	ForbitTime *int `json:"forbitTime"`
	// 设置当前告警抑制的时间戳
	TimeStamp *int64 `json:"timeStamp"`
	// 厂站唯一索引号
	StationMrid *string `json:"stationMrid"`
	// 点唯一索引号
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
}

// ConfigVersionEntity 配置版本实体
// 对应Java: ConfigVersionEntity
type ConfigVersionEntity struct {
	// 版本号
	Version *int `json:"version"`
	// 表名
	TableName *string `json:"name"`
	// 发布时间(毫秒时间戳)
	PublishTime *int64 `json:"publish_time"`
}
