package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

func InstallGraphConfigRouter(router *gin.Engine) {
	g := router.Group("/config/base/feeder")
	graphCtrl := newFeederController(service.NewService().FeederService())
	g.POST("/add", graphCtrl.Add)
	g.PATCH("/update", graphCtrl.Update)
	g.DELETE("/delete", graphCtrl.Delete)
}

type GraphConfigController struct {
	graphConfigService srv_interface.GraphConfigService
}

func newGraphConfigController(srv srv_interface.GraphConfigService) *GraphConfigController {
	return &GraphConfigController{graphConfigService: srv}
}
