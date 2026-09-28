// @File app.go
// @Description
// @Author  liuweihao
// @Create  2026/09/23

package das_basic_server

import (
	"git.utapp.cn/das-go/internal/das-basic-server/config"
	"git.utapp.cn/das-go/internal/das-basic-server/mqhandler"
	"git.utapp.cn/das-go/internal/das-basic-server/options"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
)

const commandDesc = `this is a server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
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
