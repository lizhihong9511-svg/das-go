package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type radioAreaTypeController struct {
	//注入服务
	radioAreaTypeService srv_interface.RadioAreaTypeService
}

func newRadioAreaTypeController(srv srv_interface.RadioAreaTypeService) *radioAreaTypeController {
	return &radioAreaTypeController{
		radioAreaTypeService: srv,
	}
}

func InstallRadioAreaTypeRouter(router *gin.Engine) {
	g := router.Group("/config/base/baseRadioAreaType")
	radioAreaTypeCtrl := newRadioAreaTypeController(service.NewService().RadioAreaTypeService())
	g.POST("/add", radioAreaTypeCtrl.Add)
	g.PATCH("/update", radioAreaTypeCtrl.Update)
	g.DELETE("/delete", radioAreaTypeCtrl.Delete)
	g.GET("/isUsedOfSmallType", radioAreaTypeCtrl.IsUsedOfSmallType)
	g.POST("/batchDelete", radioAreaTypeCtrl.BatchDelete)
	g.GET("/list", radioAreaTypeCtrl.List)
	g.GET("/queryModelByid", radioAreaTypeCtrl.QueryModelByid)
	g.GET("/page", radioAreaTypeCtrl.Page)
}

// Add godoc
// @Summary      添加台区类型
// @Description  添加台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        dto body radio_area.RadioAreaTypeDto true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseRadioAreaType/add [post]
func (ctrl radioAreaTypeController) Add(context *gin.Context) {
	var dto radio_area.RadioAreaTypeDto
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.Add(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      修改台区类型
// @Description  修改台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        dto body radio_area.RadioAreaTypeDto true "dto"
// @Success      200 {object} int
// @Router       /config/base/baseRadioAreaType/update [patch]
func (ctrl radioAreaTypeController) Update(context *gin.Context) {
	var dto radio_area.RadioAreaTypeDto
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.Update(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除台区类型
// @Description  删除台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/baseRadioAreaType/delete [delete]
func (ctrl radioAreaTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// IsUsedOfSmallType godoc
// @Summary      台区类型是否被小类使用
// @Description  台区类型是否被小类使用
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "mrid"
// @Success      200 {object} bool
// @Router       /config/base/baseRadioAreaType/isUsedOfSmallType [get]
func (ctrl radioAreaTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除台区类型
// @Description  批量删除台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        deleteDTO body api.BatchDeleteMridsDTO true "deleteDTO"
// @Success      200 {object} int
// @Router       /config/base/baseRadioAreaType/batchDelete [post]
func (ctrl radioAreaTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.BatchDelete(context, deleteDTO.MridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// List godoc
// @Summary      获取台区类型列表
// @Description  获取台区类型列表
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Success      200 {object} []radio_area.RadioAreaTypeModel
// @Router       /config/base/baseRadioAreaType/list [get]
func (ctrl radioAreaTypeController) List(context *gin.Context) {
	res, err := ctrl.radioAreaTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryModelByid godoc
// @Summary      根据id获取台区类型
// @Description  根据id获取台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} radio_area.RadioAreaTypeModel
// @Router       /config/base/baseRadioAreaType/queryModelByid [get]
func (ctrl radioAreaTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页获取台区类型
// @Description  分页获取台区类型
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        page query string true "page"
// @Param        rows query string true "rows"
// @Param        keyword query string true "keyword"
// @Success      200 {object} []radio_area.RadioAreaTypeModel
// @Router       /config/base/baseRadioAreaType/page [get]
func (ctrl radioAreaTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	var rows int64
	rows, _ = strconv.ParseInt(size, 10, 64)
	res, total, err := ctrl.radioAreaTypeService.Page(context, page, rows, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(rows), total))
}
