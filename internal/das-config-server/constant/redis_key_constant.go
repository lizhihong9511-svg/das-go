package constant

// Redis Key 常量定义
const (
	// ===== 系统表版本监控 =====
	T_SYS_TABLE_YC          = "t_sys_table:t_scada_yc"       // 遥测版本信息实时监测表
	T_SYS_TABLE_CALCULATION = "t_sys_table:t_calculation"    // 逻辑计算版本信息实时监测表
	T_SYS_TABLE_STATICS     = "t_sys_table:t_statistics_cfg" // 统计点版本信息实时监测表

	// ===== 通用字段 =====
	VERSION      = "version"      // 版本关键字
	SAVE_PERIOD  = "save_period"  // 存盘间隔
	FILED_MRID   = "mrid"         // 点 ID
	STATION_MRID = "station_mrid" // 厂站 ID
	ENABLE_FLAG  = "enable_flag"  // 是否启用
	FIELD_VALUE  = "value"        // 值字段

	// ===== 配置遍历关键字 =====
	T_SCADA_YC_KEY      = "t_scada_yc:*"       // 遥测配置遍历关键字
	T_SCADA_YC_MRID_KEY = "t_scada_yc:"        // 遥测 MRID 前缀
	T_CALCULATION_KEY   = "t_calculation:*"    // 逻辑计算点遍历关键字
	T_STATICS_CFG_KEY   = "t_statistics_cfg:*" // 统计点配置遍历关键字

	// ===== 实时库数据关键字 =====
	T_DT_YC         = "t_dt_yc:"         // 遥测实时值关键字
	T_DT_CALC       = "t_dt_calc:"       // 逻辑计算实时值关键字
	T_DT_STATISTICS = "t_dt_statistics:" // 统计点实时值关键字
	T_DT_VALUE      = "value"            // 遥测值
	T_DT_QUALITY    = "quality"          // 质量码
	T_DT_MRID       = "mrid"             // 实时库中的 mrid

	// ===== 系统设置（历史数据清理相关） =====
	T_SYS_SETTING_MIN_HOLD_TIME = "t_sys_setting:histroy_min_hold_time" // 历史数据最短保留时间
	T_SYS_SETTING_MAX_HOLD_TIME = "t_sys_setting:histroy_max_hold_time" // 历史数据最长保留时间
	T_SYS_SETTING_DISK_USE      = "t_sys_setting:histroy_disk_use"      // 硬盘使用率阈值

	// ===== Redis 数据库编号 =====
	REDIS_BASEDATA_DB_NO = 0 // 系统基础数据存放数据库编号：0-9
)
