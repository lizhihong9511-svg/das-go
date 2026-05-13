package mqtthandler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// MQTTPublisher MQTT 发布者（生产者）
type MQTTPublisher struct {
	client mt.Client
}

// 全局单例变量
var (
	publisherOnce sync.Once
	publisher     *MQTTPublisher
)

// GetPublisher 获取全局唯一的 Publisher 实例（单例模式）
func GetPublisher() *MQTTPublisher {
	publisherOnce.Do(func() {
		log.Info("初始化全局 MQTT Publisher")
		publisher = &MQTTPublisher{
			client: mqttclient.Cli.Client,
		}
	})
	return publisher
}

// Publish 发送 MQTT 消息
// topic: 主题
// qos: 服务质量级别 (0, 1, 2)
// retain: 是否保留消息
// payload: 消息内容（支持 string、[]byte、struct、map 等）
func (p *MQTTPublisher) Publish(topic string, qos byte, retain bool, payload interface{}) error {
	if p.client == nil {
		return fmt.Errorf("MQTT 客户端未初始化")
	}

	// 序列化消息体
	var msgBytes []byte
	var err error

	switch v := payload.(type) {
	case string:
		msgBytes = []byte(v)
	case []byte:
		msgBytes = v
	default:
		msgBytes, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("序列化消息失败：%w", err)
		}
	}

	// 发送消息
	token := p.client.Publish(topic, qos, retain, msgBytes)

	// 等待完成并检查错误
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("发送 MQTT 消息失败：topic=%s, error=%w", topic, token.Error())
	}

	log.Infof("MQTT 消息发送成功：topic=%s, qos=%d, size=%d bytes", topic, qos, len(msgBytes))
	return nil
}

// SendJSON 发送 JSON 格式消息（便捷方法）
func (p *MQTTPublisher) SendJSON(topic string, data interface{}, qos byte) error {
	return p.Publish(topic, qos, false, data)
}

// SendString 发送字符串消息（便捷方法）
func (p *MQTTPublisher) SendString(topic string, message string, qos byte) error {
	return p.Publish(topic, qos, false, message)
}

// ========== 包级别的便捷函数（无需实例化）==========

// Publish 全局发布方法（最简单，推荐使用）
func Publish(ctx context.Context, topic string, qos byte, payload interface{}) error {
	return GetPublisher().Publish(topic, qos, false, payload)
}

// PublishWithRetry 带重试的发布方法
// maxRetries: 最大重试次数
func PublishWithRetry(ctx context.Context, topic string, qos byte, payload interface{}, maxRetries int) error {
	pub := GetPublisher()
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		err := pub.Publish(topic, qos, false, payload)
		if err == nil {
			return nil // 发送成功
		}
		lastErr = err
		log.Warnf("MQTT 消息发送失败，第 %d 次重试：%v", i+1, err)
	}

	return fmt.Errorf("MQTT 消息发送失败，已重试 %d 次：%w", maxRetries, lastErr)
}

// PublishAsync 异步发布方法（不阻塞）
func PublishAsync(ctx context.Context, topic string, qos byte, payload interface{}, callback func(error)) {
	go func() {
		err := GetPublisher().Publish(topic, qos, false, payload)
		if callback != nil {
			callback(err)
		}
	}()
}

// BatchPublish 批量发布消息
type Message struct {
	Topic   string      `json:"topic"`
	Payload interface{} `json:"payload"`
}

func BatchPublish(messages []Message, qos byte, retain bool) error {
	pub := GetPublisher()
	var errors []error

	for _, msg := range messages {
		err := pub.Publish(msg.Topic, qos, retain, msg.Payload)
		if err != nil {
			errors = append(errors, err)
			log.Errorf("批量发送失败：topic=%s, error=%v", msg.Topic, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("批量发送失败，共 %d 条消息出错", len(errors))
	}
	return nil
}
