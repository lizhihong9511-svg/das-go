package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

type scadaYxGlossaryController struct {
	//注入服务
	scadaYxGlossaryService srv_interface.ScadaYxGlossaryService
}

func newScadaYxGlossaryController(srv srv_interface.ScadaYxGlossaryService) *scadaYxGlossaryController {
	return &scadaYxGlossaryController{
		scadaYxGlossaryService: srv,
	}
}

func InstallScadaYxGlossaryRouter(router *gin.Engine) {
	g := router.Group("/config/param/scadaYxGlossary")
	scadaYxGlossaryCtrl := newScadaYxGlossaryController(service.NewService().ScadaYxGlossaryService())
	g.POST("", scadaYxGlossaryCtrl.Add)
}

func (c scadaYxGlossaryController) Add(context *gin.Context) {

}
