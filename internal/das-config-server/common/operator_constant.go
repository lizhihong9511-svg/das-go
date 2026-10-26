package common

const (
	// 操作状态常量
	SUCCEED = iota // 成功
	FAILED  = -1   // 失败

	// 遥信点类型(用于告警抑制 Key 的命名空间)
	YX_TYPE = 1

	// 确认状态
	ACK = 1

	// 调度器相关常量 (单位:毫秒)
	SCHEDULER_RATE = 10000 // 调度周期
	INIT_DELAY     = 30000 // 初始化延迟

	// Redis键前缀常量
	INHIBITION_HEADER = "t_dt_inhibition:"
	INHIBITION_ALL    = "t_dt_inhibition:*"
	REAL_ALARM_HEADER = "t_dt_real_alarm:" // 实时告警实时库头
	REAL_ALARM_ALL    = "t_dt_real_alarm*"

	// 错误消息常量
	REDIS_INSERT_FAILED   = "实时库插入操作失败"
	REDIS_SELECT_FAILED   = "实时库查询操作失败"
	REDIS_DELETE_FAILED   = "实时库删除操作失败"
	INHIBITION_TIME_ERROR = "抑制时间不合法"
	BEAN_TO_MAP_ERROR     = "bean转换成map失败 "
	REDIS_RESULT_EMPTY    = "从实时库查找结果为空"
	PARAM_IS_NULL         = "参数为空"
	PARAM_IS_NOT_JSON     = "参数不为json格式"
	PARAM_ERROR           = "参数错误"
	JSON_TO_BEAN_ERROR    = "解析json失败"

	// 标志位常量
	ENABLE_FLAG = 1 // 当前标签值为真

	// 数量限制常量
	MAX_ALARM_COUNT = 3000 // 最大告警数量
	ACK_ALARM_COUNT = 100  // 确认告警数量
	INVALID_DATA    = -1   // 无效数据

	// 实时告警类别ID (根据表：t_base_alarm_category)
	ALARM_CATEGORY_ID_REALALARM = "0"

	// 缓存相关常量
	CACHE_KEY = "cache_alarm" // 缓存中所有配置实体类的key

	// 配置版本信息前缀
	CONFIG_VERSION_PRE_KEY = "t_sys_table" // redis中表版本信息的前缀

	// 符号常量
	SYMBOL_STAR = "*" // 匹配符号

	// 表列字段常量
	TABLE_COLUMN_ID       = "id"       // ID字段
	TABLE_COLUMN_CATEGORY = "category" // 类别字段

	// Redis数据库编号 - 系统基础数据存放在内存库编号：0-9
	REDIS_BASEDATA_DB_NO = 0
)

// 多态状态常量
// 对应 Java: BlackRedConstant
const (
	// STATUS_REALTIME 实时态
	STATUS_REALTIME = "RealTimeState"
	// STATUS_FUTURE 未来态(红线图)
	STATUS_FUTURE = "FutureState"
	// STATUS_RESEARCH 研究态，此时数据来自断面
	STATUS_RESEARCH = "ResearchState"
)

// 一些额外的常量定义，可能在其他地方使用
const (
	// 通用状态码
	STATUS_SUCCESS = 0
	STATUS_ERROR   = -1

	// 数据库相关
	DB_QUERY_LIMIT_DEFAULT = 1000 // 默认查询限制
)
