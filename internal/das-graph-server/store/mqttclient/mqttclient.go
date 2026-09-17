package mqttclient

import (
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/options"
	"sync"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/mqtt"
	mt "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	mt.Client
}

var (
	Cli           = &Client{}
	once          sync.Once
	err           error
	clientOptions *mt.ClientOptions
)

func GetClientIns(opts *options.MQTTOptions, messageHandler mt.MessageHandler, connectHandler mt.OnConnectHandler, connectLostHandler mt.ConnectionLostHandler) (*Client, error) {
	if opts == nil && Cli.Client == nil {
		return nil, fmt.Errorf("获取MQTT客户端失败")
	}

	once.Do(func() {
		// 设置默认的连接丢失处理器（如果未提供）
		if connectLostHandler == nil {
			connectLostHandler = func(client mt.Client, err error) {
				log.Warnf("MQTT连接断开，等待自动重连... 错误: %v", err)
			}
		}

		// 设置默认的连接成功处理器
		if connectHandler == nil {
			connectHandler = func(client mt.Client) {
				log.Infof("MQTT连接成功建立（或重连成功）")
			}
		}

		clientOptions, err = mqtt.NewMQTTOptions(opts.Username, opts.Password, opts.Url, opts.Sender.ClientId, messageHandler, connectHandler, connectLostHandler)
		if err != nil {
			log.Errorf("创建MQTT选项失败: %v", err)
			return
		}
		clientOptions.SetAutoReconnect(true)
		Cli.Client = mt.NewClient(clientOptions)
		if token := Cli.Client.Connect(); token.Wait() && token.Error() != nil {
			err = fmt.Errorf("连接MQTT失败: %w", token.Error())
			log.Errorf("连接MQTT失败: %v", err)
			return
		}
	})

	if err != nil {
		return nil, errors.Wrapf(err, "连接MQTT失败")
	}

	if Cli.Client == nil {
		return nil, errors.Wrapf(err, "创建MQTT实例失败")
	}

	return Cli, nil
}

func SendMessage(topic string, payload interface{}) {
	if Cli.Client == nil {
		// P0 整改：不再 Fatalf，避免拉崩进程；改为 Errorf + 早返回
		log.Errorf("MQTT客户端未初始化，topic=%s", topic)
		return
	}
	sendToClient(Cli, topic, payload)
}

// SendMessage 实现 service.MqttPublisher interface
//
// S1-2 整改：包级 SendMessage 保留（向后兼容），新增方法版便于依赖注入
func (c *Client) SendMessage(topic string, payload interface{}) {
	if c == nil || c.Client == nil {
		log.Errorf("MQTT客户端未初始化，topic=%s", topic)
		return
	}
	sendToClient(c, topic, payload)
}

// sendToClient 实际发送逻辑
func sendToClient(c *Client, topic string, payload interface{}) {
	var data []byte
	var err error
	switch p := payload.(type) {
	case string:
		data = []byte(p)
	case []byte:
		data = p
	default:
		data, err = json.Marshal(payload)
		if err != nil {
			log.Errorf("JSON编码失败: %v", err)
		}
	}
	if token := Cli.Client.Publish(topic, 0, false, data); token.Wait() && token.Error() != nil {
		log.Errorf("发送MQTT消息失败: %v", token.Error())
		return
	}
}
