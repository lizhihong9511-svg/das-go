package mqttclient

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/options"
	"log"
	"sync"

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
			log.Printf("创建MQTT选项失败: %v", err)
			return
		}

		Cli.Client = mt.NewClient(clientOptions)
		if token := Cli.Client.Connect(); token.Wait() && token.Error() != nil {
			err = fmt.Errorf("连接MQTT失败: %w", token.Error())
			log.Printf("连接MQTT失败: %v", err)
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
