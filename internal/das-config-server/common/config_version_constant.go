package common

// ConfigVersionConstant 配置版本相关常量
// 对应Java: ConfigVersionConstant
const (
	// CONFIG_VERSION_ASTERISK 匹配符号
	ASTERISK = "*"

	// CONFIG_VERSION_REG_EX 特殊符号判断用正则表达式
	// 用于检测字符串中是否包含特殊字符
	REG_EX = "[\\n`~!@#$%^&*()+=|{}':;',\\[\\].<>/?~！@#￥%……&*（）——+|{}【】'；：\"\"'。， 、？-]"

	// CONFIG_VERSION_CRON 计划任务的默认cron表达式
	// 每15秒执行一次
	CRON = "0/15 * * * * ?"

	// CONFIG_VERSION_CACHE_KEY 缓存中所有配置版本实体类的key
	CONFIG_VERSION_CACHE_KEY = "configversion"
)

// 历史告警命令码
const (
	// 更新历史告警确认信息
	CODE_UPDATE_HISTORY_ALARM_ACK = "updateHistoryAlarmAck"
)
