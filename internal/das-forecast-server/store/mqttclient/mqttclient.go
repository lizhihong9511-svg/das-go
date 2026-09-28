// @File mqttclient.go
// @Description forecast-server 的 MQTT 客户端单例
// @Author  wuhanqin

package mqttclient

import (
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/mqtt"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// Client 包装 paho mqtt.Client
type Client struct {
	mt.Client
}

var (
	Cli           = &Client{}
	once          sync.Once
	err           error
	clientOptions *mt.ClientOptions
)

// GetClientIns 获取 MQTT 客户端单例；重复调用返回首次创建的实例。
// messageHandler/connectHandler/connectLostHandler 仅首次调用生效。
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

	return Cli, nil
}

// GetClient 返回已经初始化的 MQTT 客户端（未初始化返回 nil）
func GetClient() *Client {
	if Cli == nil || Cli.Client == nil {
		return nil
	}
	return Cli
}

// PublishTimeout 默认 MQTT 发送等待超时
var PublishTimeout = 5 * time.Second