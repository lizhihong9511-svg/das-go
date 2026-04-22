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

func (ctrl subregionTypeController) Add(context *gin.Context) {
	var subregionTypeDTO subregion.SubregionTypeDTO
	if err := context.ShouldBindBodyWithJSON(&subregionTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Add(context, &subregionTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) Update(context *gin.Context) {
	var subregionTypeDTO subregion.SubregionTypeDTO
	if err := context.ShouldBindBodyWithJSON(&subregionTypeDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Update(context, &subregionTypeDTO)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.Delete(context, id)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.subregionTypeService.IsUsedOfSmallType(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) List(context *gin.Context) {
	res, err := ctrl.subregionTypeService.List(context)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl subregionTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionTypeService.QueryModelByid(context, id)
	response.WriteYfkResponse(context, err, res)
}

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
