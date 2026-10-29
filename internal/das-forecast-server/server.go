// @File server.go
// @Description 定义服务配置结构、初始化方法、预启动方法
// @Author  wuhanqin

package das_forecast_server

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/config"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/shutdown/shutdownmanagers/posixsignal"
	"github.com/spf13/viper"
)

type apiServer struct {
	translations     *i18n.RemoteFoundation
	gs               *shutdown.GracefulShutdown
	genericAPIServer *genericapiserver.GenericAPIServer
	cfg              *config.Config
}

type preparedAPIServer struct {
	*apiServer
}

// createAPIServer 构造 apiServer
func createAPIServer(cfg *config.Config) (*apiServer, error) {
	gs := shutdown.New()
	gs.AddShutdownManager(posixsignal.NewPosixSignalManager())

	log.Info("构造应用配置...")
	genericConfig, err := buildGenericConfig(cfg)
	if err != nil {
		return nil, err
	}

	// 完善配置,初始化服务
	genericServer, err := genericConfig.Complete().New()
	if err != nil {
		return nil, err
	}

	server := &apiServer{
		gs:               gs,
		cfg:              cfg,
		genericAPIServer: genericServer,
	}

	return server, nil
}

// PrepareRun 启动前的最后准备
func (s *apiServer) PrepareRun() preparedAPIServer {
	log.Info("加载路由和中间件...")
	initRouter(s.genericAPIServer.Engine, s.translations)
	s.translations.Start()

	// 注册关停回调
	s.gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
		log.Info("正在关闭HTTP服务...")
		s.genericAPIServer.Close()

		log.Info("正在关闭数据源...")
		datasource.GetDataSourceManager().CloseAll()

		log.Info("shutdown done")
		return nil
	}))

	return preparedAPIServer{s}
}

func (s preparedAPIServer) Run() error {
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

	if lastErr = cfg.InsecureServing.ApplyTo(genericConfig); lastErr != nil {
		return
	}

	return
}
