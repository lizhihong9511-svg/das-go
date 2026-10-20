// @File router.go
// @Description 用于管理路由和中间件
// @Author  wuhanqin

package das_forecast_server

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/controller"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"github.com/SkyAPM/go2sky"
	v3 "github.com/SkyAPM/go2sky-plugins/gin/v3"
	"github.com/gin-gonic/gin"
)

// initRouter 初始化路由和中间件
// 当前为最小可运行占位，业务路由在后续 PR 增量接入。
func initRouter(g *gin.Engine) {
	installMiddleware(g)
	installController(g)
	controller.InstallForecastModelRouter(g)
	controller.InstallForecastDataRouter(g)
	controller.InstallForecastWeatherRouter(g)
	controller.InstallForecastAccuracyRouter(g)
	controller.InstallHistoryRealDataRouter(g)
}

func installMiddleware(g *gin.Engine) {
	// 链路追踪中间件
	g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))

	// 请求前后链路追踪
	g.Use(middleware.WrapSpanForHttp())
	// 设置tokenId
	g.Use(middleware.SetTokenId())
}

func installController(g *gin.Engine) *gin.Engine {
	g.NoRoute(func(c *gin.Context) {
		core.WriteResponse(c, errors.WithCode(code.ErrPageNotFound, "Page not found."), nil)
	})

	// swagger 占位：模块当前未生成 swagger 文档，路由仍提供以便快速联调 /healthz。
	// 如需启用请解开下一行并 import swag 文件：
	// g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return g
}
