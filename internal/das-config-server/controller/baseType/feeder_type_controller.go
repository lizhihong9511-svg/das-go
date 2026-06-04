package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type feederTypeController struct {
	//注入服务
	feederTypeService srv_interface.FeederTypeService
}

func newFeederTypeController(srv srv_interface.FeederTypeService) *feederTypeController {
	return &feederTypeController{
		feederTypeService: srv,
	}
}

func InstallFeederTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseFeederType")
	feederTypeCtrl := newFeederTypeController(service.NewService().FeederTypeService())
	g.POST("add", feederTypeCtrl.Add)
	g.PATCH("update", feederTypeCtrl.Update)
	g.DELETE("delete", feederTypeCtrl.Delete)
	g.GET("isUsedOfSmallType", feederTypeCtrl.IsUsedOfSmallType)
	g.POST("batchDelete", feederTypeCtrl.BatchDelete)
	g.GET("list", feederTypeCtrl.List)
	g.GET("queryModelByid", feederTypeCtrl.QueryModelByid)
	g.GET("page", feederTypeCtrl.Page)
}

// Add godoc
// @Summary      添加馈线类型
// @Description  添加馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        dto body feeder.BaseFeederTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseFeederType/add [post]
func (ctrl feederTypeController) Add(context *gin.Context) {
	var dto feeder.BaseFeederTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.Add(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新馈线类型
// @Description  更新馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        dto body feeder.BaseFeederTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseFeederType/update [patch]
func (ctrl feederTypeController) Update(context *gin.Context) {
	var dto feeder.BaseFeederTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.Update(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除馈线类型
// @Description  删除馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/baseFeederType/delete [delete]
func (ctrl feederTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.feederTypeService.Delete(context, id)
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      馈线类型是否被使用
// @Description  馈线类型是否被使用
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/base/baseFeederType/isUsedOfSmallType [get]
func (ctrl feederTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.IsUsedOfSmallType(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除馈线类型
// @Description  批量删除馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object} int
// @Router       /config/base/baseFeederType/batchDelete [post]
func (ctrl feederTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取馈线类型列表
// @Description  获取馈线类型列表
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Success      200 {object} []feeder.BaseFeederTypeDTO
// @Router       /config/base/baseFeederType/list [get]
func (ctrl feederTypeController) List(context *gin.Context) {
	res, err := ctrl.feederTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取馈线类型
// @Description  根据id获取馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} feeder.BaseFeederTypeDTO
// @Router       /config/base/baseFeederType/queryModelByid [get]
func (ctrl feederTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页获取馈线类型
// @Description  分页获取馈线类型
// @Tags         馈线类型管理
// @Accept       json
// @Produce      json
// @Param        page query string true "page"
// @Param        rows query string true "rows"
// @Param        keyword query string true "keyword"
// @Success      200 {object} []feeder.BaseFeederTypeDTO
// @Router       /config/base/baseFeederType/page [get]
func (ctrl feederTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.feederTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}
