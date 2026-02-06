// @File router.go
// @Description 用于管理路由和中间件
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package das_topo_server

import (
	swaggerv1 "git.utapp.cn/das-go/api-doc/swagger/das-topo-server/v1"
	"git.utapp.cn/das-go/internal/das-topo-server/controller"
	"git.utapp.cn/das-go/internal/pkg/code"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/middleware"
	"github.com/SkyAPM/go2sky"
	v3 "github.com/SkyAPM/go2sky-plugins/gin/v3"
	"github.com/gin-gonic/gin"
)

// initRouter 初始化路由和中间件
func initRouter(g *gin.Engine) {
	installMiddleware(g)
	installController(g)
	controller.InstallTopoGraphRouter(g)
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

	swaggerv1.InstallSwaggerRouter(g)

	//client, _ := client.New()
	//storeIns, _ := database.GetMySQLFactoryOr(nil)

	//v1 := g.Group("/v1")

	return g
}
