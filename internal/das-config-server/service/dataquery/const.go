package dataquery

// 查询实时数据常量
const (
	CODE_GET_DT_YX_LIST         = "t_dt_yx"            // 查询实时遥信
	CODE_GET_DT_YC_LIST         = "t_dt_yc"            // 查询实时遥测
	CODE_GET_DT_YK_LIST         = "t_dt_yk"            // 查询实时遥控
	CODE_GET_DT_DD_LIST         = "t_dt_dd"            // 查询实时电度
	CODE_GET_DT_SET_LIST        = "t_dt_set"           // 查询实时设点
	CODE_GET_DT_STATISTICS_YK   = "t_dt_statistics_yk" // 查询实时遥控统计(只有一条记录)
	CODE_GET_DT_EQUIPMENT_LIST  = "t_base_equipment"   // 查询实时设备信息
	CODE_GET_DT_STATISTICS_LIST = "t_dt_statistics"    // 查询实时统计
	CODE_GET_DT_CALC_LIST       = "t_dt_calc"          // 查询实时逻辑计算
	CODE_GET_DT_CALC_YX_LIST    = "t_dt_calc_yx"       // 查询实时逻辑计算数字量
	CODE_GET_DT_CALC_YC_LIST    = "t_dt_calc_yc"       // 查询实时逻辑计算模拟量
)

// Redis Key 前缀常量
const (
	DT_YX_KEY         = "t_dt_yx:"
	DT_YC_KEY         = "t_dt_yc:"
	DT_CALC_KEY       = "t_dt_calc:"
	DT_DD_KEY         = "t_dt_dd:"
	T_DAY_YC          = "t_day_yc:"
	T_YEAR_YC         = "t_year_yc:"
	T_HISTORY_YC      = "t_history_yc:"
	DT_STATISTICS_KEY = "t_dt_statistics_key:"
	IOT_KEY           = "iot:device:active:"
)

// 配置相关 Key 模式
const (
	T_STATION_CFG_KEY    = "t_base_station:*"    // 厂站配置
	T_FEEDER_CFG_KEY     = "t_base_feeder:*"     // 馈线配置
	T_RADIO_AREA_CFG_KEY = "t_base_radio_area:*" // 台区配置
)

// DataQueryType 数据查询类型枚举
type DataQueryType struct {
	Key  string // 业务类型标识
	Code string // Redis Key 前缀
}

var (
	// DATA_YX 遥信数据查询
	DATA_YX = DataQueryType{"data_yx", CODE_GET_DT_YX_LIST}
	// DATA_YC 遥测数据查询
	DATA_YC = DataQueryType{"data_yc", CODE_GET_DT_YC_LIST}
	// DATA_YK 遥控数据查询
	DATA_YK = DataQueryType{"data_yk", CODE_GET_DT_YK_LIST}
	// DATA_DD 电度数据查询
	DATA_DD = DataQueryType{"data_dd", CODE_GET_DT_DD_LIST}
	// DATA_SET 设点数据查询
	DATA_SET = DataQueryType{"data_set", CODE_GET_DT_SET_LIST}
	// DATA_STAT_YK 遥控统计数据查询
	DATA_STAT_YK = DataQueryType{"data_stat_yk", CODE_GET_DT_STATISTICS_YK}
	// DATA_EQUIP 设备数据查询
	DATA_EQUIP = DataQueryType{"data_equip", CODE_GET_DT_EQUIPMENT_LIST}
	// DATA_STAT 统计数据查询
	DATA_STAT = DataQueryType{"data_stat", CODE_GET_DT_STATISTICS_LIST}
	// DATA_CALC 逻辑计算数据查询
	DATA_CALC = DataQueryType{"data_calc", CODE_GET_DT_CALC_LIST}
	// DATA_CALC_YX 逻辑计算数字量查询
	DATA_CALC_YX = DataQueryType{"data_calc_yx", CODE_GET_DT_CALC_YX_LIST}
	// DATA_CALC_YC 逻辑计算模拟量查询
	DATA_CALC_YC = DataQueryType{"data_calc_yc", CODE_GET_DT_CALC_YC_LIST}
)

// DataQueryTypeMap 数据查询类型映射表，方便通过 key 快速查找
var DataQueryTypeMap = map[string]DataQueryType{
	"data_yx":      DATA_YX,
	"data_yc":      DATA_YC,
	"data_yk":      DATA_YK,
	"data_dd":      DATA_DD,
	"data_set":     DATA_SET,
	"data_stat_yk": DATA_STAT_YK,
	"data_equip":   DATA_EQUIP,
	"data_stat":    DATA_STAT,
	"data_calc":    DATA_CALC,
	"data_calc_yx": DATA_CALC_YX,
	"data_calc_yc": DATA_CALC_YC,
}

// getRedisPrefixKeyByType 根据查询类型获取 Redis Key 前缀
func getRedisPrefixKeyByType(queryType string) string {
	if dt, ok := DataQueryTypeMap[queryType]; ok {
		return dt.Code + ":"
	}
	return ""
}
