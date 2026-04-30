package common

// TBaseKeyConstant 系统版本表(t_sys_table)中的表redis的key的常量
// 对应Java的 TBaseKeyConstant 接口
const (
	// TBaseAlarmCategory 告警分类表
	TBaseAlarmCategory = "t_base_alarm_category"

	// TBaseStation 厂站表
	TBaseStation = "t_base_station"

	// TBaseFeeder 馈线表
	TBaseFeeder = "t_base_feeder"

	// TBaseRadioArea 台区表
	TBaseRadioArea = "t_base_radio_area"
)

// TBaseKeys 所有基础配置数据表的Redis key列表
// 用于缓存初始化时遍历所有需要加载的表
var TBaseKeys = []string{
	TBaseAlarmCategory,
	TBaseStation,
	TBaseFeeder,
	TBaseRadioArea,
}
