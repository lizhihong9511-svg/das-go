// @File router.go
// @Description 用于管理路由和中间件
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_fault_server

import (
	_ "git.utapp.cn/das-go/api-doc/swagger/das-fault-server"
	"git.utapp.cn/das-go/internal/das-fault-server/controller"
	basiccontroller "git.utapp.cn/das-go/internal/das-fault-server/controller/basic"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"github.com/SkyAPM/go2sky"
	v3 "github.com/SkyAPM/go2sky-plugins/gin/v3"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// initRouter 初始化路由和中间件
func initRouter(g *gin.Engine) {
	installMiddleware(g)
	installController(g)
	controller.InstallFaultProcessRecordRouter(g)
	controller.InstallFaultSimulationRouter(g)
	controller.InstallFaultLineCfgRouter(g)
	controller.InstallFeederAutomationRouter(g)
	controller.InstallFaultRecoveryRecordRouter(g)
	controller.InstallFaultAreaColorRouter(g)
	controller.InstallFaultRouter(g)
	basiccontroller.InstallBasicSectionRouter(g)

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
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return g
}
