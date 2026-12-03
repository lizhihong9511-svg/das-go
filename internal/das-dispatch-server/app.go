// @File app.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_dispatch_server

import (
	"context"
	"embed"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/biztext"
	"git.utapp.cn/das-go/internal/das-dispatch-server/config"
	"git.utapp.cn/das-go/internal/das-dispatch-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-dispatch-server/natsconsumer"
	"git.utapp.cn/das-go/internal/das-dispatch-server/options"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/das-go/internal/pkg/messageconfig"
	"git.utapp.cn/das-go/internal/pkg/messages"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/app"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"
	"github.com/spf13/viper"
	"time"
)

const commandDesc = `this is a server `

//go:embed migrations
var migrationFS embed.FS

// NewApp 创建一个包含默认值的App对象
// 注意配置文件的名称跟 basename 相同
func NewApp(basename string) *app.App {
	messages.MustLoad()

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

		// 初始化数据库
		log.Info("初始化数据库...")
		storeIns, err := initializeSQLDatabase()
		if err != nil {
			return err
		}
		store.SetClient(storeIns)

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

		// NATS
		err = initNATS()
		if err != nil {
			return err
		}

		// Redis
		err = initRedis(opts.RedisOptions)
		if err != nil {
			return err
		}

		// Redis客户端注入store层（供Repository使用）
		// 必要性：必须放在 initRedis 之后，此前放在 initRedis 之前，此时全局客户端恒为 nil，
		// 导致 datastore.redisClient 一直为空，Repository 读取数采回执时报"redis客户端未初始化"
		if redisCli := service.GetGlobalRedisClient(); redisCli != nil {
			storeIns.SetRedisClient(redisCli)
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
		// 设置线路（馈线）是否自动发送遥控指令
		service.SetLineAutoSendYk(opts.BalanceOptions.Line.AutoSendYk)
		// 设置台区是否自动发送遥控指令（与线路开关独立）
		service.SetCourtsAutoSendYk(opts.BalanceOptions.Line.CourtsAutoSendYk)
		// 设置是否允许台区手动下发遥控指令（与自动下发开关独立）
		service.SetManualSendYk(opts.BalanceOptions.Line.ManualSendYk)
		// 启动时打印三个遥控开关的实际取值，避免配置层级/键名写错导致静默使用默认值
		log.Info(fmt.Sprintf("遥控下发开关: 线路(馈线)autoSendYk=%v, 台区courtsAutoSendYk=%v, 台区手动manualSendYk=%v",
			opts.BalanceOptions.Line.AutoSendYk, opts.BalanceOptions.Line.CourtsAutoSendYk, opts.BalanceOptions.Line.ManualSendYk))
		// 设置台区下发模式（SCU聚合下发 / DEVICE设备级下发）
		service.SetCourtsDispatchMode(opts.BalanceOptions.Line.CourtsDispatchMode)
		// 设置设备级下发属性名覆盖（云辅控确认设备本体属性名后按需配置）
		service.SetCourtsDeviceProps(opts.BalanceOptions.Line.CourtsDeviceProps)
		// 设置光伏限功率百分比控制属性名（云辅控确认点表后配置）
		service.SetCourtsPvPercentProp(opts.BalanceOptions.Line.CourtsPvPercentProp)
		// 设置光伏恢复限功率时下发的百分比（100 表示满出力）
		service.SetCourtsPvRestorePercent(float32(opts.BalanceOptions.Line.CourtsPvRestorePercent))
		// 设置光伏限功率最长保持分钟数（超时兜底恢复）
		service.SetCourtsPvLimitMaxMinutes(opts.BalanceOptions.Line.CourtsPvLimitMaxMinutes)
		// 设置油机是否参与调管（未配置时默认启用，已确认允许远程调功率）
		dieselEnabled := opts.BalanceOptions.Line.CourtsDieselEnabled == nil ||
			*opts.BalanceOptions.Line.CourtsDieselEnabled
		service.SetCourtsDieselEnabled(dieselEnabled)
		log.Info(fmt.Sprintf("台区油机调管开关: courtsDieselEnabled=%v", dieselEnabled))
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

func initNATS() error {
	_, err := message.InitAndRegisterNATSConsumer(natsconsumer.RegisterConsumers)
	if err != nil {
		return fmt.Errorf("初始化NATS消费者失败: %w", err)
	}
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
