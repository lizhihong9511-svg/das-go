package mqtthandler

import (
	"encoding/json"
	"strings"

	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

/**
 * @author yangdingming
 * @time 2026/5/22
 * @desc 遥控结果MQTT订阅者（对应Java的RemoteControlResultListener）
 * @version 1.0
 */

const (
	// RemoteControlResultTopic 遥控结果MQTT主题默认值（未配置时兜底），
	RemoteControlResultTopic = "/UIOT/Yk/Response/+"
)

// SubscribeRemoteControlResult 订阅遥控结果MQTT消息
// topic 优先取配置（mqtt.topics.remote-control-result），空则用默认值
func SubscribeRemoteControlResult(client mt.Client, topic string) error {
	if client == nil {
		return nil
	}

	if strings.TrimSpace(topic) == "" {
		topic = RemoteControlResultTopic
	}
	log.Info("订阅遥控结果MQTT主题: " + topic)

	token := client.Subscribe(topic, 0, func(c mt.Client, msg mt.Message) {
		payload := string(msg.Payload())
		log.Info("收到遥控结果MQTT消息", log.String("topic", msg.Topic()), log.String("payload", payload))

		// 简单校验：判断是否为JSON格式且包含data字段
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(payload), &raw); err != nil {
			log.Warn("遥控结果消息格式非法，跳过处理", log.String("payload", payload))
			return
		}
		if _, ok := raw["data"]; !ok {
			log.Info("非遥控结果消息，跳过处理", log.String("payload", payload))
			return
		}

		srv := service.NewService()
		if srv == nil {
			log.Error("服务实例为空，无法处理遥控结果")
			return
		}

		svc := srv.RemoteControlResultService()
		if svc == nil {
			log.Error("RemoteControlResultService为空，无法处理遥控结果")
			return
		}

		if err := svc.HandleRemoteControlResult(payload); err != nil {
			log.Error("处理遥控结果消息失败", log.String("payload", payload), log.Any("error", err))
		}
	})

	if token.Wait() && token.Error() != nil {
		return token.Error()
	}

	log.Info("遥控结果MQTT主题订阅成功")
	return nil
}
