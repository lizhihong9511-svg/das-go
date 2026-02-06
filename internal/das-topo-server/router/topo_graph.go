package router

import (
	"git.utapp.cn/das-go/internal/das-topo-server/controller"
	"git.utapp.cn/das-go/internal/das-topo-server/service"
	"github.com/gin-gonic/gin"
)

func installTopoGraphRouter(router *gin.Engine) {
	g := router.Group("/topoGraph")
	topoGraphCtrl := controller.NewTopoGraphController(service.NewService().TopoGraphService())
	g.POST("/graphPageQuery", topoGraphCtrl.GraphPageQuery)
}
