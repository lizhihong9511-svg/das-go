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
	//srv := srvv1.NewService()

	//// 示例主题
	//err := slotstatustopic.Subscribe(cli.Client, srv)
	//if err != nil {
	//	return err
	//}

	return nil
}
