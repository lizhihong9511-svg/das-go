package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type builtInController struct {
	//注入服务
	builtInService srv_interface.BuiltInService
}

func newBuiltInController(srv srv_interface.BuiltInService) *builtInController {
	return &builtInController{
		builtInService: srv,
	}
}

func InstallBuiltInRouter(router *gin.Engine) {
	builtInCtrl := newBuiltInController(service.NewService().BuiltInService())
	g := router.Group("/config/base/professionType")
	g.GET("list", builtInCtrl.List)
	g2 := router.Group("/config/scada/setType")
	g2.GET("list", builtInCtrl.SetTypeList)
	ObjectQuery := router.Group("/config/peiwang/devices/dataquery")
	ObjectQuery.POST("listPointInfoByDevices", builtInCtrl.ListPointInfoByDevices)
	bay := router.Group("/config/base/bay")
	bay.GET("list", builtInCtrl.BayList)
	commonConfig := router.Group("/config/common")
	commonConfig.GET("id", builtInCtrl.Id) //获取雪花id
	scada := router.Group("/config/scada/base")
	scada.GET("page", builtInCtrl.ScadaPage)

}

// List godoc
// @Summary 列出所有专业类型
// @Description 列出所有专业类型
// @Tags 业务类型
// @Accept json
// @Produce json
// @Param name query string false "名称"
// @Success 200 {object}
// @Router /config/base/professionType/list [get]
func (ctrl builtInController) List(context *gin.Context) {
	name := context.Query("name")
	res, err := ctrl.builtInService.List(context, name)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListPointInfoByDevices godoc
// @Summary 根据设备ID列表获取点信息
// @Description 根据设备ID列表获取点信息
// @Tags 设备点信息
// @Accept json
// @Produce json
// @Param objectData body api.ObjectDataDTO true "设备ID列表"
// @Success 200 {object}
// @Router /config/peiwang/devices/dataquery/listPointInfoByDevices [get]
func (ctrl builtInController) ListPointInfoByDevices(context *gin.Context) {
	var objectData api.ObjectDataDTO
	if err := context.ShouldBindBodyWithJSON(&objectData); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.builtInService.ListPointInfoByDevices(context, objectData)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl builtInController) SetTypeList(context *gin.Context) {
	res, err := ctrl.builtInService.SetTypeList(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl builtInController) BayList(context *gin.Context) {
	stationMrid := context.Query("stationMrid")
	voltageLevelMrid := context.Query("voltageLevelMrid")
	name := context.Query("name")
	res, err := ctrl.builtInService.BayList(context, stationMrid, voltageLevelMrid, name)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl builtInController) Id(context *gin.Context) {
	response.WriteYfkResponse(context, nil, utils.GenerateSnowflakeIDStr())
}

func (ctrl builtInController) ScadaPage(context *gin.Context) {
	var scadaPageDTO api.ScadaPageDTO
	if err := context.ShouldBindQuery(&scadaPageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.builtInService.ScadaPage(context, scadaPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*scadaPageDTO.Rows), total))
}
