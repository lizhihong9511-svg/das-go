package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

type EquipmentImportController struct {
	equipmentService srv_interface.EquipmentService
}

func newEquipmentImportController(srv srv_interface.EquipmentService) *EquipmentImportController {
	return &EquipmentImportController{equipmentService: srv}
}

func InstallEquipmentImportRouter(router *gin.Engine) {
	g := router.Group("/config/equipmentImport")
	equipmentCtrl := newEquipmentImportController(service.NewService().EquipmentService())
	g.POST("/importRadioAssetFile", equipmentCtrl.ImportRadioAssetFile)
}

func (c EquipmentImportController) ImportRadioAssetFile(context *gin.Context) {

}
