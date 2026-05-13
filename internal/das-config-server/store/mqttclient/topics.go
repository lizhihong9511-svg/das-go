// @File topics.go
// @Description
// @Author  wuhanqin
// @Create  2024/8/8 11:42

package mqttclient

type MQTTTopic string

const (
	MQTTTestTopic MQTTTopic = "Test"

	// 操作记录主题
	HistoryOperateTopic MQTTTopic = "/UIOT/HB/T40/RECORD"
	// SOE 告警主题
	SOEAlarmTopic MQTTTopic = "/UIOT/HB/DEVICE/SOE"
)
