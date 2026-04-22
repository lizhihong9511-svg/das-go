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

func (ctrl feederTypeController) Add(context *gin.Context) {
	var dto feeder.BaseFeederTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.Add(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) Update(context *gin.Context) {
	var dto feeder.BaseFeederTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.Update(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.feederTypeService.Delete(context, id)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.feederTypeService.IsUsedOfSmallType(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.feederTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) List(context *gin.Context) {
	res, err := ctrl.feederTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.feederTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl feederTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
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
