// @File lifecycle.go
// @Description 定义服务配置结构、初始化方法、预启动方法
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_config_server

import (
	"context"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/config"
	"git.utapp.cn/das-go/internal/das-config-server/jobs"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/listener"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/das-go/internal/pkg/server/grpcserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown/shutdownmanagers/posixsignal"
)

type apiServer struct {
	gs           *shutdown.GracefulShutdown
	redisOptions *genericoptions.RedisOptions
	cfg          *config.Config
	//gRPCAPIServer    *grpcserver.GRPCAPIServer
	genericAPIServer *genericapiserver.GenericAPIServer
	manager          *jobs.Manager // 定时任务管理器
	cacheService     srv_interface.CacheService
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

	// 创建定时任务管理器
	manager := jobs.NewManager(svc, cfg.ScheduledTasks)
	cacheService := svc.CacheService()
	server := &apiServer{
		gs:  gs,
		cfg: cfg,
		//redisOptions:     cfg.RedisOptions,
		genericAPIServer: genericServer,
		//gRPCAPIServer:    grpcServer,
		manager:      manager, // 保存定时任务管理器
		cacheService: cacheService,
	}

	return server, nil
}

func (s *apiServer) PrepareRun() preparedAPIServer {
	log.Info("加载路由和中间件...")
	initRouter(s.genericAPIServer.Engine)

	// 启动时初始化基础配置缓存（厂站/馈线/台区等），
	// 否则告警等接口在 MQ 首次消费前做名称富化时缓存为空，导致字段返回空字符串
	log.Info("启动基础配置缓存同步...")
	if s.cacheService != nil {
		s.cacheService.Start()
	}

	// 初始化配置版本监听器
	initConfigVersionListener(s.cfg, s.cacheService)

	if s.manager != nil {
		log.Info("启动定时任务...")
		s.manager.Start()
	}

	// 注册关停回调
	s.gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
		if storageTask := history_task.DefaultStorageTask(); storageTask != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			_ = storageTask.Stop(ctx)
			cancel()
		}
		if s.manager != nil {
			log.Info("正在停止定时任务...")
			s.manager.Stop()
			log.Info("✓ 定时任务已停止")
		}
		if s.cacheService != nil {
			s.cacheService.Stop()
		}
		//// rocketmq生产者和消费者停止
		//rocketmqIns, _ := rocketmqclient.GetClientIns(nil)
		//rocketmqIns.Shutdown()

		//s.gRPCAPIServer.Close()
		s.genericAPIServer.Close()
		_ = historystore.CloseDefault(context.Background())
		datasource.GetDataSourceManager().CloseAll()

		return nil
	}))

	return preparedAPIServer{s}
}

// initConfigVersionListener 初始化配置版本监听器
func initConfigVersionListener(cfg *config.Config, cacheService srv_interface.CacheService) {
	log.Info("初始化配置版本监听器...")

	// 获取服务实例
	srv := service.NewService()

	// 启动时初始化StorageTask（受总开关和子开关双重控制）
	var storageTask *history_task.StorageTask
	if cfg.ScheduledTasks.Enabled && cfg.ScheduledTasks.StorageTask.Enabled {
		storageCfg := cfg.ScheduledTasks.StorageTask
		storageTask = listener.InitStorageTaskOnStartup(srv, storageCfg.DatasourceName, storageCfg.RedisName, storageCfg.Enabled)
	} else {
		log.Info("定时任务总开关或 StorageTask 开关已关闭，跳过 StorageTask 初始化")
	}

	// 启动负荷计算任务（台区微网共用）
	if cfg.ScheduledTasks.Enabled && cfg.ScheduledTasks.LoadCalcTask.Enabled {
		// 将单个配置转换为数组传给初始化器
		loadCalcTasks := []options.LoadCalcTaskConfig{cfg.ScheduledTasks.LoadCalcTask}
		listener.InitLoadCalcTasksOnStartup(srv, storageTask, loadCalcTasks)
	} else {
		log.Info("定时任务总开关已关闭或负荷计算任务未启用，跳过初始化")
	}

	// 创建配置版本监听器（始终初始化）
	configVersionService := srv.ConfigVersionDb0Service()
	configVersionListener := listener.NewConfigVersionListener(
		configVersionService,
		cacheService,
		storageTask, // 传入storageTask用于配置变化时重启
	)

	// 订阅配置版本变化事件
	// 将监听器的ConfigListener方法注册为事件处理器
	configVersionService.Subscribe(configVersionListener.ConfigListener)

	// 初始化监听器（设置关注的表名列表和cron表达式）
	configVersionListener.Init()

	log.Info("配置版本监听器初始化完成")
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
	genericConfig = genericapiserver.NewConfig()
	if lastErr = cfg.GenericServerRunOptions.ApplyTo(genericConfig); lastErr != nil {
		return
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
