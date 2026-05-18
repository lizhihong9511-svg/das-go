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

// TBaseKeys 所有需要监听的配置数据表的Redis key列表
// 包含基础配置表和配置版本表
var TBaseKeys = []string{
	TBaseAlarmCategory,
	TBaseStation,
	TBaseFeeder,
	TBaseRadioArea,
	T_SCADA_YC,
	T_CALCULATION,
	T_STATISTICS_CFG,
}

// ===== 配置版本监听表（不含前缀，Init会自动添加） =====
// 对应Java: ConfigVersionListen.init() 中监听的key
const (
	// T_SCADA_YC 遥测版本信息实时监测表
	T_SCADA_YC = "t_scada_yc"

	// T_CALCULATION 逻辑计算版本信息实时监测表
	T_CALCULATION = "t_calculation"

	// T_STATISTICS_CFG 统计点版本信息实时监测表
	T_STATISTICS_CFG = "t_statistics_cfg"
)

// ConfigVersionKeys 所有需要监听的配置数据表的Redis key列表
var ConfigVersionKeys = []string{
	T_SCADA_YC,
	T_CALCULATION,
	T_STATISTICS_CFG,
}
