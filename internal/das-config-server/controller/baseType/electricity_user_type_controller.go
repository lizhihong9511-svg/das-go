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

func (ctrl *electricityUserTypeController) Add(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.Add(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) Update(context *gin.Context) {
	var dto electricity_user.BaseElectricityUserTypeDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.Update(context, &dto)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.electricityUserTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.electricityUserTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) BatchDelete(context *gin.Context) {
	var deleteDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&deleteDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.electricityUserTypeService.BatchDelete(context, deleteDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) List(context *gin.Context) {
	res, err := ctrl.electricityUserTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.electricityUserTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl *electricityUserTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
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
