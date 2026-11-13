// @File subscribers.go
// @Description
// @Author  wuhanqin
// @Create  2024/8/8 11:38

package mqtthandler

import (
	"context"

	"git.utapp.cn/das-go/internal/pkg/options"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// mqttOptions 业务MQTT配置（含订阅主题），由 app 启动时通过 SetMQTTOptions 注入。
// ConnectHandler（OnConnect 回调）签名固定无法传参，重连时也要重新订阅，故用包级注入。
var mqttOptions *options.MQTTOptions

// SetMQTTOptions 注入MQTT业务配置；必须在 initMqtt 连接建立之前调用
// （OnConnect 回调触发 RegistrySubscribers 时读取）
func SetMQTTOptions(opts *options.MQTTOptions) {
	mqttOptions = opts
}

// RegistrySubscribers 添加要订阅的主题
// topic 配置来自 mqtt.topics（yaml），未配置时各订阅器使用默认值
func RegistrySubscribers(ctx context.Context, mtClient mqtt.Client) error {
	_ = ctx

	// 订阅遥控结果MQTT消息
	if err := SubscribeRemoteControlResult(mtClient, mqttOptions.GetTopic(options.MQTTTopicKeyRemoteControlResult, "")); err != nil {
		return err
	}

	return nil
}
