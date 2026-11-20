// @File
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package genericapiserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/registry/registryutil"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	ginprometheus "github.com/zsais/go-gin-prometheus"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

// DefaultGRPCGatewayRouterGroup grpc-gateway 默认路由分组
const DefaultGRPCGatewayRouterGroup = "grpc/*{grpc_gateway}"

// GenericAPIServer 保存通用服务的状态（http、https等）
// type GenericAPIServer gin.Engine.
type GenericAPIServer struct {
	Name        string
	middlewares []string
	// SecureServingInfo holds configuration of the TLS server.
	SecureServingInfo *SecureServingInfo

	// InsecureServingInfo holds configuration of the insecure HTTP server.
	InsecureServingInfo *InsecureServingInfo

	// ShutdownTimeout is the timeout used for server shutdown. This specifies the timeout before server
	// gracefully shutdown returns.
	ShutdownTimeout time.Duration

	// WriteTimeout bounds writing each HTTP response, including handler execution.
	WriteTimeout time.Duration

	*gin.Engine
	healthz         bool
	enableMetrics   bool
	enableProfiling bool
	// wrapper for gin.Engine

	insecureServer *http.Server
	//secureServer *http.Server  // 暂不需要https

	GRPCGatewayRegisterFunc []func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error
}

func initGenericAPIServer(s *GenericAPIServer) {
	s.Setup()              // 对 gin engine 做配置
	s.InstallMiddlewares() // 安装中间件（系统必需的+配置的）
	s.InstallAPIs()
}

// InstallAPIs install generic apis.
func (s *GenericAPIServer) InstallAPIs() {
	// install healthz handler
	if s.healthz {
		s.GET("/healthz", func(c *gin.Context) {
			core.WriteResponse(c, nil, map[string]string{"status": "ok"})
		})
	}

	// 存活探针：进程存活即返回 200（不依赖 DB/Redis 等外部依赖），
	// 供 K8s livenessProbe 使用，避免探针路径未注册导致持续 404。
	s.GET("/livez", func(c *gin.Context) {
		core.WriteResponse(c, nil, map[string]string{"status": "ok"})
	})

	// 可视化监控平台健康检查接口
	s.GET("/actuator/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]string{"status": "UP"})
	})

	// install metric handler
	if s.enableMetrics {
		prometheus := ginprometheus.NewPrometheus("gin")
		prometheus.Use(s.Engine)
	}

	// install pprof handler
	if s.enableProfiling {
		pprof.Register(s.Engine)
	}

	//s.GET("/version", func(c *gin.Context) {
	//	core.WriteResponse(c, nil, version.Get())
	//})
}

// Setup do some setup work for gin engine.
func (s *GenericAPIServer) Setup() {
	gin.DebugPrintRouteFunc = func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		log.Infof("%-6s %-s --> %s (%d handlers)", httpMethod, absolutePath, handlerName, nuHandlers)
	}
}

// InstallMiddlewares install generic middlewares.
func (s *GenericAPIServer) InstallMiddlewares() {
	// 必需的中间件
	log.Info("加载系统和配置的中间件...")
	s.Use(middleware.RequestID())
	s.Use(middleware.Context())

	// 配置的中间件
	for _, m := range s.middlewares {
		mw, ok := middleware.Middlewares[m]
		if !ok {
			log.Warnf("can not find middleware: %s", m)

			continue
		}

		log.Infof("install middleware: %s", m)
		s.Use(mw)
	}
}

/*
// preparedGenericAPIServer is a private wrapper that enforces a call of PrepareRun() before Run can be invoked.
type preparedGenericAPIServer struct {
	*GenericAPIServer
}

func (s *GenericAPIServer) PrepareRun() preparedGenericAPIServer {
	return preparedGenericAPIServer{s}
}
*/

