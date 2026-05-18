package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallOperationMonitoringRouter 注册运行实时监视路由
func InstallOperationMonitoringRouter(router *gin.Engine) {
	ctrl := newOperationMonitoringController(service.NewService())
	g := router.Group("/monitor/operation")
	{
		g.GET("/powerLineOperationByMrid", ctrl.powerLineOperationByMrid)
		g.GET("/areaOperationByMrid", ctrl.areaOperationByMrid)
		g.GET("/electricityUserByMrid", ctrl.electricityUserByMrid)
		g.GET("/powerLineOperationList", ctrl.powerLineOperationList)
		g.GET("/getRadioAreaStatusByMrid", ctrl.getRadioAreaStatusByMrid)
		g.GET("/getPowerLineStatusByMrid", ctrl.getPowerLineStatusByMrid)
		g.GET("/getOffPowerUserByMrid", ctrl.getOffPowerUserByMrid)
		g.GET("/getFeederQualifiedInfo", ctrl.getFeederQualifiedInfo)
		g.GET("/getTransformerQualifiedInfo", ctrl.getTransformerQualifiedInfo)
	}
}

// OperationMonitoringController 运行实时监视控制器
type OperationMonitoringController struct {
	operationMonitoringService srv_interface.OperationMonitoringService
}

// newOperationMonitoringController 创建运行实时监视控制器
func newOperationMonitoringController(srv srv_interface.Service) *OperationMonitoringController {
	return &OperationMonitoringController{operationMonitoringService: srv.DataQueryService().OperationMonitoringService()}
}

// powerLineOperationByMrid 通过mrid获取线路运行状态数据
// @Summary 通过mrid获取线路运行状态数据
// @Description 通过mrid获取线路运行状态数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param type query string true "类型,1.SubregionArea(子区域),2.SubregionAreaChild(供区)"
// @Param mrid query string true "唯一标识"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.LineOperatingTotalVo}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/powerLineOperationByMrid [get]
func (ctrl *OperationMonitoringController) powerLineOperationByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	typeParam := c.Query("type")

	lineOperatingTotalVo, err := ctrl.operationMonitoringService.PowerLineOperationByMrid(c, mrid, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询线路运行信息失败"), nil)
		return
	}

	if lineOperatingTotalVo == nil {
		response.WriteYfkResponse(c, nil, "未查询到线路运行信息")
		return
	}

	response.WriteYfkResponse(c, nil, lineOperatingTotalVo)
}

// areaOperationByMrid 通过mrid获取台区运行状态数据
// @Summary 通过mrid获取台区运行状态数据
// @Description 通过mrid获取台区运行状态数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param type query string true "类型,1.SubregionArea(子区域),2.SubregionAreaChild(供区),3.Feeder(馈线)"
// @Param mrid query string true "唯一标识"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.RadioAreaTotalVO}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/areaOperationByMrid [get]
func (ctrl *OperationMonitoringController) areaOperationByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	typeParam := c.Query("type")

	radioAreaTotalVO, err := ctrl.operationMonitoringService.AreaOperationByMrid(c, mrid, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询台区运行信息失败"), nil)
		return
	}

	if radioAreaTotalVO == nil {
		response.WriteYfkResponse(c, nil, "未查询到台区运行信息")
		return
	}

	response.WriteYfkResponse(c, nil, radioAreaTotalVO)
}

// electricityUserByMrid 通过mrid获取用电用户状态数据
// @Summary 通过mrid获取用电用户状态数据
// @Description 通过mrid获取用电用户状态数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param type query string true "类型,1.SubregionArea(子区域),2.SubregionAreaChild(供区),3.Feeder(馈线)"
// @Param mrid query string true "唯一标识"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.ElectricityUserVO}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/electricityUserByMrid [get]
func (ctrl *OperationMonitoringController) electricityUserByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	typeParam := c.Query("type")

	electricityUserVO, err := ctrl.operationMonitoringService.ElectricityUserByMrid(c, mrid, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询用电用户状态数据失败"), nil)
		return
	}

	if electricityUserVO == nil {
		response.WriteYfkResponse(c, nil, "未查询到用电用户状态数据")
		return
	}

	response.WriteYfkResponse(c, nil, electricityUserVO)
}

// powerLineOperationList 通过供区mrid获取线路状态数据
// @Summary 通过供区mrid获取线路状态数据
// @Description 通过供区mrid获取线路状态数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Param keyWords query string false "关键字查询"
// @Param status query string false "状态查询：NORMAL(正常)、ERROR（主线停电、重载、轻载）、WARNING（支线停电）"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.LineOperatingVO}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/powerLineOperationList [get]
func (ctrl *OperationMonitoringController) powerLineOperationList(c *gin.Context) {
	mrid := c.Query("mrid")
	keyWords := c.Query("keyWords")
	status := c.Query("status")

	lineOperatingVOList, err := ctrl.operationMonitoringService.PowerLineOperationListWell(c, mrid, keyWords, status)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询线路状态数据失败"), nil)
		return
	}

	if len(lineOperatingVOList) == 0 {
		response.WriteYfkResponse(c, nil, []dataquery_api.LineOperatingVO{})
		return
	}

	response.WriteYfkResponse(c, nil, lineOperatingVOList)
}

