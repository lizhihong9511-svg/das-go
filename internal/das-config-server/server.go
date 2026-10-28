// @File lifecycle.go
// @Description 定义服务配置结构、初始化方法、预启动方法
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_config_server

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/config"
	controlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/jobs"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/listener"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/das-go/internal/pkg/server/grpcserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown/shutdownmanagers/posixsignal"
	"github.com/spf13/viper"
)

type apiServer struct {
	gs           *shutdown.GracefulShutdown
	redisOptions *genericoptions.RedisOptions
	cfg          *config.Config
	//gRPCAPIServer    *grpcserver.GRPCAPIServer
	genericAPIServer *genericapiserver.GenericAPIServer
	manager          *jobs.Manager
	service          srv_interface.Service
	storageTask      *history_task.StorageTask
	configVersionSvc srv_interface.ConfigVersionDb0Service
	cacheService     srv_interface.CacheService
	translations     *i18n.Foundation
}

type preparedAPIServer struct {
	*apiServer
}

// server各参数初始化
func createAPIServer(cfg *config.Config) (*apiServer, error) {
	gs := shutdown.New()
	gs.AddShutdownManager(posixsignal.NewPosixSignalManager())

	log.Info("构造应用配置...")
	genericConfig, err := buildGenericConfig(cfg)
	if err != nil {
		return nil, err
	}
	//grpcConfig, err := buildGRPCConfig(cfg)
	//if err != nil {
	//	return nil, err
	//}

	// 完善配置,初始化服务
	genericServer, err := genericConfig.Complete().New()
	if err != nil {
		return nil, err
	}
	//// 完善配置,初始化grpc服务
	//grpcServer, err := grpcConfig.Complete().New()
	//if err != nil {
	//	return nil, err
	//}

	//// 注册对外提供的grpc服务接口
	//GRPCRegister(grpcServer.Server)

	// 创建业务 Service (内部自动初始化依赖)
	svc := service.NewService()
	var storageTask *history_task.StorageTask
	if cfg.ScheduledTasks.Enabled && cfg.ScheduledTasks.StorageTask.Enabled {
		storageTask, err = listener.InitStorageTaskOnStartup(svc, &cfg.ScheduledTasks.StorageTask)
		if err != nil {
			return nil, fmt.Errorf("初始化历史存储定时任务失败: %w", err)
		}
	} else {
		log.Info("定时任务总开关或 StorageTask 开关已关闭，跳过 StorageTask 初始化")
	}

	// 启动负荷计算任务（台区、微网共用），计算结果复用同一个 StorageTask 写入历史库。
	if cfg.ScheduledTasks.Enabled && cfg.ScheduledTasks.LoadCalcTask.Enabled {
		if storageTask == nil {
			log.Warn("StorageTask 未初始化，跳过负荷计算任务，避免历史数据无法入库")
		} else {
			loadCalcTasks := []options.LoadCalcTaskConfig{cfg.ScheduledTasks.LoadCalcTask}
			listener.InitLoadCalcTasksOnStartup(svc, storageTask, loadCalcTasks)
		}
	} else {
		log.Info("定时任务总开关已关闭或负荷计算任务未启用，跳过初始化")
	}

	// 创建定时任务管理器
	manager := jobs.NewManager(svc, cfg.ScheduledTasks, jobs.RuntimeDependencies{StorageTask: storageTask})
	cacheService := svc.CacheService()
	server := &apiServer{
		gs:  gs,
		cfg: cfg,
		//redisOptions:     cfg.RedisOptions,
		genericAPIServer: genericServer,
		//gRPCAPIServer:    grpcServer,
		manager:      manager, // 保存定时任务管理器
		service:      svc,
		storageTask:  storageTask,
		cacheService: cacheService,
	}

	return server, nil
}

func (s *apiServer) PrepareRun() preparedAPIServer {
	log.Info("加载路由和中间件...")
	initRouter(s.genericAPIServer.Engine, s.translations)
	s.translations.Start()

	// 启动时初始化基础配置缓存（厂站/馈线/台区等），
	// 否则告警等接口在 MQ 首次消费前做名称富化时缓存为空，导致字段返回空字符串
	log.Info("启动基础配置缓存同步...")
	if s.cacheService != nil {
		s.cacheService.Start()
	}

	// 初始化配置版本监听器
	s.configVersionSvc = initConfigVersionListener(s.service, s.cacheService, s.storageTask)

	if s.manager != nil {
		log.Info("启动定时任务...")
		s.manager.Start()
	}

	// 注册关停回调
	s.gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
		//// rocketmq生产者和消费者停止
		//rocketmqIns, _ := rocketmqclient.GetClientIns(nil)
		//rocketmqIns.Shutdown()

		//s.gRPCAPIServer.Close()
		s.genericAPIServer.Close()

		if s.manager != nil {
			log.Info("正在停止定时任务...")
			s.manager.Stop()
			log.Info("✓ 定时任务已停止")
		}
		if s.configVersionSvc != nil {
			s.configVersionSvc.Stop()
		}
		if s.storageTask != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
			defer cancel()
			if err := s.storageTask.Stop(ctx); err != nil {
				log.Errorf("停止存储任务失败: %v", err)
			}
		}
		if s.cacheService != nil {
			s.cacheService.Stop()
		}
		if autoBalanceSvc, err := s.service.AutoBalanceService(); err == nil {
			log.Info("正在停止自平衡服务...")
			autoBalanceSvc.Shutdown()
			log.Info("✓ 自平衡服务已停止")
		}
		// 关闭遥控业务服务：停止 TaskSubmitter 的周期检查 goroutine 以及 worker 队列
		// 周期检查 goroutine 缺停止信号 + Close 无人调用
		if ctrlSvc := controlService.GetControlService(); ctrlSvc != nil {
			log.Info("正在停止遥控业务服务...")
			ctrlSvc.Close()
			log.Info("✓ 遥控业务服务已停止")
		}
		s.translations.Close()
		datasource.GetDataSourceManager().CloseAll()

		return nil
	}))

	return preparedAPIServer{s}
}

