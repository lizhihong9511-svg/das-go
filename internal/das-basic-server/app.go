// @File app.go
// @Description
// @Author  liuweihao
// @Create  2026/09/23

package das_basic_server

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-basic-server/biztext"
	"git.utapp.cn/das-go/internal/das-basic-server/config"
	"git.utapp.cn/das-go/internal/das-basic-server/mqhandler"
	"git.utapp.cn/das-go/internal/das-basic-server/options"
	"git.utapp.cn/das-go/internal/das-basic-server/store/database"
	"git.utapp.cn/das-go/internal/das-basic-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/das-go/internal/pkg/messageconfig"
	"git.utapp.cn/das-go/internal/pkg/messages"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
	mt "github.com/eclipse/paho.mqtt.golang"
	"github.com/spf13/viper"
)

const commandDesc = `this is a server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	messages.MustLoad()

	// 初始化默认配置
	opts := options.NewOptions()

	// 创建一个应用
	log.Info("开始创建应用...")
	application := app.NewApp("das-basic-server",
		basename,
		app.WithOptions(opts),
		app.WithDescription(commandDesc),
		app.WithDefaultValidArgs(),
		app.WithRunFunc(run(opts)), // 指定应用入口方法
	)

	return application
}

// run 应用入口方法，runCommand 中调用此方法，最终执行的是此方法返回的匿名函数
func run(opts *options.Options) app.RunFunc {
	return func(basename string) error {
		// 初始化日志
		log.Info("初始化日志...")
		log.Init(opts.Log)
		defer log.Flush()

		if err := biztext.Register(); err != nil {
			return err
		}
		if _, err := messageconfig.Initialize(viper.GetViper()); err != nil {
			return err
		}

		// 初始化数据源
		log.Info("初始化多数据源")
		if err := datasource.GetDataSourceManager().InitFromViper(); err != nil {
			return err
		}

		// 初始化redis数据源
		if err := datasource.GetRedisManager().InitFromViper(); err != nil {
			return err
		}

		// 初始化链路追踪
		log.Info("初始化链路追踪...")
		err := sky.New(&sky.Options{
			EnableType: opts.SkywalkingOptions.EnableType,
			Addr:       opts.SkywalkingOptions.Addr,
			ServerName: basename,
		})
		if err != nil {
			return err
		}

		cfg, err := config.CreateConfigFromOptions(opts)
		if err != nil {
			return err
		}

		// 初始化MQTT
		if err := initMqtt(opts.MQTTOptions); err != nil {
			log.Warnf("初始化 MQTT 失败: %v", err)
		}

		// 初始化并注册 NATS 消费者
		_, err = message.InitAndRegisterNATSConsumer(func(registry *message.NATSConsumerRegistry) error {
			return mqhandler.RegisterNATSConsumers(registry)
		})
		if err != nil {
			log.Warnf("初始化 NATS 消费者失败: %v", err)
		}

		return Run(cfg)
	}
}

func initMqtt(opts *genericoptions.MQTTOptions) error {
	log.Info("启动MQTT...")
	if opts == nil || opts.Url == "" {
		log.Warn("MQTT未配置完整, 将不启用")
		return nil
	}

	onConnect := func(client mt.Client) {
		log.Info("MQTT连接成功")

		// 订阅遥控响应主题
		storeIns, err := database.GetRDSFactory()
		if err != nil {
			log.Warnf("获取数据库工厂失败，无法订阅遥控响应主题: %v", err)
			return
		}
		handler := mqhandler.NewYkControlHandler(storeIns.HistoryOperateRepository())
		if token := client.Subscribe("/UIOT/Yk/Response/#", 1, func(c mt.Client, msg mt.Message) {
			handler.HandleMQTTMessage(msg.Payload())
		}); token.Wait() && token.Error() != nil {
			log.Warnf("订阅遥控响应主题失败: %v", token.Error())
		} else {
			log.Info("订阅遥控响应主题成功")
		}
	}

	ins, err := mqttclient.GetClientIns(opts, defaultMessageHandler, onConnect, connectLostHandler)
	if err != nil {
		return fmt.Errorf("获取MQTT客户端实例失败: %w", err)
	}

	if ins == nil {
		return fmt.Errorf("MQTT客户端实例为空")
	}

	log.Info("MQTT客户端初始化完成")
	return nil
}

func defaultMessageHandler(client mt.Client, msg mt.Message) {
	log.Infof("MQTT默认消息处理器收到消息, topic=%s", msg.Topic())
}

func connectLostHandler(client mt.Client, err error) {
	log.Warnf("MQTT连接断开: %v", err)
}
