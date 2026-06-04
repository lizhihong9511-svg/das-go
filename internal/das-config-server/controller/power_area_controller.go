package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type PowerAreaController struct {
	//注入服务
	powerAreaService srv_interface.PowerAreaService
}

func newPowerAreaController(srv srv_interface.PowerAreaService) *PowerAreaController {
	return &PowerAreaController{
		powerAreaService: srv,
	}
}

func InstallPowerAreaRouter(router *gin.Engine) {
	g := router.Group("/config/base/power/area")
	powerAreaCtrl := newPowerAreaController(service.NewService().PowerAreaService())
	g.POST("/add", powerAreaCtrl.Add)
	g.PATCH("/update", powerAreaCtrl.Update)
	g.DELETE("/delete", powerAreaCtrl.Delete)
	g.POST("/batchDelete", powerAreaCtrl.BatchDelete)
	g.GET("/list", powerAreaCtrl.List)
	g.GET("/listByRegion", powerAreaCtrl.ListByRegion)
	g.GET("/page", powerAreaCtrl.Page)
	g.GET("/getBasePowerAreaCase", powerAreaCtrl.GetBasePowerAreaCase)
	g.GET("/getById", powerAreaCtrl.GetById)
	g.GET("/treePowerAreaByMrid", powerAreaCtrl.TreePowerAreaByMrid)
	g2 := router.Group("/config/base/power/grid")
	g2.GET("/listByRegion", powerAreaCtrl.ListGridByRegion)
	g2.GET("/list", powerAreaCtrl.GridList)
	g3 := router.Group("/config/base/power/grid/unit")
	g3.GET("/list", powerAreaCtrl.ListUnitByGrid)
}

func (ctrl PowerAreaController) Add(context *gin.Context) {
	var powerArea tbasepowerarea.TBasePowerArea
	if err := context.ShouldBindBodyWithJSON(&powerArea); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaService.Add(context, &powerArea)
	response.WriteYfkResponse(context, err, res)
}
func (ctrl PowerAreaController) Update(context *gin.Context) {
	var powerArea tbasepowerarea.TBasePowerArea
	if err := context.ShouldBindBodyWithJSON(&powerArea); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaService.Update(context, &powerArea)
	response.WriteYfkResponse(context, err, res)
}
func (ctrl PowerAreaController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.powerAreaService.Delete(context, mrid)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl PowerAreaController) BatchDelete(context *gin.Context) {
	var mridListDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&mridListDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaService.BatchDelete(context, mridListDTO.MridList)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl PowerAreaController) List(context *gin.Context) {
	var powerAreaListDTO power_area.PowerAreaQueryDTO
	if err := context.ShouldBindQuery(&powerAreaListDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaService.List(context, &powerAreaListDTO)
	response.WriteYfkResponse(context, err, res)
}
func (ctrl PowerAreaController) ListByRegion(context *gin.Context) {
	var powerAreaListDTO power_area.PowerAreaQueryDTO
	if err := context.ShouldBindQuery(&powerAreaListDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.powerAreaService.ListByRegion(context, &powerAreaListDTO)
	response.WriteYfkResponse(context, err, res)
}
func (ctrl PowerAreaController) Page(context *gin.Context) {
	var powerAreaPageDTO power_area.PowerAreaPageDTO
	if err := context.ShouldBindQuery(&powerAreaPageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, total, err := ctrl.powerAreaService.Page(context, &powerAreaPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*powerAreaPageDTO.Rows), total))
}

func (ctrl PowerAreaController) GetBasePowerAreaCase(context *gin.Context) {
	//TODO 获取供区模型，已经废弃暂不开发
	response.WriteYfkResponse(context, nil, nil)
}
func (ctrl PowerAreaController) GetById(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.powerAreaService.GetById(context, id)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl PowerAreaController) TreePowerAreaByMrid(context *gin.Context) {
	//TODO 获取树形结构供区模型，无用暂不开发
	response.WriteYfkResponse(context, nil, nil)
}

func (ctrl PowerAreaController) ListGridByRegion(context *gin.Context) {
	regionMrid := context.Query("regionMrid")
	subRegionMrid := context.Query("subRegionMrid")
	stationMrid := context.Query("stationMrid")
	res, err := ctrl.powerAreaService.ListGridByRegion(context, regionMrid, subRegionMrid, stationMrid)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl PowerAreaController) ListUnitByGrid(context *gin.Context) {
	regionMrid := context.Query("regionMrid")
	subRegionMrid := context.Query("subRegionMrid")
	stationMrid := context.Query("stationMrid")
	keyword := context.Query("keyword")
	res, err := ctrl.powerAreaService.ListUnitByGrid(context, regionMrid, subRegionMrid, stationMrid, keyword)
	response.WriteYfkResponse(context, err, res)
}

func (ctrl PowerAreaController) GridList(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	powerAreaMrid := context.Query("powerAreaMrid")
	keyword := context.Query("keyword")
	res, err := ctrl.powerAreaService.GridList(context, feederMrid, powerAreaMrid, keyword)
	response.WriteYfkResponse(context, err, res)
}
