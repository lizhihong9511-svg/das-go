// @File lifecycle.go
// @Description 定义服务配置结构、初始化方法、预启动方法
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_dispatch_server

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/config"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/task"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/message"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/das-go/internal/pkg/server/grpcserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown/shutdownmanagers/posixsignal"
	"github.com/spf13/viper"
)

type apiServer struct {
	translations *i18n.RemoteFoundation
	gs           *shutdown.GracefulShutdown
	redisOptions *genericoptions.RedisOptions
	//gRPCAPIServer    *grpcserver.GRPCAPIServer
	genericAPIServer *genericapiserver.GenericAPIServer
	scheduledTask    *task.ScheduledTask // 定时任务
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

	// 创建服务实例
	srv := service.NewService()

	// 创建定时任务
	scheduledTask := task.NewScheduledTask(
		srv.CourtsBalanceService(),
		srv.BalanceConfigService(),
		srv.SensitivityLineBalanceTask(),
		srv.LineBalanceHelper(),
		srv.RegulationService(),
		&cfg.BalanceOptions.ScheduledTask,
	)

	server := &apiServer{
		gs: gs,
		//redisOptions:     cfg.RedisOptions,
		genericAPIServer: genericServer,
		//gRPCAPIServer:    grpcServer,
		scheduledTask: scheduledTask,
	}

	return server, nil
}

func (s *apiServer) PrepareRun() preparedAPIServer {
	log.Info("加载路由和中间件...")
	initRouter(s.genericAPIServer.Engine, s.translations)
	s.translations.Start()

	// 启动定时任务
	if s.scheduledTask != nil {
		log.Info("启动定时任务...")
		s.scheduledTask.Start()
	}

	// 注册关停回调
	s.gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
		// 停止定时任务
		if s.scheduledTask != nil {
			log.Info("停止定时任务...")
			s.scheduledTask.Stop()
		}

		if err := datasource.GetDataSourceManager().CloseAll(); err != nil {
			log.Errorf("关闭数据源失败: %v", err)
		}
		// NATS客户端关闭
		natsClient, _ := message.GetNATSClient()
		if natsClient != nil {
			_ = natsClient.Close()
		}

		//s.gRPCAPIServer.Close()
		s.genericAPIServer.Close()

		return nil
	}))

	return preparedAPIServer{s}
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
	if genericConfig.WriteTimeout, lastErr = i18n.RemoteServerWriteTimeout(viper.GetViper(), genericConfig.WriteTimeout, cfg.GenericServerRunOptions.WriteTimeout != 0 || viper.IsSet("server.write-timeout")); lastErr != nil {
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
