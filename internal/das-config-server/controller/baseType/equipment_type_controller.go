package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type equipmentTypeController struct {
	//注入服务
	equipmentTypeService srv_interface.EquipmentTypeService
}

func newEquipmentTypeController(srv srv_interface.EquipmentTypeService) *equipmentTypeController {
	return &equipmentTypeController{
		equipmentTypeService: srv,
	}
}

// InstallEquipmentTypeRouter 现版本重构后设备大类不在使用物模型，全部放在设备小类中去因此方法中不涉及到更新物模型的方法
func InstallEquipmentTypeRouter(router *gin.Engine) {
	g := router.Group("/config/param/base/equipment/type")
	equipmentTypeCtrl := newEquipmentTypeController(service.NewService().EquipmentTypeService())
	g.POST("add", equipmentTypeCtrl.Add)
	g.PATCH("update", equipmentTypeCtrl.Update)
	g.DELETE("delete", equipmentTypeCtrl.Delete)
	g.GET("list", equipmentTypeCtrl.List)
	g.GET("queryModelByid", equipmentTypeCtrl.QueryModelByid)
	g.GET("isUsedOfSmallType", equipmentTypeCtrl.IsUsedOfSmallType)
}

func (ctrl equipmentTypeController) Add(context *gin.Context) {
	var dto equipment.BaseEquipmentTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.Add(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) Update(context *gin.Context) {
	var dto equipment.BaseEquipmentTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.Update(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) List(context *gin.Context) {
	equipmentClass := context.Query("equipmentClass")
	keyword := context.Query("keyword")
	res, err := ctrl.equipmentTypeService.List(context, equipmentClass, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.equipmentTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
