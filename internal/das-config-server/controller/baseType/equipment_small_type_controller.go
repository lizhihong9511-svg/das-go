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

// Add godoc
// @Summary      添加设备小类
// @Description  添加设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        dto body equipment.BaseEquipmentSmalltypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/equipment/smalltype/add [post]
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

// Update godoc
// @Summary      更新设备小类
// @Description  更新设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        dto body equipment.BaseEquipmentSmalltypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/equipment/smalltype/update [patch]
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

// Delete godoc
// @Summary      删除设备小类
// @Description  删除设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} int
// @Router       /config/base/equipment/smalltype/delete [delete]
func (ctrl equipmentSmallTypeController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), false)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除设备小类
// @Description  批量删除设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object} int
// @Router       /config/base/equipment/smalltype/batchDelete [post]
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

// List godoc
// @Summary      获取设备小类列表
// @Description  获取设备小类列表
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Success      200 {object} int
// @Router       /config/base/equipment/smalltype/list [get]
func (ctrl equipmentSmallTypeController) List(context *gin.Context) {
	res, err := ctrl.equipmentSmallTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取设备小类
// @Description  根据id获取设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} equipment.BaseEquipmentSmalltypeDTO
// @Router       /config/base/equipment/smalltype/queryModelByid [get]
func (ctrl equipmentSmallTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListByEquipmentClass godoc
// @Summary      根据设备大类获取设备小类
// @Description  根据设备大类获取设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        equipmentClass query string true "设备大类"
// @Success      200 {object} []equipment.BaseEquipmentSmalltypeDTO
// @Router       /config/base/equipment/smalltype/listByEquipmentClass [get]
func (ctrl equipmentSmallTypeController) ListByEquipmentClass(context *gin.Context) {
	equipmentClass := context.Query("equipmentClass")
	res, err := ctrl.equipmentSmallTypeService.ListByEquipmentClass(context, equipmentClass)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListByEquipmentType godoc
// @Summary      根据设备类型获取设备小类
// @Description  根据设备类型获取设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        equipmentType query string true "设备类型"
// @Param        keyword query string true "关键字"
// @Success      200 {object} []equipment.BaseEquipmentSmalltypeDTO
// @Router       /config/base/equipment/smalltype/listByEquipmentType [get]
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

// ListNew godoc
// @Summary      根据设备类型获取设备小类
// @Description  根据设备类型获取设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        equipmentType query string true "设备类型"
// @Param        keyword query string true "关键字"
// @Param        equipmentClass query string true "设备大类"
// @Success      200 {object} []equipment.BaseEquipmentSmalltypeDTO
// @Router       /config/base/equipment/smalltype/listNew [get]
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

// Page godoc
// @Summary      分页获取设备小类
// @Description  分页获取设备小类
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        dto query equipment.EquipmentSmallTypeQueryDTO true "dto"
// @Success      200 {object} []equipment.BaseEquipmentSmalltypeDTO
// @Router       /config/base/equipment/smalltype/page [get]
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

// IsUsedOfSmallType godoc
// @Summary      判断设备小类是否被使用
// @Description  判断设备小类是否被使用
// @Tags         设备小类管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/base/equipment/smalltype/isUsedOfSmallType [get]
func (ctrl equipmentSmallTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), false)
		return
	}
	res, err := ctrl.equipmentSmallTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
