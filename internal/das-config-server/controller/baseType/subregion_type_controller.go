package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type subregionTypeController struct {
	//注入服务
	subregionTypeService srv_interface.SubregionTypeService
}

func newSubregionTypeController(srv srv_interface.SubregionTypeService) *subregionTypeController {
	return &subregionTypeController{
		subregionTypeService: srv,
	}
}

func InstallSubregionTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseSubregionType")
	subregionTypeCtrl := newSubregionTypeController(service.NewService().SubregionTypeService())
	g.POST("add", subregionTypeCtrl.Add)
	g.PATCH("update", subregionTypeCtrl.Update)
	g.DELETE("delete", subregionTypeCtrl.Delete)
	g.GET("isUsedOfSmallType", subregionTypeCtrl.IsUsedOfSmallType)
	g.POST("batchDelete", subregionTypeCtrl.BatchDelete)
	g.GET("list", subregionTypeCtrl.List)
	g.GET("queryModelByid", subregionTypeCtrl.QueryModelByid)
	g.GET("page", subregionTypeCtrl.Page)
}

// Add godoc
// @Summary      添加子区域类型
// @Description  添加子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        dto body radio_area.SubregionTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseSubregionType/add [post]
func (ctrl subregionTypeController) Add(context *gin.Context) {
	var subregionTypeDTO subregion.SubregionTypeDTO
	if err := context.ShouldBindBodyWithJSON(&subregionTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Add(context, &subregionTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新子区域类型
// @Description  更新子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        dto body radio_area.SubregionTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseSubregionType/update [patch]
func (ctrl subregionTypeController) Update(context *gin.Context) {
	var subregionTypeDTO subregion.SubregionTypeDTO
	if err := context.ShouldBindBodyWithJSON(&subregionTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Update(context, &subregionTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除子区域类型
// @Description  删除子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/baseSubregionType/delete [delete]
func (ctrl subregionTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Delete(context, id)
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      判断子区域类型是否被子区域使用
// @Description  判断子区域类型是否被子区域使用
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/base/baseSubregionType/isUsedOfSmallType [get]
func (ctrl subregionTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.subregionTypeService.IsUsedOfSmallType(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除子区域类型
// @Description  批量删除子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        dto body radio_area.BatchDeleteMridsDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseSubregionType/batchDelete [post]
func (ctrl subregionTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取子区域类型列表
// @Description  获取子区域类型列表
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Success      200 {object} []radio_area.SubregionTypeDTO
// @Router       /config/base/baseSubregionType/list [get]
func (ctrl subregionTypeController) List(context *gin.Context) {
	res, err := ctrl.subregionTypeService.List(context)
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取子区域类型
// @Description  根据id获取子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} radio_area.SubregionTypeDTO
// @Router       /config/base/baseSubregionType/queryModelByid [get]
func (ctrl subregionTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.QueryModelByid(context, id)
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页获取子区域类型
// @Description  分页获取子区域类型
// @Tags         子区域类型管理
// @Accept       json
// @Produce      json
// @Param        page query string true "page"
// @Param        rows query string true "rows"
// @Param        keyword query string true "keyword"
// @Success      200 {object} []radio_area.SubregionTypeDTO
// @Router       /config/base/baseSubregionType/page [get]
func (ctrl subregionTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.subregionTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}
