// @File subscribers.go
// @Description
// @Author  wuhanqin
// @Create  2024/8/8 11:38

package mqtthandler

import (
	"context"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// RegistrySubscribers 添加要订阅的主题
func RegistrySubscribers(ctx context.Context, mtClient mqtt.Client) error {
	// 订阅遥控结果MQTT消息
	if err := SubscribeRemoteControlResult(mtClient); err != nil {
		return err
	}

	return nil
}
