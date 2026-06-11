package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

func InstallIotLedgerRouter(router *gin.Engine) {
	g := router.Group("/iot/ledger/")
	iotLedgerCtrl := newIotLedgerController(service.NewService().IotLedgerService())
	g.POST("/add", iotLedgerCtrl.Add)
}

type IotLedgerController struct {
	iotLedgerService srv_interface.IotLedgerService
}

func (c IotLedgerController) Add(context *gin.Context) {

}

func newIotLedgerController(srv srv_interface.IotLedgerService) *IotLedgerController {
	return &IotLedgerController{iotLedgerService: srv}
}
