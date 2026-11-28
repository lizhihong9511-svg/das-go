// @File app.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_fault_server

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-fault-server/biztext"
	"git.utapp.cn/das-go/internal/pkg/messageconfig"
	"git.utapp.cn/das-go/internal/pkg/messages"

	"git.utapp.cn/das-go/internal/das-fault-server/config"
	"git.utapp.cn/das-go/internal/das-fault-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-fault-server/natsconsumer"
	"git.utapp.cn/das-go/internal/das-fault-server/options"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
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
	application := app.NewApp("das-fault-server",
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
		//storeIns, err := database.GetRDSFactory(opts.DatabaseOptions)
		//if err != nil {
		//	return err
		//}
		//store.SetClient(storeIns)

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

		// MQTT（注入订阅主题配置后初始化，OnConnect 重连回调也会用到）
		mqtthandler.SetMQTTOptions(opts.MQTTOptions)
		if err := initMqtt(opts.MQTTOptions); err != nil {
			return err
		}
		// NATS
		err = initNATS()

		cfg, err := config.CreateConfigFromOptions(opts)
		if err != nil {
			return err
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

	ins, err := mqttclient.GetClientIns(opts, mqtthandler.DefaultMessageHandler, mqtthandler.ConnectHandler, mqtthandler.ConnectLostHandler)
	if err != nil {
		return fmt.Errorf("获取MQTT客户端实例失败: %w", err)
	}

	if ins == nil {
		return fmt.Errorf("MQTT客户端实例为空")
	}

	// 订阅主题
	err = mqtthandler.RegistrySubscribers(context.Background(), ins)
	if err != nil {
		return err
	}

	log.Info("MQTT客户端初始化完成")

	return nil
}
func initNATS() error {
	_, err := message.InitAndRegisterNATSConsumer(natsconsumer.RegisterConsumers)
	if err != nil {
		return fmt.Errorf("初始化NATS消费者失败: %w", err)
	}
	return nil
}
