package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"github.com/gin-gonic/gin"
)

type equipmentSmallTypeController struct {
	//注入服务
	equipmentTypeService srv_interface.EquipmentTypeService
}

func newEquipmentSmallTypeController(srv srv_interface.EquipmentTypeService) *equipmentSmallTypeController {
	return &equipmentSmallTypeController{
		equipmentTypeService: srv,
	}
}

// InstallEquipmentTypeRouter 现版本重构后设备大类不在使用物模型，全部放在设备小类中去因此方法中不涉及到更新物模型的方法
func InstallEquipmentSmallTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/base/equipment/type")
	equipmentTypeCtrl := newEquipmentSmallTypeController(service.NewService().EquipmentTypeService())
	g.POST("add", equipmentTypeCtrl.Add)
}

func (c equipmentSmallTypeController) Add(context *gin.Context) {

}