// initConfigVersionListener 初始化配置版本监听器
func initConfigVersionListener(
	srv srv_interface.Service,
	cacheService srv_interface.CacheService,
	storageTask *history_task.StorageTask,
) srv_interface.ConfigVersionDb0Service {
	log.Info("初始化配置版本监听器...")
	configVersionSvc := srv.ConfigVersionDb0Service()

	// 创建配置版本监听器（始终初始化）
	configVersionListener := listener.NewConfigVersionListener(
		configVersionSvc,
		cacheService,
		storageTask, // 传入storageTask用于配置变化时重启
	)

	// 订阅配置版本变化事件
	// 将监听器的ConfigListener方法注册为事件处理器
	configVersionSvc.Subscribe(configVersionListener.ConfigListener)

	// 初始化监听器（设置关注的表名列表和cron表达式）
	configVersionListener.Init()

	log.Info("配置版本监听器初始化完成")
	return configVersionSvc
}

func (s preparedAPIServer) Run() error {
	//log.Info("启动GRPC服务...")
	//go s.gRPCAPIServer.Run()

	// 启动优雅关停管理器
	if err := s.gs.Start(); err != nil {
		log.Fatalf("start shutdown manager failed: %s", err.Error())
	}

	// 阻塞， 直到服务发生错误或终止，返回
	log.Info("启动http服务...")
	return s.genericAPIServer.Run()
}

func buildGenericConfig(cfg *config.Config) (genericConfig *genericapiserver.Config, lastErr error) {
	return buildGenericConfigWithViper(cfg, viper.GetViper())
}

func buildGenericConfigWithViper(cfg *config.Config, configuration *viper.Viper) (genericConfig *genericapiserver.Config, lastErr error) {
	genericConfig = genericapiserver.NewConfig()
	if lastErr = cfg.GenericServerRunOptions.ApplyTo(genericConfig); lastErr != nil {
		return
	}
	// Prepare the HTTP write budget before enabling the model at runtime. A URL
	// reserves that capability even when model.enabled initially remains false.
	synchronousTranslation := configuration.GetBool("i18n.enabled") &&
		(configuration.GetBool("i18n.display.enabled") || configuration.GetBool("i18n.internal.enabled")) &&
		(configuration.GetBool("i18n.model.enabled") || strings.TrimSpace(configuration.GetString("i18n.model.url")) != "")
	if synchronousTranslation {
		const requiredWriteTimeout = 60 * time.Second
		if !configuration.IsSet("server.write-timeout") && cfg.GenericServerRunOptions.WriteTimeout == 0 {
			genericConfig.WriteTimeout = requiredWriteTimeout
		}
		if genericConfig.WriteTimeout < requiredWriteTimeout {
			lastErr = fmt.Errorf("server.write-timeout must be at least 60s when synchronous translation is configured")
			return
		}
	}

	if lastErr = cfg.FeatureOptions.ApplyTo(genericConfig); lastErr != nil {
		return
	}

	//if lastErr = cfg.SecureServing.ApplyTo(genericConfig); lastErr != nil {
	//	return
	//}

	if lastErr = cfg.InsecureServing.ApplyTo(genericConfig); lastErr != nil {
		return
	}

	return
}

// nolint: unparam
func buildGRPCConfig(cfg *config.Config) (*grpcserver.GRPCConfig, error) {
	return &grpcserver.GRPCConfig{
		Name:       cfg.GenericServerRunOptions.Name,
		Addr:       fmt.Sprintf("%s:%d", cfg.GRPCOptions.BindAddress, cfg.GRPCOptions.BindPort),
		MaxMsgSize: cfg.GRPCOptions.MaxMsgSize,
		//ServerCert:   cfg.SecureServing.ServerCert,
		MysqlOptions: cfg.DatabaseOptions,
		// etcdOptions:      cfg.EtcdOptions,
	}, nil
}
