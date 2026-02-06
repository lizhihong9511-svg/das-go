// @File topics.go
// @Description
// @Author  wuhanqin
// @Create  2023/4/9 10:15

package rocketmqclient

const (
	ExampleTopic = "FWPF_EXAMPLE_TOPIC"
	// PCMSPFServiceMessageCenterPush 通用主题
)

// TopicList 该列表的主题程序启动时会创建一遍(已存在的不会重复创建)
var TopicList = []string{
	ExampleTopic,
}
