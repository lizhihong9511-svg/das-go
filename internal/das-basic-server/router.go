// @File router.go
// @Description 用于管理路由和中间件
// @Author  liuweihao
// @Create  2026/09/23

package das_basic_server

import (
	_ "git.utapp.cn/das-go/api-doc/swagger/das-basic-server"
	"git.utapp.cn/das-go/internal/das-basic-server/controller"
	"git.utapp.cn/das-go/internal/pkg/auth"
	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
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
	controller.InstallHistoryRouter(g)
	controller.InstallYxLockRouter(g)
	controller.InstallYxSetRouter(g)
	controller.InstallYcSetRouter(g)
	controller.InstallYkRouter(g)
	controller.InstallNewTagRouter(g)
}

func installMiddleware(g *gin.Engine) {
	g.Use(locale.Middleware("das-basic-server"))

	// 链路追踪中间件
	g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))

	// 请求前后链路追踪
	g.Use(middleware.WrapSpanForHttp())
	// 设置tokenId
	g.Use(middleware.SetTokenId())

	// 静态 token 鉴权：注册 /auth/login + 挂载校验中间件（全服务唯一登录入口）
	auth.Install(g)
}

func installController(g *gin.Engine) *gin.Engine {
	g.NoRoute(response.WriteNoRoute)
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return g
}
