// @File router.go
// @Description 用于管理路由和中间件
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_graph_server

import (
	"context"
	"net/http"
	"time"

	_ "git.utapp.cn/das-go/api-doc/swagger/das-graph-server"
	"git.utapp.cn/das-go/internal/das-graph-server/controller"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/das-graph-server/store/database"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/auth"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/SkyAPM/go2sky"
	v3 "github.com/SkyAPM/go2sky-plugins/gin/v3"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// initRouter 初始化路由和中间件
func initRouter(g *gin.Engine, translations ...*i18n.RemoteFoundation) {
	installMiddleware(g)
	if len(translations) > 0 {
		translations[0].Bind(g)
	}
	installController(g)
	// S1-1 整改：Service 单例化，所有 controller 共享同一 Service 实例
	// 避免之前 6 个 controller 各 new 一次导致 6 份缓存 / graphdb / redis 实例
	srv := service.NewService()
	controller.InstallTopoGraphRouter(g, srv)
	controller.InstallFileDirectoryRouter(g, srv)
	controller.InstallTopoFileRouter(g, srv)
	controller.InstallTopoAnalysisRouter(g, srv)
	controller.InstallBalanceRouter(g, srv)
	controller.InstallFaultRecoveryRouter(g, srv)
	controller.InstallSnapRouter(g, srv)
	controller.InstallTopoTreeRouter(g, srv)
}

func installMiddleware(g *gin.Engine) {
	// P0 整改：panic recovery 必须放最前端，统一兜底避免进程崩溃
	g.Use(gin.Recovery())
	g.Use(locale.Middleware("das-graph-server"))

	// RequestID 中间件（保证后续所有中间件/handler 都能拿到 request_id）
	g.Use(dasmiddleware.RequestIDMiddleware())

	// 链路追踪中间件
	g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))

	// 请求前后链路追踪
	g.Use(middleware.WrapSpanForHttp())
	// 设置tokenId
	g.Use(middleware.SetTokenId())

	// 静态 token 鉴权校验（登录入口由 das-basic-server 提供）
	g.Use(auth.Middleware())
}

func installController(g *gin.Engine) *gin.Engine {
	g.NoRoute(response.WriteNoRoute)

	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// P0 整改：深度健康检查（readiness probe）
	// 探测 FalkorDB / DB / Redis 任一失败返回 503，让 k8s 自动摘除流量
	g.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		status := map[string]string{}
		allUp := true

		// 探测 FalkorDB
		if err := pingFalkorDB(ctx); err != nil {
			status["graphdb"] = "down: " + err.Error()
			allUp = false
		} else {
			status["graphdb"] = "up"
		}

		// 探测 MySQL
		if err := pingMySQL(ctx); err != nil {
			status["mysql"] = "down: " + err.Error()
			allUp = false
		} else {
			status["mysql"] = "up"
		}

		// 探测 Redis（仅在启用时）
		if err := pingRedis(ctx); err != nil {
			status["redis"] = "down: " + err.Error()
			allUp = false
		} else {
			status["redis"] = "up"
		}

		if allUp {
			c.JSON(http.StatusOK, status)
			return
		}
		c.JSON(http.StatusServiceUnavailable, status)
	})

	return g
}

// pingFalkorDB 探测 FalkorDB 连通性
func pingFalkorDB(ctx context.Context) error {
	db := graphdatabase.GetGraphDB()
	if db == nil || db.Conn == nil {
		return errors.New("falkordb not initialized")
	}
	return db.Conn.Do(ctx, "PING").Err()
}

// pingMySQL 探测 MySQL 连通性
func pingMySQL(ctx context.Context) error {
	storeIns, err := database.GetRDSFactory()
	if err != nil || storeIns == nil {
		return errors.New("mysql not initialized")
	}
	gormDB := storeIns.GetGORMDB()
	if gormDB == nil {
		return errors.New("gorm db is nil")
	}
	sqlDB, err := gormDB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// pingRedis 探测 Redis 连通性（未启用时返回 nil 表示跳过）
func pingRedis(ctx context.Context) error {
	redisIns, err := redis.GetClient(nil)
	if err != nil || redisIns == nil || redisIns.Client == nil {
		// 未启用视为正常
		return nil
	}
	return redisIns.Client.Ping(ctx).Err()
}
