package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type electricityUserTypeController struct {
	//注入服务
	electricityUserTypeService srv_interface.ElectricityUserTypeService
}

func newElectricityUserTypeController(srv srv_interface.ElectricityUserTypeService) *electricityUserTypeController {
	return &electricityUserTypeController{
		electricityUserTypeService: srv,
	}
}

func InstallElectricityUserTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseElectricityUserType")
	electricityUserTypeCtrl := newElectricityUserTypeController(service.NewService().ElectricityUserTypeService())
	g.POST("add", electricityUserTypeCtrl.Add)
	g.PATCH("update", electricityUserTypeCtrl.Update)
	g.DELETE("delete", electricityUserTypeCtrl.Delete)
	g.GET("isUsedOfSmallType", electricityUserTypeCtrl.IsUsedOfSmallType)
	g.POST("batchDelete", electricityUserTypeCtrl.BatchDelete)
	g.GET("list", electricityUserTypeCtrl.List)
	g.GET("queryModelByid", electricityUserTypeCtrl.QueryModelByid)
	g.GET("page", electricityUserTypeCtrl.Page)
}

// Add godoc
// @Summary      添加用电用户类型
// @Description  添加用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        electricityUserTypeDTO body electricity_user.BaseElectricityUserTypeDTO true "electricityUserTypeDTO"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/add [post]
func (ctrl *electricityUserTypeController) Add(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.Add(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      修改用电用户类型
// @Description  修改用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        electricityUserTypeDTO body electricity_user.BaseElectricityUserTypeDTO true "electricityUserTypeDTO"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/update [patch]
func (ctrl *electricityUserTypeController) Update(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.Update(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除用电用户类型
// @Description  删除用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/delete [delete]
func (ctrl *electricityUserTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.electricityUserTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      判断用电用户类型是否被小类使用
// @Description  判断用电用户类型是否被小类使用
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/isUsedOfSmallType [get]
func (ctrl *electricityUserTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除用电用户类型
// @Description  批量删除用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/batchDelete [post]
func (ctrl *electricityUserTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取用电用户类型列表
// @Description  获取用电用户类型列表
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/list [get]
func (ctrl *electricityUserTypeController) List(context *gin.Context) {
	res, err := ctrl.electricityUserTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取用电用户类型
// @Description  根据id获取用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/queryModelByid [get]
func (ctrl *electricityUserTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页获取用电用户类型
// @Description  分页获取用电用户类型
// @Tags         用电用户类型管理
// @Accept       json
// @Produce      json
// @Param        page query string true "page"
// @Param        rows query string true "rows"
// @Param        keyword query string true "keyword"
// @Success      200 {object} int
// @Router       /config/base/baseElectricityUserType/page [get]
func (ctrl *electricityUserTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.electricityUserTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}
