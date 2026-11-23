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
	DT_YX_KEY   = "t_dt_yx:"
	DT_YC_KEY   = "t_dt_yc:"
	DT_CALC_KEY = "t_dt_calc:"
	DT_LOAD     = "t_dt_load:"
	DT_DD_KEY   = "t_dt_dd:"
	DT_YK_KEY   = "t_dt_yk:"
	// T_TMP_CONTROL_LOCK 遥控闭锁设备集合 Redis key 前缀(对应 Java: TDtKeyConstant.T_TMP_CONTROL_LOCK)
	T_TMP_CONTROL_LOCK = "t_tmp_control_lock:"
	T_DAY_YC           = "t_day_yc:"
	T_YEAR_YC          = "t_year_yc:"
	T_HISTORY_YC       = "t_history_yc:"
	DT_STATISTICS_KEY  = "t_dt_statistics_key:"
	IOT_KEY            = "iot:device:active:"
)

// 实时库 Hash 字段名常量
const (
	// YX_FIELD_VALUE 遥信实时值
	YX_FIELD_VALUE = "value"
	// YX_FIELD_QUALITY 遥信质量码
	YX_FIELD_QUALITY = "quality"
	// YX_FIELD_TIME_STAMP 遥信更新时间
	YX_FIELD_TIME_STAMP = "time_stamp"
	// YX_FIELD_LOCK 遥信封锁标志(历史字段名，部分环境仍可能写入)
	YX_FIELD_LOCK = "lock"
	// YX_FIELD_RT_LOCK_FLAG 遥信实时封锁标志(数据处理服务实际写入的字段名)
	YX_FIELD_RT_LOCK_FLAG = "rt_lock_flag"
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

// 监测点常量（包内使用，不导出）
const (
	// 变压器类型码
	transformer_type = 10001

	// 公变相关
	rev_wh_day         = "RevWh_Day"     // 公变总日用电量模型
	totw               = "TotW"          // 公变总有功功率模型
	transformer_sup_wh = "SupWh"         // 公变总下网电量模型
	load_rate          = "LoadRate"      // 公变负荷率模型
	linv_phs_ab        = "LinV_phsAB"    // 公变AB线电压模型
	phv_phs_a          = "PhV_phsA"      // 公变A相电压模型
	imb_ng_a           = "ImbNgA"        // 公变电流不平衡模型
	ptuv_alm           = "PTUV_Alm"      // 公变欠压告警模型
	power_off_alm      = "PowerOff_Alm"  // 公变停电告警模型
	ptoc_hvld_alm      = "PTOC_Hvld_Alm" // 公变过载压告警模型
	imb_ng_a_alm       = "ImbNgA_Alm"    // 公变电流不平衡告警模型

	// FTU相关
	ftu_ptov_alm      = "PTOV_Alm"      // FTU过压告警模型
	ftu_ptoc_hvld_alm = "PTOC_Hvld_Alm" // FTU重载告警模型
	ftu_ptoc_ovld_alm = "PTOC_Ovld_Alm" // FTU过载告警模型
	ftu_linv_phs_ab   = "Ua/Uab1"       // FTUAB线电压模型
	mx_uab            = "Uab"           // 变电站母线AB线电压模型
	mx_ubc            = "Ubc"           // 变电站母线AB线电压模型
	mx_uca            = "Uca"           // 变电站母线AB线电压模型
	ftu_power         = "P1"            // FTU有功功率模型（RPC通用模板）
	ftu_ia            = "Ia1"           // FTUA相电流模型（RPC通用模板）
	ftu_ib            = "Ib"            // FTUA相电流模型
	ftu_ic            = "Ic"            // FTUA相电流模型
	ftu_load_rate     = "LoadRate"

	// 储能相关
	energy_storage_totw_se         = "TotW_SE"        // 储能总有功功率模型
	energy_storage_dis_chad_wh_tot = "DisChad_Wh_Tot" // 储能总放电量模型
	energy_storage_dis_chad_wh_day = "DisChad_Wh_Day" // 储能日放电量模型

	// 光伏相关
	solar_power_dwh   = "DWh"   // 光伏日发电量模型
	solar_power_totwh = "TotWh" // 光伏总发电量模型
	solar_power_totw  = "TotW"  // 光伏总有功功率模型

	// 光伏遥信相关（动作=1 时运行状态判定为异常）
	pv_flt_stop     = "FltStop"    // 光伏故障停运遥信
	pv_lim_pwr_stop = "LimPwrStop" // 光伏限电停机遥信
	pv_test_alm     = "TestAlm"    // 光伏点检遥信

	// 量测开关相关
	smart_measuring_switch_totw   = "TotW"  // 量测开关总有功功率模型
	smart_measuring_switch_sup_wh = "SupWh" // 量测开关正向有功电量模型

	// 塑壳断路器相关
	shell_breaker_totw = "TotW" // 塑壳断路器总有功功率模型
)
