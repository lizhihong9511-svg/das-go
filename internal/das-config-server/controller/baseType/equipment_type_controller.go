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
	g.GET("queryModel", equipmentTypeCtrl.QueryModel)
	g2 := router.Group("/config/base/equipmentType")
	g2.GET("list", equipmentTypeCtrl.ListType)
}

// Add godoc
// @Summary      添加设备大类
// @Description  添加设备大类
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        dto body equipment.BaseEquipmentTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/param/base/equipment/type/add [post]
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

// Update godoc
// @Summary      更新设备大类
// @Description  更新设备大类
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        dto body equipment.BaseEquipmentTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/param/base/equipment/type/update [patch]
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

// Delete godoc
// @Summary      删除设备大类
// @Description  删除设备大类
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/param/base/equipment/type/delete [delete]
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

// List godoc
// @Summary      获取设备大类列表
// @Description  获取设备大类列表
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        equipmentClass query string true "设备大类"
// @Param        keyword query string true "关键字"
// @Success      200 {object} []equipment.BaseEquipmentTypeDTO
// @Router       /config/param/base/equipment/type/list [get]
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

func (ctrl equipmentTypeController) ListType(context *gin.Context) {
	equipmentClass := context.Query("equipmentClass")
	keyword := context.Query("name")
	res, err := ctrl.equipmentTypeService.List(context, equipmentClass, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取设备大类
// @Description  根据id获取设备大类
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} equipment.BaseEquipmentTypeDTO
// @Router       /config/param/base/equipment/type/queryModelByid [get]
func (ctrl equipmentTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      判断设备大类是否被设备小类使用
// @Description  判断设备大类是否被设备小类使用
// @Tags         设备大类管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/param/base/equipment/type/isUsedOfSmallType [get]
func (ctrl equipmentTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl equipmentTypeController) QueryModel(context *gin.Context) {
	res, err := ctrl.equipmentTypeService.QueryModel(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
