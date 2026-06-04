package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type powerAreaTypeController struct {
	//注入服务
	powerAreaTypeService srv_interface.PowerAreaTypeService
}

func newPowerAreaTypeController(srv srv_interface.PowerAreaTypeService) *powerAreaTypeController {
	return &powerAreaTypeController{
		powerAreaTypeService: srv,
	}
}

func InstallPowerAreaTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/basePowerAreaType")
	powerAreaTypeCtrl := newPowerAreaTypeController(service.NewService().PowerAreaTypeService())
	g.POST("/add", powerAreaTypeCtrl.Add)
	g.PATCH("/update", powerAreaTypeCtrl.Update)
	g.DELETE("/delete", powerAreaTypeCtrl.Delete)
	g.GET("/isUsedOfSmallType", powerAreaTypeCtrl.IsUsedOfSmallType)
	g.POST("/batchDelete", powerAreaTypeCtrl.BatchDelete)
	g.GET("/list", powerAreaTypeCtrl.List)
	g.GET("/queryModelByid", powerAreaTypeCtrl.QueryModelByid)
	g.GET("/page", powerAreaTypeCtrl.Page)
}

// Add godoc
// @Summary      添加供区类型
// @Description  添加供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        dto body power_area.BasePowerAreaTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/basePowerAreaType/add [post]
func (ctrl powerAreaTypeController) Add(context *gin.Context) {
	var dto power_area.BasePowerAreaTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaTypeService.Add(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新供区类型
// @Description  更新供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        dto body power_area.BasePowerAreaTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/basePowerAreaType/update [patch]
func (ctrl powerAreaTypeController) Update(context *gin.Context) {
	var dto power_area.BasePowerAreaTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaTypeService.Update(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除供区类型
// @Description  删除供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/basePowerAreaType/delete [delete]
func (ctrl powerAreaTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      判断供区类型是否被小类使用
// @Description  判断供区类型是否被小类使用
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/base/basePowerAreaType/isUsedOfSmallType [get]
func (ctrl powerAreaTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), false)
		return
	}
	res, err := ctrl.powerAreaTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除供区类型
// @Description  批量删除供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object} int
// @Router       /config/base/basePowerAreaType/batchDelete [post]
func (ctrl powerAreaTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaTypeService.BatchDelete(context, deleteDTO.MridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取供区类型列表
// @Description  获取供区类型列表
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Success      200 {object} []power_area.BasePowerAreaTypeDTO
// @Router       /config/base/basePowerAreaType/list [get]
func (ctrl powerAreaTypeController) List(context *gin.Context) {
	res, err := ctrl.powerAreaTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取供区类型
// @Description  根据id获取供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} power_area.BasePowerAreaTypeDTO
// @Router       /config/base/basePowerAreaType/queryModelByid [get]
func (ctrl powerAreaTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页获取供区类型
// @Description  分页获取供区类型
// @Tags         供区类型管理
// @Accept       json
// @Produce      json
// @Param        page query string true "page"
// @Param        rows query string true "rows"
// @Param        keyword query string true "keyword"
// @Success      200 {object} []power_area.BasePowerAreaTypeDTO
// @Router       /config/base/basePowerAreaType/page [get]
func (ctrl powerAreaTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.powerAreaTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}
