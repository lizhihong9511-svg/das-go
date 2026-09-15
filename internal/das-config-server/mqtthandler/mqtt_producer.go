package mqtthandler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// mqttPublishTimeout MQTT token.Wait() 的超时上限。
const mqttPublishTimeout = 5 * time.Second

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

// GetClient 获取底层MQTT客户端
func (p *MQTTPublisher) GetClient() mt.Client {
	return p.client
}

// Publish 发送 MQTT 消息（异步非阻塞）
// topic: 主题
// qos: 服务质量级别 (0, 1, 2)
// retain: 是否保留消息
// payload: 消息内容（支持 string、[]byte、struct、map 等）
// 对应paho.mqtt.golang的client.Publish()方法，原生异步实现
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

	// 发送消息（paho原生异步方法，立即返回Token）
	// 对应client.go第748行的Publish方法
	token := p.client.Publish(topic, qos, retain, msgBytes)

	// 异步等待完成(不阻塞调用方)
	go func() {
		// 超时上限保护,broker 断连时不被永久阻塞
		if !token.WaitTimeout(mqttPublishTimeout) {
			log.Errorf("MQTT 消息发布超时(>%v): topic=%s, qos=%d", mqttPublishTimeout, topic, qos)
			return
		}
		if token.Error() != nil {
			log.Errorf("发送 MQTT 消息失败：topic=%s, error=%v", topic, token.Error())
		} else {
			log.Debugf("MQTT 消息发送成功：topic=%s, qos=%d, size=%d bytes", topic, qos, len(msgBytes))
		}
	}()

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

// PublishAsync 异步发布方法（真正的异步，使用Token跟踪）
// 对应paho.mqtt.golang的异步机制，返回Token用于跟踪投递状态
// callback: 可选的回调函数，在消息发送完成（成功或失败）时调用
func PublishAsync(ctx context.Context, topic string, qos byte, payload interface{}, callback func(error)) {
	pub := GetPublisher()

	if pub.client == nil {
		if callback != nil {
			callback(fmt.Errorf("MQTT 客户端未初始化"))
		}
		return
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
			log.Errorf("序列化消息失败：%v", err)
			if callback != nil {
				callback(fmt.Errorf("序列化消息失败：%w", err))
			}
			return
		}
	}

	// 调用paho原生的异步Publish方法（立即返回，不阻塞）
	// 对应client.go第748-810行的实现
	token := pub.client.Publish(topic, qos, false, msgBytes)

	// 在后台goroutine中等待完成并调用回调
	go func() {
		// 超时上限保护,broker 断连时不被永久阻塞
		if !token.WaitTimeout(mqttPublishTimeout) {
			sendErr := fmt.Errorf("MQTT 异步消息发布超时(>%v): topic=%s", mqttPublishTimeout, topic)
			log.Errorf("%v", sendErr)
			if callback != nil {
				callback(sendErr)
			}
			return
		}

		// 检查错误
		var sendErr error
		if token.Error() != nil {
			sendErr = fmt.Errorf("发送 MQTT 消息失败：topic=%s, error=%v", topic, token.Error())
			log.Errorf("%v", sendErr)
		} else {
			log.Debugf("MQTT 异步消息发送成功：topic=%s, qos=%d, size=%d bytes", topic, qos, len(msgBytes))
		}

		// 调用回调函数
		if callback != nil {
			callback(sendErr)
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
