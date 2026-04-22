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

func (ctrl radioAreaTypeController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl radioAreaTypeController) IsUsedOfSmallType(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.radioAreaTypeService.IsUsedOfSmallType(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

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

func (ctrl radioAreaTypeController) List(context *gin.Context) {
	res, err := ctrl.radioAreaTypeService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl radioAreaTypeController) QueryModelByid(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.radioAreaTypeService.QueryModelByid(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl radioAreaTypeController) Page(context *gin.Context) {
	page := context.Query("page")
	size := context.Query("rows")
	keyword := context.Query("keyword")
	if page == "" || size == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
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