// getRadioAreaStatusByMrid 通过子区域mrid获取台区各个状态数据详情
// @Summary 通过子区域mrid获取台区各个状态数据详情
// @Description 通过子区域mrid获取台区各个状态数据详情
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Param status query string true "台区状态,1.td（停电）,2.ddy（低电压）,3.zz（重载）,4.bph（不平衡）"
// @Param type query string true "类型,1.SubregionArea(子区域),2.SubregionAreaChild(供区),3.Feeder(馈线)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.RadioAreaInfo}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/getRadioAreaStatusByMrid [get]
func (ctrl *OperationMonitoringController) getRadioAreaStatusByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	status := c.Query("status")
	typeParam := c.Query("type")

	radioAreaInfos, err := ctrl.operationMonitoringService.GetRadioAreaStatusByMrid(c, mrid, status, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询台区状态数据失败"), nil)
		return
	}

	if len(radioAreaInfos) == 0 {
		response.WriteYfkResponse(c, nil, []dataquery_api.RadioAreaInfo{})
		return
	}

	response.WriteYfkResponse(c, nil, radioAreaInfos)
}

// getPowerLineStatusByMrid 通过子区域mrid获取线路各个状态数据详情
// @Summary 通过子区域mrid获取线路各个状态数据详情
// @Description 通过子区域mrid获取线路各个状态数据详情
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Param status query string true "线路状态,1.mxtd（主线停电）,2.zz（重载）,3.zxtd（支线停电）,4.pftd（频繁停电）"
// @Param type query string true "类型,1.SubregionArea(子区域),2.SubregionAreaChild(供区)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.PowerLineInfo}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/getPowerLineStatusByMrid [get]
func (ctrl *OperationMonitoringController) getPowerLineStatusByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	status := c.Query("status")
	typeParam := c.Query("type")

	powerLineInfos, err := ctrl.operationMonitoringService.GetPowerLineStatusByMrid(c, mrid, status, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询线路状态数据失败"), nil)
		return
	}

	if len(powerLineInfos) == 0 {
		response.WriteYfkResponse(c, nil, []dataquery_api.PowerLineInfo{})
		return
	}

	response.WriteYfkResponse(c, nil, powerLineInfos)
}

// getOffPowerUserByMrid 通过子区域mrid获取用户停电数据详情
// @Summary 通过子区域mrid获取用户停电数据详情
// @Description 通过子区域mrid获取用户停电数据详情
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Param type query string true "用户类型,4(特级),5(一级重要),6(二级重要)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.OffPowerUserInfo}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/getOffPowerUserByMrid [get]
func (ctrl *OperationMonitoringController) getOffPowerUserByMrid(c *gin.Context) {
	mrid := c.Query("mrid")
	typeParam := c.Query("type")

	offPowerUserInfos, err := ctrl.operationMonitoringService.GetOffPowerUserByMrid(c, mrid, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询用户停电数据失败"), nil)
		return
	}

	if len(offPowerUserInfos) == 0 {
		response.WriteYfkResponse(c, nil, []dataquery_api.OffPowerUserInfo{})
		return
	}

	response.WriteYfkResponse(c, nil, offPowerUserInfos)
}

// getFeederQualifiedInfo 通过子区域mrid获取线路电压合格率以及详情数据
// @Summary 通过子区域mrid获取线路电压合格率以及详情数据
// @Description 通过子区域mrid获取线路电压合格率以及详情数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.QualifiedInfoVO}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/getFeederQualifiedInfo [get]
func (ctrl *OperationMonitoringController) getFeederQualifiedInfo(c *gin.Context) {
	mrid := c.Query("mrid")

	resultData, err := ctrl.operationMonitoringService.GetFeederQualifiedInfo(c, mrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询线路电压合格率数据失败"), nil)
		return
	}

	response.WriteYfkResponse(c, nil, resultData)
}

// getTransformerQualifiedInfo 通过子区域mrid获取配变电压合格率以及详情数据
// @Summary 通过子区域mrid获取配变电压合格率以及详情数据
// @Description 通过子区域mrid获取配变电压合格率以及详情数据
// @Tags 运行实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "唯一标识"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.QualifiedInfoVO}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /monitor/operation/getTransformerQualifiedInfo [get]
func (ctrl *OperationMonitoringController) getTransformerQualifiedInfo(c *gin.Context) {
	mrid := c.Query("mrid")

	resultData, err := ctrl.operationMonitoringService.GetTransformerQualifiedInfo(c, mrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询配变电压合格率数据失败"), nil)
		return
	}

	response.WriteYfkResponse(c, nil, resultData)
}
