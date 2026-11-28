// @File app.go
// @Description 定义创建服务所需要的方法
// @Author  wuhanqin

// Package das_forecast_server 定义创建服务所需要的方法
package das_forecast_server

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-forecast-server/biztext"
	"git.utapp.cn/das-go/internal/das-forecast-server/config"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/database"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/task"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/messageconfig"
	"git.utapp.cn/das-go/internal/pkg/messages"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
	"github.com/spf13/viper"
)

const commandDesc = `this is das-forecast-server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	messages.MustLoad()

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

		if err := biztext.Register(); err != nil {
			return err
		}
		if _, err := messageconfig.Initialize(viper.GetViper()); err != nil {
			return err
		}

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

		// 训练结果订阅注入：必须放在 initMqtt 之前！
		// 原因：initMqtt 内部 GetClientIns → Connect() 成功会立即（异步）触发 ConnectHandler，
		//   ConnectHandler 里 RegistrySubscribers 依赖 trainResultHandler 已注入；
		//   若放在 initMqtt 之后，首次连接时 handler 尚为 nil → 订阅被跳过，
		//   而 OnConnect 仅在断线重连时再次触发 → 订阅永远建立不起来，消息收不到。
		//   service 依赖的 DB Factory 在上方 datasource 初始化时已就绪，提前调用安全。
		mqtthandler.SetTrainResultHandler(opts.TrainResultTopic, service.NewService())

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

		// 把训练 / 预测 URL 表注入 options 全局持有者。
		//   - TrainingClient  通过 options.GetTrainURLs() → NewDefaultTrainingClient() 读取；
		//   - PredictionClient 通过 options.GetPredictURLs() → NewDefaultPredictionClient() 读取。
		// 两份 URL 表是 options 包内唯一的运行期持有者，httpclient 包不再持全局状态。
		options.SetTrainURLs(opts.ForecastTrainURLs)
		options.SetPredictURLs(opts.ForecastPredictURLs)
		log.Infof("训练服务 URL 表初始化完成，已配置路由数: %d", len(opts.ForecastTrainURLs))
		log.Infof("预测服务 URL 表初始化完成，已配置路由数: %d", len(opts.ForecastPredictURLs))

		// 启动预测准确率定时任务（每日 00:20:00，排在 00:05 历史补数任务之后）。
		// 统计昨日预测准确率，昨日真实数据查本地历史实时库（history_real_data_YYYYMM）。
		// 任务自管后台 goroutine，服务退出时由 OS 终止。
		accuracyTask := task.NewAccuracyTask(service.NewService().ForecastAccuracyService(), &task.AccuracyTaskOptions{
			Enable: true,
			Cron:   "0 20 0 * * *",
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

		// 启动预测定时任务（默认每日 00:30:00，排在 00:05 历史补数任务之后）。
		// 行为：遍历 t_base_forecast_model 中 status='Apply' 的 Mrid，
		// 取过去 7 天历史（直接查本地历史实时库 history_real_data_YYYYMM，不走上游 HTTP）
		// + 当前温度，调预测接口得到未来 1 天 96 点并落库。
		// URL 路由：PredictionClient.Forecast 按 (model_type, algorithm_type) 查自身 urls 字段，
		// 命中则调真实上游，未命中 / 上游失败则走 Mock（保证定时任务不挂、便于联调 / 演示）。
		// 与 TrainingClient 完全对齐：构造函数接收 urls 注入到结构体，URL 表由
		// NewDefaultPredictionClient() 内部从 options.GetPredictURLs() 读取。
		//
		// 配置：传 nil 让 NewPredictionTask 自动从 viper 读取 prediction_task.*
		// （enabled / cron / lookback）。需要关闭或调整定时任务时改
		// configs/das-forecast-server.yaml 或设置 PREDICTION_TASK_ENABLED 环境变量即可，
		// 无需修改 / 重新编译 Go 代码。
		predictionClient := httpclient.NewDefaultPredictionClient()
		svcForPrediction := service.NewService()
		predictionTask := task.NewPredictionTask(
			svcForPrediction.ForecastDataService(),
			svcForPrediction.WeatherDataService(),
			svcForPrediction.ForecastModelService(),
			svcForPrediction.HistoryRealDataService(),
			predictionClient,
			nil, // 由 NewPredictionTask 自动从 prediction_task.* viper 配置读取
		)
		predictionTask.Start()

		// 启动未来 7 日预测定时任务（默认每日 00:15:00）。
		// 行为：遍历 t_base_forecast_model 中 status='Apply' 的 Mrid，取过去 7 天历史
		//（672 点）+ 未来 7 天预测气象（96×7=672 点），调预测接口得到未来 7 天（672 点）
		// 并落库到 forecast_data_YYYYMM。显式传 start_time = 历史窗口右界（= 末点 +15min）。
		// URL 路由：与 prediction_task 共用同一张 URL 表（forecast_predict_urls 节点），
		// key = "{model_type}:{algorithm_type}"，例如 Photovoltaic:Transform:fixedNd。
		// 与 prediction_task 的差异：严格模式，不做 Mock 降级 —— 7 天批量数据一旦 Mock
		// 兜底会把整批 672 点脏数据写进库，代价远大于单天失败。
		//
		// 配置：传 nil 让 NewPredict7dTask 自动从 viper 读取 predict7d_task.*
		// （enabled / cron / lookback / days），可通过 PREDICT7D_TASK_ENABLED 等环境变量覆盖。
		svcForPredict7d := service.NewService()
		predict7dTask := task.NewPredict7dTask(
			svcForPredict7d.ForecastDataService(),
			svcForPredict7d.WeatherDataService(),
			svcForPredict7d.ForecastModelService(),
			svcForPredict7d.HistoryRealDataService(),
			predictionClient, // 复用同一 PredictionClient 实例（URL 表共享）
			nil,              // 由 NewPredict7dTask 自动从 predict7d_task.* viper 配置读取
		)
		predict7dTask.Start()

		// 启动历史实时数据补数定时任务（每日 00:05:00）。
		// 行为：遍历 t_base_forecast_model 中 status='Apply' 的模型，
		//   - 负荷（Load）        → yfk-common-dataquery /monitor/radioArea/getHistroyUserList；
		//   - 光伏（Photovoltaic）→ /common/dataquery/history/listHisYcByCondition（采集点 = mrid+"TotW"）；
		// 按该 mrid 是否已有历史数据决定回看窗口：首次回补过去 7 天，非首次只补过去 1 天。
		// 落库到 history_real_data_YYYYMM（按月分表，(mrid, record_time) UPSERT 幂等）。
		svcForHistoryReal := service.NewService()
		historyRealDataTask := task.NewHistoryRealDataTask(
			svcForHistoryReal.ForecastDataService(),
			svcForHistoryReal.HistoryRealDataService(),
			httpclient.NewYfkDataQueryClient(),
			&task.HistoryRealDataTaskOptions{Enable: true},
		)
		historyRealDataTask.Start()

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
