// @File app.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_dispatch_server

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/config"
	"git.utapp.cn/das-go/internal/das-dispatch-server/mqhandler/consumer"
	"git.utapp.cn/das-go/internal/das-dispatch-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-dispatch-server/options"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/database"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
	"time"
)

const commandDesc = `this is a server `

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	// 初始化默认配置
	opts := options.NewOptions()

	// 创建一个应用
	log.Info("开始创建应用...")
	application := app.NewApp("das-dispatch-server",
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

		// 初始化数据库
		log.Info("初始化数据库...")
		storeIns, err := database.GetRDSFactory(opts.DatabaseOptions)
		if err != nil {
			return err
		}
		store.SetClient(storeIns)

		// Redis客户端设置到store层（供Repository使用）
		if service.GetGlobalRedisClient() != nil {
			storeIns.SetRedisClient(service.GetGlobalRedisClient())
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

		// RocketMQ
		err = initRocketMQ(opts.RocketMQOptions)
		if err != nil {
			return err
		}

		// Redis
		err = initRedis(opts.RedisOptions)
		if err != nil {
			return err
		}

		// MQTT
		err = initMqtt(opts.MQTTOptions)

		cfg, err := config.CreateConfigFromOptions(opts)
		if err != nil {
			return err
		}

		// 设置模拟数据来源配置
		service.SetSimulationIsDB(opts.SimulationIsDB)
		// 设置是否仅启用储能配置
		service.SetOnlyStorageEnable(opts.OnlyStorageEnable)
		// 设置潮流计算服务地址
		service.SetCalcUrl(opts.CalcUrl)
		// 设置电压查询表达式
		service.SetQueryVoltageProp(opts.BalanceOptions.Line.QueryVoltageProp)
		// 设置电流查询表达式
		service.SetQueryElectricityProp(opts.BalanceOptions.Line.QueryElectricityProp)
		// 设置过载计算时间范围（分钟）
		service.SetCalcOverLoadedMinutes(opts.BalanceOptions.Line.CalcOverLoadedMinutes)
		// 设置是否自动发送遥控指令
		service.SetAutoSendYk(opts.BalanceOptions.Line.AutoSendYk)
		// 设置需要几个台区进行馈线平衡
		service.SetBalanceNodeNum(opts.BalanceOptions.Line.BalanceNodeNum)
		// 设置是否关闭储能标志
		service.SetToCloseStorageTag(opts.BalanceOptions.Line.ToCloseStorageTag)
		// 设置查询关闭储能管理器的时间范围（分钟）
		service.SetQueryToCloseStorageManagerMinutes(opts.BalanceOptions.Line.QueryToCloseStorageManagerMin)
		// 设置关闭储能的延迟时间（分钟）
		service.SetToCloseStorageAfterMinutes(opts.BalanceOptions.Line.ToCloseStorageAfterMinutes)

		return Run(cfg)
	}
}

func initRedis(opts *genericoptions.RedisOptions) error {
	if opts != nil && opts.Enable {
		log.Info("初始化Redis客户端...")
		redisIns, err := redis.GetClient(&redis.Option{
			Host:     opts.Host,
			Port:     opts.Port,
			Username: opts.Username,
			Password: opts.Password,
			Database: opts.Database,
		})
		if err != nil {
			return err
		}

		// 发送一个ping命令,测试是否通
		ctx, redCancel := context.WithTimeout(context.Background(), time.Second*10)
		defer redCancel()
		err = redisIns.Client.Ping(ctx).Err()
		if err != nil {
			return err
		}

		// 注入到service层，供NewService使用
		service.SetGlobalRedisClient(redisIns)
	}

	if !opts.Enable {
		log.Warn("Redis未设置启用")
	}
	return nil
}

func initRocketMQ(opts *rocketmqx.RocketMQOptions) error {
	// 初始化RocketMQ
	log.Info("初始化RocketMQ客户端...")
	rocketmqClientIns, err := rocketmqclient.GetClientIns(opts)
	if err != nil {
		return err
	}

	// 预先创建需要的主题
	log.Info("创建RocketMQ主题...")
	//log.Infof("rocketmq配置: %+v", opts)
	//err = rocketmqClientIns.BatchCreateTopic(context.Background(), rocketmqclient.TopicList, opts.NameSrvs, opts.Brokers)
	//if err != nil {
	//	return err
	//}

	// 注册所有消费者
	log.Info("注册rocketMQ消费者...")
	consumer.RegisterMQConsumers(context.Background(), rocketmqClientIns)

	// 启动所有消费者
	log.Info("启动rocketMQ消费者...")
	rocketmqClientIns.StartConsumers()

	return nil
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
