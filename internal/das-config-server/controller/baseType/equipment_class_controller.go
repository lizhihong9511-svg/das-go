package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type equipmentClassController struct {
	//注入服务
	equipmentClassService srv_interface.EquipmentClassService
}

func newEquipmentClassController(srv srv_interface.EquipmentClassService) *equipmentClassController {
	return &equipmentClassController{
		equipmentClassService: srv,
	}
}

func InstallEquipmentClassRouter(router *gin.Engine) {
	g := router.Group("/config/base/equipmentClass")
	equipmentClassCtrl := newEquipmentClassController(service.NewService().EquipmentClassService())
	g.GET("list", equipmentClassCtrl.List)
}

func (ctrl equipmentClassController) List(context *gin.Context) {
	res, err := ctrl.equipmentClassService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
