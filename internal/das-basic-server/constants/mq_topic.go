package constants

// MQ Topic 常量定义
// 与 Java 侧 Constants.java 对齐
const (
	// MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST 数据处理服务控制类请求Topic
	MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST = "ZNYFK_OPERATION_REQUEST"
	// MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND 数据处理服务控制类响应Topic
	MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND = "ZNYFK_OPERATION_RESPOND"

	// MQTOPIC_ZNYFK_CONTROL_RESPOND 控制服务响应Topic
	MQTOPIC_ZNYFK_CONTROL_RESPOND = "ZNYFK_CONTROL_RESPOND"

	// MQTAG_YXYCLOCK 遥信遥测封锁解锁Tag
	MQTAG_YXYCLOCK = "YXYCLOCK"

	// MQTAG_MANSET 人工置数置位Tag
	MQTAG_MANSET = "MANSET"

	// MQTAG_CONTROL 遥控Tag
	MQTAG_CONTROL = "CONTROL"

	// MQTAG_HANGTAG 挂牌摘牌Tag
	MQTAG_HANGTAG = "HANGTAG"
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

	// MQSubjectControlRespond 遥控响应 subject
	MQSubjectControlRespond = MQTOPIC_ZNYFK_CONTROL_RESPOND + "." + MQTAG_CONTROL

	// MQSubjectHangtagRequest 挂牌摘牌请求 subject
	MQSubjectHangtagRequest = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_REQUEST + "." + MQTAG_HANGTAG
	// MQSubjectHangtagRespond 挂牌摘牌响应 subject
	MQSubjectHangtagRespond = MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND + "." + MQTAG_HANGTAG
)
