// @File app.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

// Package das_config_server 定义创建服务所需要的方法
package das_config_server

import (
	"context"
	"embed"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/biztext"
	"git.utapp.cn/das-go/internal/das-config-server/config"
	"git.utapp.cn/das-go/internal/das-config-server/errcode"
	goControlMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	goControlRedis "git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	goControlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/consumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-config-server/natsmqhandler"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"git.utapp.cn/das-go/internal/das-config-server/store/database_acq"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/das-go/internal/pkg/messageconfig"
	"git.utapp.cn/das-go/internal/pkg/messages"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
	"github.com/spf13/viper"
)

const commandDesc = `this is a server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	messages.MustLoad()
	errcode.MustLoad()

	// 初始化默认配置
	opts := options.NewOptions()

	// 创建一个应用
	log.Info("开始创建应用...")
	application := app.NewApp("das-config-server",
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
		i18n.BindEnvironment(viper.GetViper())
		// 初始化日志
		log.Info("初始化日志...")
		log.Init(opts.Log)
		defer log.Flush()
		// Validate the synchronous response budget before opening databases or
		// starting consumers. This builds configuration only, never an HTTP server.
		cfg, err := config.CreateConfigFromOptions(opts)
		if err != nil {
			return err
		}
		if _, err := buildGenericConfig(cfg); err != nil {
			return err
		}
		if err := biztext.Register(); err != nil {
			return err
		}
		if _, err := messageconfig.Initialize(viper.GetViper()); err != nil {
			return err
		}

		// 初始化数据源
		log.Info("初始化多数据源...")
		if err := datasource.GetDataSourceManager().InitFromViper(); err != nil {
			return err
		}

		if err := runMigration(); err != nil {
			return err
		}

		// Prepare only i18n tables before consumers and other background work.
		translationFoundation, err := i18n.PrepareFoundationFromConfig()
		if err != nil {
			return err
		}
		defer translationFoundation.Close()

		if opts.HistoryStorage == nil {
			opts.HistoryStorage = &options.HistoryStorageConfig{}
			opts.HistoryStorage.FillDefaults()
		}
		if opts.ScheduledTasks != nil && opts.ScheduledTasks.StorageTask.DatasourceName != "" &&
			opts.ScheduledTasks.StorageTask.DatasourceName != opts.HistoryStorage.DatasourceName {
			return fmt.Errorf("storage-task.datasource-name=%s 与 history-storage.datasource-name=%s 不一致",
				opts.ScheduledTasks.StorageTask.DatasourceName, opts.HistoryStorage.DatasourceName)
		}
		historyStore, err := historystore.NewFromConfig(opts.HistoryStorage)
		if err != nil {
			return fmt.Errorf("初始化历史存储失败: %w", err)
		}
		historystore.SetDefault(historyStore)
		defer historystore.CloseDefault(context.Background())
		// 初始化redis数据源
		if err := datasource.GetRedisManager().InitFromViper(); err != nil {
			return err
		}

		// 初始化链路追踪
		log.Info("初始化链路追踪...")
		err = sky.New(&sky.Options{
			EnableType: opts.SkywalkingOptions.EnableType,
			Addr:       opts.SkywalkingOptions.Addr,
			ServerName: basename,
		})
		if err != nil {
			return err
		}

		// 业务消费链消息中间件(NATS / RocketMQ 互斥)
		// F10 修复:用配置开关表达 MQ 类型(mq.type),避免 RocketMQ 消费链"代码保留
		// 但实际停用"造成的认知偏差。切换 mq.type 即可在两种消费链之间切换。
		switch opts.MQType {
		case options.MQTypeRocketMQ:
			log.Info("业务消费链: RocketMQ (mq.type=rocketmq)")
			if err := initRocketMQ(opts.RocketMQOptions); err != nil {
				return err
			}
		case options.MQTypeNATS:
			fallthrough // 默认走 NATS
		default:
			if opts.MQType != options.MQTypeNATS {
				log.Warnf("未识别的 mq.type=%q,回退到默认 nats", opts.MQType)
			}
			log.Info("业务消费链: NATS (mq.type=nats)")
			if err := initNATS(); err != nil {
				return err
			}
		}
		// MQTT（内部会初始化 ControlService，供 RegistrySubscribers 中的服务使用）
		defer stopMqtt()
		err = initMqtt(opts.MQTTOptions)
		if err != nil {
			return err
		}

		return Run(cfg, translationFoundation)
	}
}

func initRocketMQ(opts *rocketmqx.RocketMQOptions) error {
	// 初始化RocketMQ
	log.Info("初始化RocketMQ客户端...")
	rocketmqClientIns, err := rocketmqclient.GetClientIns(opts)
	if err != nil {
		return fmt.Errorf("初始化RocketMQ客户端失败: %w", err)
	}

	// 预先创建需要的主题
	log.Info("创建RocketMQ主题...")
	log.Infof("RocketMQ配置: NameSrvs=%v, ConsumerGroupPrefix=%s", opts.NameSrvs, opts.ConsumerGroupPrefix)

	// 尝试自动创建Topic(如果RocketMQ服务器允许自动创建)
	if len(opts.NameSrvs) > 0 {
		err = rocketmqClientIns.BatchCreateTopic(context.Background(), rocketmqclient.TopicList, opts.NameSrvs, opts.Brokers)
		if err != nil {
			log.Warnf("自动创建Topic失败(可能需要手动在RocketMQ控制台创建): %v", err)
			log.Warnf("请确保以下Topic已在RocketMQ中创建: %v", rocketmqclient.TopicList)
			log.Warnf("或者在RocketMQ配置中开启autoCreateTopicEnable=true")
			// 不阻塞启动，Topic可能已手动创建
		} else {
			log.Infof("RocketMQ主题创建成功: %v", rocketmqclient.TopicList)
		}
	} else {
		log.Warn("RocketMQ NameSrvs未配置，跳过Topic创建")
	}

	// 注册所有消费者
	log.Info("注册rocketMQ消费者...")
	consumer.RegisterMQConsumers(context.Background(), rocketmqClientIns, service.NewService())

	// 启动所有消费者
	log.Info("启动rocketMQ消费者...")
	rocketmqClientIns.StartConsumers()

	log.Info("RocketMQ初始化完成")
	return nil
}

func initMqtt(opts *genericoptions.MQTTOptions) error {
	log.Info("启动MQTT...")
	if opts == nil || opts.Url == "" {
		log.Warn("MQTT未配置完整，将不启用")
		return nil
	}

	ins, err := mqttclient.GetClientIns(opts, mqtthandler.DefaultMessageHandler, mqtthandler.ConnectHandler, mqtthandler.ConnectLostHandler)
	if err != nil {
		return fmt.Errorf("获取MQTT客户端实例失败: %w", err)
	}

	if ins == nil {
		return fmt.Errorf("MQTT客户端实例为空")
	}

	// 初始化 ControlService 单例（必须在 RegistrySubscribers 之前，因为 subscribe 中会创建 AutoBalanceService 等依赖 ControlService 的服务）
	if err := initControlService(); err != nil {
		return err
	}

	// 首次订阅成功后再启用重连订阅，避免 OnConnect 抢在 ControlService 初始化前执行。
	err = mqtthandler.StartSubscriptions(context.Background(), ins)
	if err != nil {
		return err
	}

	// 启动 MQTT 连接健康监控：周期巡检连接状态，断线超阈值打印告警日志，
	// 并为 /health/mqtt 端点提供连接状态数据
	mqtthandler.StartHealthMonitor(ins.Client)

	log.Info("MQTT客户端初始化完成")

	return nil
}

var mqttStopOnce sync.Once

func stopMqtt() {
	mqttStopOnce.Do(func() {
		// 先停止健康监控巡检，避免关停过程中继续打连接告警日志
		mqtthandler.StopHealthMonitor()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mqtthandler.StopSubscriptions(ctx); err != nil {
			log.Errorf("停止MQTT订阅重试失败: %v", err)
		}
		// Disconnect also stops Paho's reconnect loop when the broker is offline.
		if mqttclient.Cli.Client != nil {
			mqttclient.Cli.Client.Disconnect(1000)
		}
	})
}

//go:embed migrations
var migrationFS embed.FS

func runMigration() error {
	// 数据库表迁移
	configDb, err := database.GetRDSFactory()
	if err != nil {
		return fmt.Errorf("获取配置库 RDS Factory 失败(迁移将中止): %w", err)
	}
	if configDb == nil {
		return fmt.Errorf("获取配置库 RDS Factory 失败: 返回 nil")
	}
	acqDb, err := database_acq.GetRDSFactory()
	if err != nil {
		return fmt.Errorf("获取 acq 库 RDS Factory 失败(迁移将中止): %w", err)
	}
	if acqDb == nil {
		return fmt.Errorf("获取 acq 库 RDS Factory 失败: 返回 nil")
	}
	seedGuard, configSQL, err := loadSQLSeeds("config")
	if err != nil {
		return err
	}
	acqSeeds, acqSQL, err := loadSQLSeeds("acq")
	if err != nil {
		return err
	}
	if err = seedGuard.Prepare(configDb.GetGORMDB(), configSQL, database.MigrationModelsFor(configDb.GetGORMDB())); err != nil {
		return err
	}
	defer seedGuard.Close()
	if err = acqSeeds.Prepare(acqDb.GetGORMDB(), acqSQL, database_acq.MigrationModels()); err != nil {
		return err
	}
	defer acqSeeds.Close()
	if err = configDb.AutoMigrate(); err != nil {
		return err
	}
	if err := acqDb.AutoMigrate(); err != nil {
		return err
	}
	// 执行sql迁移
	if err := datasource.RunMigrationsWithFS(migrationFS, "migrations", append(seedGuard.Options(), acqSeeds.Options()...)...); err != nil {
		return err
	}
	if err := seedGuard.Verify(configDb.GetGORMDB()); err != nil {
		return err
	}
	return acqSeeds.Verify(acqDb.GetGORMDB())
}

// initControlService 初始化 ControlService 单例
// 在 MQTT 和 Redis 初始化完成后调用，供各控制器直接使用
// 失败时返回具体错误原因，由调用方决定是否中止启动，避免静默失败导致后续路由注册阶段 panic
func initControlService() error {
	redisClient, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		return fmt.Errorf("初始化 ControlService 失败: 获取 Redis 客户端(DB0)失败: %w", err)
	}
	goControlRedis := goControlRedis.NewClient(redisClient.Client)

	mqttPublisher := mqtthandler.GetPublisher()
	if mqttPublisher == nil || mqttPublisher.GetClient() == nil {
		return fmt.Errorf("初始化 ControlService 失败: MQTT Publisher 未就绪（请检查 MQTT 配置是否完整、broker 是否连接成功）")
	}
	mqttClient := goControlMqtt.NewClientWithExisting(mqttPublisher.GetClient())

	if err := goControlService.InitControlService(mqttClient, goControlRedis); err != nil {
		return fmt.Errorf("初始化 ControlService 失败: %w", err)
	}
	log.Info("ControlService 单例初始化完成")
	return nil
}
func initNATS() error {
	_, err := message.InitAndRegisterNATSConsumer(natsmqhandler.RegisterConsumers(service.NewService()))

	if err != nil {
		return fmt.Errorf("初始化NATS消费者失败: %w", err)
	}
	return nil
}
