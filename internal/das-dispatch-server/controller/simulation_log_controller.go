package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

// SimulationLogController 仿真记录控制器
type SimulationLogController struct {
	simulationLogService service.SimulationLogService
}

// InstallSimulationLogRouter 注册仿真记录路由
func InstallSimulationLogRouter(router *gin.Engine) {
	g := router.Group("/simulation/log")
	ctrl := newSimulationLogController(service.NewService().SimulationLogService())
	g.GET("/getSimulationLogList", ctrl.GetSimulationLogList)
	g.GET("/querySimulationLogPage", ctrl.QuerySimulationLogPage)
	g.GET("/querySimulationAssessPage", ctrl.QuerySimulationAssessPage)
	g.GET("/saveSimulationLog", ctrl.SaveSimulationLog)
	g.POST("/saveSimulationLogPlus", ctrl.SaveSimulationLogPlus)
	g.GET("/queryStatisticsLog", ctrl.QueryStatisticsLog)
	g.POST("/calcPowerFlow", ctrl.CalcPowerFlow)
	g.POST("/calcHostCapacity", ctrl.CalcHostCapacity)
}

// newSimulationLogController 创建控制器
func newSimulationLogController(svc service.SimulationLogService) *SimulationLogController {
	return &SimulationLogController{simulationLogService: svc}
}

// GetSimulationLogList godoc
// @Summary     查询指定线路仿真记录
// @Description 查询指定线路仿真记录
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       feederId     query string true  "馈线id"
// @Param       simulateTime query string false "时间"
// @Param       type         query string false "类型（STAGE/RESULT）"
// @Success     200 {object} response.ApiResult{data=[]api.SimulationLog} "查询成功"
// @Router      /simulation/log/getSimulationLogList [get]
func (c *SimulationLogController) GetSimulationLogList(ctx *gin.Context) {
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.FailWithMessage(ctx, 400, "馈线id不能为空")
		return
	}
	simulateTime := ctx.Query("simulateTime")
	var mockType enums.MockTypeEnum
	if t := ctx.Query("type"); t != "" {
		mockType = enums.MockTypeEnum(t)
	}

	result, err := c.simulationLogService.GetSimulationLogList(ctx, feederId, simulateTime, mockType)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// QuerySimulationLogPage godoc
