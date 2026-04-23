package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type equipmentSmallTypeController struct {
	//注入服务
	equipmentSmallTypeService srv_interface.EquipmentSmallTypeService
}

func newEquipmentSmallTypeController(srv srv_interface.EquipmentSmallTypeService) *equipmentSmallTypeController {
	return &equipmentSmallTypeController{
		equipmentSmallTypeService: srv,
	}
}

func InstallEquipmentSmallTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/equipment/smalltype")
	equipmentSmallTypeCtrl := newEquipmentSmallTypeController(service.NewService().EquipmentSmallTypeService())
	g.POST("add", equipmentSmallTypeCtrl.Add)
	g.PATCH("update", equipmentSmallTypeCtrl.Update)
	g.DELETE("delete", equipmentSmallTypeCtrl.Delete)
	g.POST("batchDelete", equipmentSmallTypeCtrl.BatchDelete)
	g.GET("list", equipmentSmallTypeCtrl.List)
	g.GET("queryModelByid", equipmentSmallTypeCtrl.QueryModelByid)
	g.GET("listByEquipmentClass", equipmentSmallTypeCtrl.ListByEquipmentClass)
	g.GET("listByEquipmentType", equipmentSmallTypeCtrl.ListByEquipmentType)
	g.GET("listNew", equipmentSmallTypeCtrl.ListNew)
	g.GET("page", equipmentSmallTypeCtrl.Page)
	g.GET("isUsedOfSmallType", equipmentSmallTypeCtrl.IsUsedOfSmallType)
}

func (ctrl equipmentSmallTypeController) Add(context *gin.Context) {
	var dto equipment.BaseEquipmentSmalltypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.Add(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentSmallTypeController) Update(context *gin.Context) {
	var dto equipment.BaseEquipmentSmalltypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.Update(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentSmallTypeController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (ctrl equipmentSmallTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.BatchDelete(context, deleteDTO.MridIntList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentSmallTypeController) List(context *gin.Context) {
	res, err := ctrl.equipmentSmallTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (ctrl equipmentSmallTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentSmallTypeController) ListByEquipmentClass(context *gin.Context) {
	equipmentClass := context.Query("equipmentClass")
	res, err := ctrl.equipmentSmallTypeService.ListByEquipmentClass(context, equipmentClass)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentSmallTypeController) ListByEquipmentType(context *gin.Context) {
	equipmentType := context.Query("equipmentType")
	keyword := context.Query("keyword")
	res, err := ctrl.equipmentSmallTypeService.ListByEquipmentType(context, equipmentType, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (ctrl equipmentSmallTypeController) ListNew(context *gin.Context) {
	equipmentType := context.Query("equipmentType")
	keyword := context.Query("keyword")
	equipmentClass := context.Query("equipmentClass")
	res, err := ctrl.equipmentSmallTypeService.ListNew(context, equipmentType, keyword, equipmentClass)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
func (ctrl equipmentSmallTypeController) Page(context *gin.Context) {
	var dto equipment.EquipmentSmallTypeQueryDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.equipmentSmallTypeService.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*dto.Rows), total))
}

func (ctrl equipmentSmallTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
