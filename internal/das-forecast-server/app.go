// @File app.go
// @Description 定义创建服务所需要的方法
// @Author  wuhanqin

// Package das_forecast_server 定义创建服务所需要的方法
package das_forecast_server

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-forecast-server/config"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/database"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/task"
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

		// 把 Excel 上传路径注入 options 全局持有者，供 forecast_model_service.ImportExcel 使用。
		options.SetExcelUploadPath(opts.ForecastExcelUploadPath)
		log.Infof("Excel 上传根目录: %s", options.GetExcelUploadPath())

		// 把训练服务 URL 表注入 options 全局持有者，供 TrainingClient 按 (model_type, algorithm_type) 路由。
		options.SetTrainURLs(opts.ForecastTrainURLs)
		log.Infof("训练服务 URL 表初始化完成，已配置路由数: %d", len(opts.ForecastTrainURLs))

		// 启动预测准确率定时任务（每日 23:50:00）。
		// 任务自管后台 goroutine，服务退出时由 OS 终止。
		accuracyTask := task.NewAccuracyTask(service.NewService().ForecastAccuracyService(), &task.AccuracyTaskOptions{
			Enable: true,
			Cron:   "0 50 23 * * *",
		})
		accuracyTask.Start()

		// 启动气象定时任务（每日 23:45:00）。
		// 注意：regions 为空时任务直接跳过（不打日志、不落库），
		// 业务方在配置文件中维护 region 列表后即可生效。
		weatherTask := task.NewWeatherTask(service.NewService().WeatherDataService(), &task.WeatherTaskOptions{
			Enable: true,
			Cron:   "0 45 23 * * *",
			// Regions 暂时为空；实际部署时由 viper 配置文件注入。
			Regions: nil,
		})
		weatherTask.Start()

		// 启动预测定时任务（每日 23:55:00）。
		// 行为：遍历 t_base_forecast_model 中 status='Apply' 的 Mrid，
		// 取过去 7 天历史 + 当前温度，调预测接口得到未来 1 天 96 点并落库。
		// 当 PredictionBaseURL 未配置时，PredictionClient 自动走 Mock 占位分支，
		// 保证定时任务不挂（用于联调 / 演示）。
		// PredictionBaseURL 当前从 options.PredictionBaseURL 读取；若未注入则为空串走 Mock。
		predictionClient := httpclient.NewPredictionClient(opts.PredictionBaseURL)
		svcForPrediction := service.NewService()
		predictionTask := task.NewPredictionTask(
			svcForPrediction.ForecastDataService(),
			svcForPrediction.WeatherDataService(),
			svcForPrediction.ForecastModelService(),
			predictionClient,
			&task.PredictionTaskOptions{
				Enable:   true,
				Cron:     "0 55 23 * * *",
				Lookback: 7,
			},
		)
		predictionTask.Start()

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
