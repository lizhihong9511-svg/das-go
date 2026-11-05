package mqttclient

import (
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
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
		clientOptions, err = mqtt.NewMQTTOptions(opts.Username, opts.Password, opts.Url, opts.Sender.ClientId, messageHandler, connectHandler, connectLostHandler)
		if err != nil {
			log.Errorf("创建MQTT选项失败: %v", err)
			return
		}
		// Bound connection startup and subscription/publish send-queue waits.
		clientOptions.SetConnectTimeout(30 * time.Second).SetWriteTimeout(5 * time.Second)

		Cli.Client = mt.NewClient(clientOptions)
		token := Cli.Client.Connect()
		if !token.WaitTimeout(30 * time.Second) {
			err = fmt.Errorf("连接MQTT超时: 30s")
			Cli.Client.Disconnect(0)
			return
		}
		if token.Error() != nil {
			err = fmt.Errorf("连接MQTT失败: %w", token.Error())
			Cli.Client.Disconnect(0)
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

// SendMessage 异步发送 MQTT 消息，绝不阻塞调用方。
//   - 用 5s 超时控制避免 token.Wait() 卡死；
//   - 客户端未初始化仅打错误日志，绝不 Fatalf/os.Exit（避免拖垮整个进程）；
//   - payload 入 goroutine 前完成 JSON 序列化，避免在 goroutine 内对 interface{} 二次断言的陷阱。
func SendMessage(topic string, payload interface{}) {
	if Cli.Client == nil {
		log.Errorf("MQTT客户端未初始化，topic=%s", topic)
		return
	}
	// 在 goroutine 启动前先把 payload 序列化成 []byte，
	// 避免把 interface{} 通过 goroutine 闭包再二次判断导致编译歧义。
	if payload == nil {
		log.Errorf("MQTT消息payload为空, topic=%s", topic)
		return
	}
	var data []byte
	switch v := payload.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		marshaled, err := json.Marshal(v)
		if err != nil {
			log.Errorf("序列化MQTT消息payload失败, topic=%s, err=%v", topic, err)
			return
		}
		data = marshaled
	}
	if len(data) == 0 {
		log.Errorf("MQTT消息payload序列化结果为空, topic=%s", topic)
		return
	}
	// 显式把 topic 与 data 作为参数传入 goroutine，避免任何闭包歧义。
	go func(t string, body []byte) {
		// 二次检查：goroutine 执行时客户端可能已经被清空。
		if Cli.Client == nil {
			log.Errorf("MQTT客户端在发送前被清空, topic=%s", t)
			return
		}
		done := make(chan error, 1)
		go func() {
			token := Cli.Client.Publish(t, 0, false, body)
			done <- token.Error()
		}()
		select {
		case err := <-done:
			if err != nil {
				log.Errorf("发送MQTT消息失败, topic=%s, err=%v", t, err)
			}
		case <-time.After(5 * time.Second):
			log.Errorf("发送MQTT消息超时, topic=%s", t)
		}
	}(topic, data)
}