// Run spawns the http server. It only returns when the port cannot be listened on initially.
func (s *GenericAPIServer) Run() error {
	// P0 整改：服务端超时配置（防止 Slowloris 攻击 + 限制慢请求）
	// ShutdownTimeout 默认 30s，可通过 Config.ShutdownTimeout 覆盖
	if s.ShutdownTimeout == 0 {
		s.ShutdownTimeout = 30 * time.Second
	}
	s.insecureServer = s.newHTTPServer()

	// For scalability, use custom HTTP configuration mode here
	//s.secureServer = &http.Server{
	//	Addr:    s.SecureServingInfo.Address(),
	//	Handler: s,
	//	// ReadTimeout:    10 * time.Second,
	//	// WriteTimeout:   10 * time.Second,
	//	// MaxHeaderBytes: 1 << 20,
	//}

	//// 添加 grpc-gateway
	//mux := grpcutil.GenericMux()
	//// setting up a dail up for gRPC service by specifying endpoint/target url
	//opts := []grpc.DialOption{
	//	grpc.WithBlock(),
	//	grpc.WithTransportCredentials(insecure.NewCredentials()),
	//}

	//grpcCtx, grpcCancel := context.WithCancel(context.Background())
	//defer grpcCancel()
	//
	//log.Info("grpc-gateway 连接 grpc 服务开始...")
	//grpcAddr := fmt.Sprintf("%s:%s", viper.GetString("grpc.bind-address"), viper.GetString("grpc.bind-port"))

	//// grpc-gateway 注册
	//if s.GRPCGatewayRegisterFunc != nil && len(s.GRPCGatewayRegisterFunc) > 0 {
	//	for _, f := range s.GRPCGatewayRegisterFunc {
	//		if err := f(grpcCtx, mux, grpcAddr, opts); err != nil {
	//			log.Errorf("grpc-gateway 连接 grpc 服务错误：%+v", err)
	//			return err
	//		}
	//	}
	//}
	//
	//// 添加grpc-gateway的路由
	//gwRouterGroup := DefaultGRPCGatewayRouterGroup
	//if v := viper.GetString("grpc.gateway-router-group"); v != "" {
	//	gwRouterGroup = v
	//}
	//s.Group(gwRouterGroup).Any("", gin.WrapH(mux))

	var eg errgroup.Group

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	eg.Go(func() error {
		log.Infof("Start to listening the incoming requests on http address: %s", s.InsecureServingInfo.Address)

		if err := s.insecureServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err.Error())

			return err
		}

		log.Infof("Server on %s stopped", s.InsecureServingInfo.Address)

		return nil
	})

	//eg.Go(func() error {
	//	key, cert := s.SecureServingInfo.CertKey.KeyFile, s.SecureServingInfo.CertKey.CertFile
	//	if cert == "" || key == "" || s.SecureServingInfo.BindPort == 0 {
	//		return nil
	//	}
	//
	//	log.Infof("Start to listening the incoming requests on https address: %s", s.SecureServingInfo.Address())
	//
	//	if err := s.secureServer.ListenAndServeTLS(cert, key); err != nil && !errors.Is(err, http.ErrServerClosed) {
	//		log.Fatal(err.Error())
	//
	//		return err
	//	}
	//
	//	log.Infof("Server on %s stopped", s.SecureServingInfo.Address())
	//
	//	return nil
	//})

	// Ping the server to make sure the router is working.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if s.healthz {
		if err := s.ping(ctx); err != nil {
			return err
		}
	}

	// 注册到注册中心
	if err := registryutil.RegisterHTTP(s.Name, "1.0.0", strings.Split(s.InsecureServingInfo.Address, ":")[1]); err != nil {
		return err
	}

	// 阻塞住，等待前面所有协程退出
	if err := eg.Wait(); err != nil {
		log.Fatal(err.Error())
	}

	return nil
}

// newHTTPServer keeps timeout construction independent of listeners and service registration.
func (s *GenericAPIServer) newHTTPServer() *http.Server {
	writeTimeout := s.WriteTimeout
	if writeTimeout == 0 {
		writeTimeout = DefaultWriteTimeout
	}
	return &http.Server{
		Addr:         s.InsecureServingInfo.Address,
		Handler:      s,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: writeTimeout,
		IdleTimeout:  60 * time.Second,
	}
}

// Close graceful shutdown the api server.
func (s *GenericAPIServer) Close() {
	// P0 整改：使用配置化的 ShutdownTimeout（默认 30s），避免硬编码
	if s.ShutdownTimeout == 0 {
		s.ShutdownTimeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), s.ShutdownTimeout)
	defer cancel()

	//if err := s.secureServer.Shutdown(ctx); err != nil {
	//	log.Warnf("Shutdown secure server failed: %s", err.Error())
	//}

	if err := s.insecureServer.Shutdown(ctx); err != nil {
		log.Warnf("Shutdown insecure server failed: %s", err.Error())
	}
}

// ping pings the http server to make sure the router is working.
func (s *GenericAPIServer) ping(ctx context.Context) error {
	url := fmt.Sprintf("http://%s/healthz", s.InsecureServingInfo.Address)
	if strings.Contains(s.InsecureServingInfo.Address, "0.0.0.0") {
		url = fmt.Sprintf("http://127.0.0.1:%s/healthz", strings.Split(s.InsecureServingInfo.Address, ":")[1])
	}

	for {
		// Change NewRequest to NewRequestWithContext and pass context it
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		// Ping the server by sending a GET request to `/healthz`.

		resp, err := http.DefaultClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			log.Info("The router has been deployed successfully.")

			resp.Body.Close()
			// ping成功 跳出检查
			return nil
		}

		// Sleep for a second to continue the next ping.
		log.Info("Waiting for the router, retry in 1 second.")
		time.Sleep(1 * time.Second)

		select {
		case <-ctx.Done():
			log.Fatal("can not ping http server within the specified time interval.")
		default:
		}
	}
	// return fmt.Errorf("the router has no response, or it might took too long to start up")
}
