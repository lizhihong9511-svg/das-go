// @File topics.go
// @Description
// @Author  wuhanqin
// @Create  2023/4/9 10:15

package rocketmqclient

import "git.utapp.cn/das-go/internal/das-config-server/common"

const (
	ExampleTopic = "FWPF_EXAMPLE_TOPIC"
	// BasicAlarmTopic 基础告警主题
	BasicAlarmTopic = common.MQTOPIC_ZNYFK_BASIC_ALARM
	// FrequentAlarmTopic 频繁告警主题（遥信变化）
	FrequentAlarmTopic = "ZNYFK_DTCHG"
	// AlarmMessageRevTopic 告警消息接收主题
	AlarmMessageRevTopic = common.ALARM_MESSAGE_REV
	// PCMSPFServiceMessageCenterPush 通用主题
)

// TopicList 该列表的主题程序启动时会创建一遍(已存在的不会重复创建)
var TopicList = []string{
	//ExampleTopic,
	BasicAlarmTopic,
	FrequentAlarmTopic,
	AlarmMessageRevTopic,
}
