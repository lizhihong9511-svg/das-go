// @File app.go
// @Description 定义创建服务所需要的方法
// @Author  wuhanqin

// Package das_forecast_server 定义创建服务所需要的方法
package das_forecast_server

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-forecast-server/config"
	"git.utapp.cn/das-go/internal/das-forecast-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/database"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
)

const commandDesc = `this is das-forecast-server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	// 初始化默认配置
	opts := options.NewOptions()

	// 创建一个应用
	log.Info("开始创建应用...")
	application := app.NewApp("das-forecast-server",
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

		// 初始化多数据源（forecast 数据源）
		log.Info("初始化多数据源...")
		if err := datasource.GetDataSourceManager().InitFromViper(); err != nil {
			return err
		}

		// 数据库表迁移
		log.Info("执行数据库表迁移...")
		if err := runMigration(); err != nil {
			return err
		}

		// 初始化 redis 数据源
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

		// MQTT（必须放在 Redis 之后，因为部分消息处理可能依赖 Redis 客户端）
		if err := initMqtt(opts.MQTTOptions); err != nil {
			return err
		}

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
		log.Warn("MQTT未配置完整，将不启用")
		return nil
	}

	ins, err := mqttclient.GetClientIns(opts,
		mqtthandler.DefaultMessageHandler,
		mqtthandler.ConnectHandler,
		mqtthandler.ConnectLostHandler,
	)
	if err != nil {
		return fmt.Errorf("获取MQTT客户端实例失败: %w", err)
	}

	if ins == nil {
		return fmt.Errorf("MQTT客户端实例为空")
	}

	log.Info("MQTT客户端初始化完成")
	return nil
}

func runMigration() error {
	// forecast 库表迁移
	forecastDb, err := database.GetRDSFactory()
	if err != nil {
		return fmt.Errorf("获取 forecast 库 RDS Factory 失败(迁移将中止): %w", err)
	}
	if forecastDb == nil {
		return fmt.Errorf("获取 forecast 库 RDS Factory 失败: 返回 nil")
	}
	if err := forecastDb.AutoMigrate(); err != nil {
		return err
	}
	return nil
}
