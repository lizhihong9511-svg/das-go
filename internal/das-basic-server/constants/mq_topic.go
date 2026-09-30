package constants

// MQ Topic 常量定义
// 与 Java 侧 Constants.java 对齐
const (
	// MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST 数据处理服务控制类请求Topic
	MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST = "ZNYFK_OPERATION_REQUEST"
	// MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND 数据处理服务控制类响应Topic
	MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND = "ZNYFK_OPERATION_RESPOND"

	// MQTAG_YXYCLOCK 遥信遥测封锁解锁Tag
	MQTAG_YXYCLOCK = "YXYCLOCK"

	// MQTAG_MANSET 人工置数置位Tag
	MQTAG_MANSET = "MANSET"
)

// NATS Subject 常量（NATS 使用 . 作为分隔符）
const (
	// MQSubjectYxYcLockRequest 遥信遥测封锁解锁请求 subject
	MQSubjectYxYcLockRequest = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST + "." + MQTAG_YXYCLOCK
	// MQSubjectYxYcLockRespond 遥信遥测封锁解锁响应 subject
	MQSubjectYxYcLockRespond = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND + "." + MQTAG_YXYCLOCK

	// MQSubjectYxYcSetValueRequest 人工置数置位请求 subject
	MQSubjectYxYcSetValueRequest = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST + "." + MQTAG_MANSET
	// MQSubjectYxYcSetValueRespond 人工置数置位响应 subject
	MQSubjectYxYcSetValueRespond = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND + "." + MQTAG_MANSET
)
