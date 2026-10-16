package controller

/**
 * @author yangdingming
 * @description 馈线自动化接口
 * @date 2024/7/23 11:36
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type FeederAutomationController struct {
	feederAutomationService service.FeederAutomationService
}

func newFeederAutomationController(
	feederAutomationService service.FeederAutomationService) *FeederAutomationController {
	return &FeederAutomationController{
		feederAutomationService: feederAutomationService,
	}
}

func InstallFeederAutomationRouter(router *gin.Engine) {
	g := router.Group("/feeder")
	ctrl := newFeederAutomationController(service.NewService().FeederAutomationService())

	g.GET("/faultSimulation", ctrl.faultSimulation)
	g.GET("/monitor", ctrl.monitor)

	// 以下方法暂未转换，保留注释以备后续实现
	// g.GET("/simulation", ctrl.simulation)
	// g.GET("/faultSimulationLogInfo", ctrl.faultSimulationLogInfo)
	// g.GET("/faultSimulationLogInfoByFaultId", ctrl.faultSimulationLogInfoByFaultId)
	// g.GET("/faultLogInfoByFaultId", ctrl.faultLogInfoByFaultId)
	// g.GET("/getFaultEventDetail", ctrl.getFaultEventDetail)
	// g.GET("/getTransferSwitches", ctrl.getTransferSwitches)
	// g.GET("/getFaultLogByFaultId", ctrl.getFaultLogByFaultId)
	// g.GET("/getSimulationFaultLogByFaultId", ctrl.getSimulationFaultLogByFaultId)
	// g.GET("/driveWithEquipment", ctrl.driveWithEquipment)
	// g.GET("/queryFaultRecoveryStrategy", ctrl.queryFaultRecoveryStrategy)
	// g.GET("/queryFaultRecoveryStrategySimplify", ctrl.queryFaultRecoveryStrategySimplify)
	// g.GET("/create", ctrl.create)
	// g.GET("/createFault", ctrl.createFault)
	// g.GET("/monitorTrigger", ctrl.monitorTrigger)
	// g.GET("/monitorDriveWithEquipment", ctrl.monitordriveWithEquipment)
}

// faultSimulation 故障模拟
// @Summary     故障模拟
// @Description 根据拓扑图ID和设备ID进行故障模拟
// @Tags        馈线自动化
// @Accept      json
// @Produce     json
// @Param       graphId  query string true "拓扑图ID"
// @Param       deviceId query string true "设备ID"
// @Success     200 {object} core.Response{data=api.SimulationRespDTO}
// @Router      /feeder/faultSimulation [get]
func (c *FeederAutomationController) faultSimulation(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	deviceId := ctx.Query("deviceId")
	result, err := c.feederAutomationService.FaultSimulation(ctx, graphId, deviceId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// monitor 自愈记录监视
// @Summary     自愈记录监视
// @Description 根据故障ID查询自愈记录监视信息
// @Tags        馈线自动化
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障ID"
// @Success     200 {object} response.DasResponse{data=api.FaultMonitorRespDTO}
// @Router      /feeder/monitor [get]
func (c *FeederAutomationController) monitor(ctx *gin.Context) {
	faultId := ctx.Query("faultId")

	res, err := c.feederAutomationService.Monitor(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, res)
}

// 以下方法暂未转换，保留方法签名注释以备后续实现：

// simulation 故障模拟（简化版，通过单一ID）
// func (c *FeederAutomationController) simulation(ctx *gin.Context) {
// 	id := ctx.Query("id")
// 	result, err := c.feederAutomationService.Simulation(ctx, id)
// }

// faultSimulationLogInfo 故障模拟日志记录
// func (c *FeederAutomationController) faultSimulationLogInfo(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	deviceId := ctx.Query("deviceId")
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.FaultSimulationLogInfo(ctx, graphId, deviceId, faultId)
// }

// faultSimulationLogInfoByFaultId 故障模拟日志记录通过ID查询
// func (c *FeederAutomationController) faultSimulationLogInfoByFaultId(ctx *gin.Context) {
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.FaultSimulationLogInfoByFaultId(ctx, faultId)
// }

// faultLogInfoByFaultId 故障自愈动作分析报告记录通过ID查询
// func (c *FeederAutomationController) faultLogInfoByFaultId(ctx *gin.Context) {
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.FaultLogInfoByFaultId(ctx, faultId)
// }

// getFaultEventDetail 故障事件详情--事件查询专用
// func (c *FeederAutomationController) getFaultEventDetail(ctx *gin.Context) {
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.GetFaultEventDetail(ctx, faultId)
// }

// getTransferSwitches 获取负荷转供区间内所有的开关
// func (c *FeederAutomationController) getTransferSwitches(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	// var associationSwitch []api.AssociationSwitchVO
// 	// result, err := c.feederAutomationService.GetTransferSwitches(ctx, graphId, associationSwitch)
// }

// getFaultLogByFaultId 获取真实故障的日志信息
// func (c *FeederAutomationController) getFaultLogByFaultId(ctx *gin.Context) {
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.GetFaultLogByFaultId(ctx, faultId)
// }

// getSimulationFaultLogByFaultId 获取模拟故障的日志信息
// func (c *FeederAutomationController) getSimulationFaultLogByFaultId(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	deviceId := ctx.Query("deviceId")
// 	result, err := c.feederAutomationService.GetSimulationFaultLogByFaultId(ctx, graphId, deviceId)
// }

// driveWithEquipment 带线设备传动
// func (c *FeederAutomationController) driveWithEquipment(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	deviceId := ctx.Query("deviceId")
// 	result, err := c.feederAutomationService.DriveWithEquipment(ctx, graphId, deviceId)
// }

// queryFaultRecoveryStrategy 故障自愈总览
// func (c *FeederAutomationController) queryFaultRecoveryStrategy(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	result, err := c.feederAutomationService.QueryFaultRecoveryStrategy(ctx, graphId)
// }

// queryFaultRecoveryStrategySimplify 故障自愈总览简化版
// func (c *FeederAutomationController) queryFaultRecoveryStrategySimplify(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	result, err := c.feederAutomationService.QueryFaultRecoveryStrategySimplify(ctx, graphId)
// }

// create 创建自愈记录
// func (c *FeederAutomationController) create(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	lineId := ctx.Query("lineId")
// 	result, err := c.faultRecoveryRecordService.Create(ctx, graphId, lineId)
// }

// createFault 创建自愈记录（故障版）
// func (c *FeederAutomationController) createFault(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	feederId := ctx.Query("feederId")
// 	deviceId := ctx.Query("deviceId")
// 	result, err := c.faultRecoveryRecordService.CreateFault(ctx, graphId, feederId, deviceId)
// }

// monitorTrigger 自愈过程监视触发
// func (c *FeederAutomationController) monitorTrigger(ctx *gin.Context) {
// 	graphId := ctx.Query("graphId")
// 	lineId := ctx.Query("lineId")
// 	faultId := ctx.Query("faultId")
// 	result, err := c.feederAutomationService.MonitorTrigger(ctx, graphId, lineId, faultId)
// }

// monitor 自愈记录监视
// func (c *FeederAutomationController) monitor(ctx *gin.Context) {
// 	faultId := ctx.Query("faultId")
// 	region := ctx.GetHeader("Region")
// 	result, err := c.faultRecoveryRecordService.Monitor(ctx, faultId, region)
// }

// monitordriveWithEquipment 带线设备传动过程监视触发
// func (c *FeederAutomationController) monitordriveWithEquipment(ctx *gin.Context) {
// 	var faultDriveVO api.FaultDriveVO
// 	// if err := ctx.ShouldBindJSON(&faultDriveVO); err != nil { ... }
// 	result, err := c.feederAutomationService.MonitordriveWithEquipment(ctx, faultDriveVO)
// }
