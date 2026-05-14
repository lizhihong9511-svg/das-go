package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallFeederMonitoringRouter 安装常规负荷监视路由
func InstallFeederMonitoringRouter(router *gin.Engine) {
	ctrl := newFeederMonitoringController(service.NewService().DataQueryService().FeederMonitoringService())
	routeGroup := router.Group("/monitor/feeder")
	{
		routeGroup.GET("/radioAreaList", ctrl.RadioAreaList)
		routeGroup.GET("/lineOperatingByFeederMrid", ctrl.LineOperatingByFeederMrid)
		routeGroup.GET("/areaOperationByFeederMrid", ctrl.AreaOperationByFeederMrid)
		routeGroup.GET("/electricityUserByFeederMrid", ctrl.ElectricityUserByFeederMrid)
	}

}

// FeederMonitoringController 馈线实时监视控制器
type feederMonitoringController struct {
	feederMonitoringService srv_interface.FeederMonitoringService
}

// newFeederMonitoringController 创建馈线实时监视控制器实例
func newFeederMonitoringController(srv srv_interface.FeederMonitoringService) *feederMonitoringController {
	return &feederMonitoringController{
		feederMonitoringService: srv,
	}
}

// RadioAreaList 通过馈线mrid获取实时台区数据
// @Summary 通过馈线mrid获取实时台区数据
// @Description 通过馈线mrid获取实时台区数据
// @Tags 馈线实时监视接口
// @Accept json
// @Produce json
// @Param feederMrid query string true "馈线MRID"
// @Success 200 {object} response.Response{data=[]dataquery_api.RadioAreaVO}
// @Router /monitor/feeder/radioAreaList [get]
func (ctrl *feederMonitoringController) RadioAreaList(c *gin.Context) {
	feederMrid := c.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "馈线MRID不能为空", nil), nil)
		return
	}

	result, err := ctrl.feederMonitoringService.RadioAreaList(c, feederMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// LineOperatingByFeederMrid 通过馈线mrid获取线路运行数据
// @Summary 通过馈线mrid获取线路运行数据
// @Description 通过馈线mrid获取线路运行数据
// @Tags 馈线实时监视接口
// @Accept json
// @Produce json
// @Param feederMrid query string true "馈线MRID"
// @Success 200 {object} response.Response{data=dataquery_api.LineOperatingVO}
// @Router /monitor/feeder/lineOperatingByFeederMrid [get]
func (ctrl *feederMonitoringController) LineOperatingByFeederMrid(c *gin.Context) {
	feederMrid := c.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "馈线MRID不能为空", nil), nil)
		return
	}

	result, err := ctrl.feederMonitoringService.LineOperatingByFeederMrid(c, feederMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// AreaOperationByFeederMrid 通过馈线mrid获取台区运行状态数据
// @Summary 通过馈线mrid获取台区运行状态数据
// @Description 通过馈线mrid获取台区运行状态数据
// @Tags 馈线实时监视接口
// @Accept json
// @Produce json
// @Param feederMrid query string true "馈线MRID"
// @Success 200 {object} response.Response{data=dataquery_api.RadioAreaTotalVO}
// @Router /monitor/feeder/areaOperationByFeederMrid [get]
func (ctrl *feederMonitoringController) AreaOperationByFeederMrid(c *gin.Context) {
	feederMrid := c.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "馈线MRID不能为空", nil), nil)
		return
	}

	result, err := ctrl.feederMonitoringService.AreaOperationByFeederMrid(c, feederMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// ElectricityUserByFeederMrid 通过馈线mrid获取用电用户状态数据
// @Summary 通过馈线mrid获取用电用户状态数据
// @Description 通过馈线mrid获取用电用户状态数据
// @Tags 馈线实时监视接口
// @Accept json
// @Produce json
// @Param feederMrid query string true "馈线MRID"
// @Success 200 {object} response.Response{data=dataquery_api.ElectricityUserVO}
// @Router /monitor/feeder/electricityUserByFeederMrid [get]
func (ctrl *feederMonitoringController) ElectricityUserByFeederMrid(c *gin.Context) {
	feederMrid := c.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "馈线MRID不能为空", nil), nil)
		return
	}

	result, err := ctrl.feederMonitoringService.ElectricityUserByFeederMrid(c, feederMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}