// @Summary     分页查询仿真结果列表
// @Description 分页查询仿真结果列表
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       pageIndex     query int    true  "分页索引"
// @Param       pageSize      query int    true  "每页显示数量"
// @Param       feederId      query string true  "馈线id"
// @Param       simulateTime  query string false "时间"
// @Param       mockId        query string false "模拟id"
// @Param       equipmentName query string false "设备名称"
// @Param       type          query string false "类型（STAGE/RESULT）"
// @Success     200 {object} response.ApiResult{data=api.SimulationLogPageResult} "查询成功"
// @Router      /simulation/log/querySimulationLogPage [get]
func (c *SimulationLogController) QuerySimulationLogPage(ctx *gin.Context) {
	pageIndex, _ := strconv.Atoi(ctx.Query("pageIndex"))
	if pageIndex <= 0 {
		pageIndex = 1
	}
	pageSize, _ := strconv.Atoi(ctx.Query("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.FailWithMessage(ctx, 400, "馈线id不能为空")
		return
	}
	mockId := ctx.Query("mockId")
	simulateTime := ctx.Query("simulateTime")
	equipmentName := ctx.Query("equipmentName")
	var mockType enums.MockTypeEnum
	if t := ctx.Query("type"); t != "" {
		mockType = enums.MockTypeEnum(t)
	}

	result, err := c.simulationLogService.QuerySimulationLogPage(ctx, pageIndex, pageSize, feederId, mockId, simulateTime, equipmentName, mockType)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// QuerySimulationAssessPage godoc
// @Summary     分页查询仿真评估列表
// @Description 分页查询仿真评估列表
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       pageIndex     query int    true  "分页索引"
// @Param       pageSize      query int    true  "每页显示数量"
// @Param       feederId      query string true  "馈线id"
// @Param       simulateTime  query string false "时间"
// @Param       mockId        query string false "模拟id"
// @Param       equipmentName query string false "设备名称"
// @Param       type          query string false "类型（STAGE/RESULT）"
// @Success     200 {object} response.ApiResult{data=api.SimulationLogPageResult} "查询成功"
// @Router      /simulation/log/querySimulationAssessPage [get]
func (c *SimulationLogController) QuerySimulationAssessPage(ctx *gin.Context) {
	pageIndex, _ := strconv.Atoi(ctx.Query("pageIndex"))
	if pageIndex <= 0 {
		pageIndex = 1
	}
	pageSize, _ := strconv.Atoi(ctx.Query("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.FailWithMessage(ctx, 400, "馈线id不能为空")
		return
	}
	mockId := ctx.Query("mockId")
	simulateTime := ctx.Query("simulateTime")
	equipmentName := ctx.Query("equipmentName")
	var mockType enums.MockTypeEnum
	if t := ctx.Query("type"); t != "" {
		mockType = enums.MockTypeEnum(t)
	}

	result, err := c.simulationLogService.QuerySimulationAssessPage(ctx, pageIndex, pageSize, feederId, mockId, simulateTime, equipmentName, mockType)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// SaveSimulationLog godoc
// @Summary     保存仿真记录
// @Description 保存仿真记录
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       graphId    query string false "图形id"
// @Param       feederId   query string false "馈线id"
// @Param       mockId     query string false "模拟id"
// @Success     200 {object} response.ApiResult{data=bool} "保存成功"
// @Router      /simulation/log/saveSimulationLog [get]
func (c *SimulationLogController) SaveSimulationLog(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	feederId := ctx.Query("feederId")
	mockId := ctx.Query("mockId")

	result, err := c.simulationLogService.SaveSimulationLog(ctx, graphId, feederId, mockId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// SaveSimulationLogPlus godoc
// @Summary     保存仿真记录Plus
// @Description 保存仿真记录Plus
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       vo body api.MockPowerVO true "模拟功率注入参数"
// @Success     200 {object} response.ApiResult{data=bool} "保存成功"
// @Router      /simulation/log/saveSimulationLogPlus [post]
func (c *SimulationLogController) SaveSimulationLogPlus(ctx *gin.Context) {
	var vo api.MockPowerVO
	if err := ctx.ShouldBindJSON(&vo); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.simulationLogService.SaveSimulationLogPlus(ctx, &vo)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// QueryStatisticsLog godoc
// @Summary     查询仿真记录统计结果
// @Description 查询仿真记录统计结果
// @Tags        仿真记录
// @Accept      json
// @Produce     json
// @Param       feederId     query string true  "馈线id"
// @Param       mockId       query string false "模拟id"
// @Param       simulateTime query string false "时间"
// @Param       type         query string false "类型（STAGE/RESULT）"
// @Success     200 {object} response.ApiResult{data=api.StatisticsLogVO} "查询成功"
// @Router      /simulation/log/queryStatisticsLog [get]
func (c *SimulationLogController) QueryStatisticsLog(ctx *gin.Context) {
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.FailWithMessage(ctx, 400, "馈线id不能为空")
		return
	}
	mockId := ctx.Query("mockId")
	simulateTime := ctx.Query("simulateTime")
	var mockType enums.MockTypeEnum
	if t := ctx.Query("type"); t != "" {
		mockType = enums.MockTypeEnum(t)
	}

	result, err := c.simulationLogService.QueryStatisticsLog(ctx, feederId, mockId, simulateTime, mockType)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

func (c *SimulationLogController) CalcPowerFlow(context *gin.Context) {
	var reqDTO api.CalcReqDTO
	if err := context.ShouldBindBodyWithJSON(&reqDTO); err != nil {
		response.FailWithMessage(context, 400, "参数绑定失败")
		return
	}
	result, err := c.simulationLogService.CalcPowerFlow(context, &reqDTO)
	if err != nil {
		response.Fail(context, err)
		return
	}
	response.OkWithData(context, result)
}

func (c *SimulationLogController) CalcHostCapacity(context *gin.Context) {
	var calcReqHostDTO api.CalcReqHostDTO
	if err := context.ShouldBindBodyWithJSON(&calcReqHostDTO); err != nil {
		response.FailWithMessage(context, 400, "参数绑定失败")
		return
	}
	result, err := c.simulationLogService.CalcHostCapacity(context, &calcReqHostDTO)
	if err != nil {
		response.Fail(context, err)
		return
	}
	response.OkWithData(context, result)
}
