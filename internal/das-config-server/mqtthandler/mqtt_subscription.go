package mqtthandler

import (
	"context"
	"fmt"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// mqttSubscribeTimeout 与现有发布等待保持一致，默认最多等待 5 秒订阅确认。
// Subscribe 自身的发送等待由 MQTT 客户端的 WriteTimeout 另行限制。
const mqttSubscribeTimeout = 5 * time.Second

func subscribeTopic(ctx context.Context, client mqtt.Client, topic string, qos byte, handler mqtt.MessageHandler) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("订阅MQTT主题 %q 失败: %w", topic, err)
	}

	subscribeCtx, cancel := context.WithTimeout(ctx, mqttSubscribeTimeout)
	defer cancel()
	token := client.Subscribe(topic, qos, handler)
	if token == nil {
		return fmt.Errorf("订阅MQTT主题 %q 失败: 未返回订阅token", topic)
	}

	select {
	case <-subscribeCtx.Done():
		return fmt.Errorf("等待MQTT主题 %q 订阅确认失败: %w", topic, subscribeCtx.Err())
	case <-token.Done():
	}
	if err := subscribeCtx.Err(); err != nil {
		return fmt.Errorf("等待MQTT主题 %q 订阅确认失败: %w", topic, err)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("订阅MQTT主题 %q 失败: %w", topic, err)
	}

	// Paho 将 SUBACK 拒绝码放在 Result 中，不会将其转换成 token.Error()。
	result, ok := token.(interface{ Result() map[string]byte })
	if !ok {
		return fmt.Errorf("订阅MQTT主题 %q 失败: 未返回SUBACK结果", topic)
	}
	grantedQoS, ok := result.Result()[topic]
	if !ok {
		return fmt.Errorf("订阅MQTT主题 %q 失败: SUBACK缺少主题结果", topic)
	}
	if grantedQoS == 0x80 {
		return fmt.Errorf("订阅MQTT主题 %q 失败: broker拒绝订阅(SUBACK=0x80)", topic)
	}
	if grantedQoS > 2 || grantedQoS > qos {
		return fmt.Errorf("订阅MQTT主题 %q 失败: 非法SUBACK返回码0x%02x(请求QoS=%d)", topic, grantedQoS, qos)
	}
	if grantedQoS < qos {
		log.Warnw("MQTT订阅QoS降级", "topic", topic, "requested_qos", qos, "granted_qos", grantedQoS)
	}
	return nil
}
