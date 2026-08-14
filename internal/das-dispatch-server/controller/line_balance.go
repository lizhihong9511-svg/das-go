package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// LineBalanceController 馈线主动平衡控制器
type LineBalanceController struct {
	lineBalanceService           service.LineBalanceService
	switchEquipmentStatusService service.SwitchEquipmentStatusService
}

// InstallLineBalanceRouter 注册馈线主动平衡路由
func InstallLineBalanceRouter(router *gin.Engine) {
	g := router.Group("/lineBalance")
	ctrl := newLineBalanceController(service.NewService().LineBalanceService())
	g.POST("/mockLineBalance", ctrl.MockLineBalance)
	g.POST("/mockLineBalancePlus", ctrl.MockLineBalancePlus)
	g.GET("/getLineLastParam", ctrl.GetLineLastParam)
	g.POST("/pageLineBalanceLog", ctrl.PageLineBalanceLog)
	g.POST("/sendLbYkCmd", ctrl.SendLbYkCmd)
	g.POST("/getSwitchEquipmentStatus", ctrl.GetSwitchEquipmentStatus)
	g.POST("/clearMockData", ctrl.ClearMockData)
}

// newLineBalanceController 创建控制器
func newLineBalanceController(svc service.LineBalanceService) *LineBalanceController {
	return &LineBalanceController{
		lineBalanceService:           svc,
		switchEquipmentStatusService: service.NewService().SwitchEquipmentStatusService(),
	}
}

// MockLineBalance godoc
// @Summary     模拟馈线主动平衡调试
// @Description 模拟馈线主动平衡调试
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       vo body api.MockLineBalanceVO true "模拟调试参数"
// @Success     200 {object} response.ApiResult "调试成功"
// @Router      /lineBalance/mockLineBalance [post]
func (c *LineBalanceController) MockLineBalance(ctx *gin.Context) {
	var vo api.MockLineBalanceVO
	if err := ctx.ShouldBindJSON(&vo); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.lineBalanceService.MockLineBalance(ctx, &vo)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// MockLineBalancePlus godoc
// @Summary     模拟馈线主动平衡调试Plus
// @Description 模拟馈线主动平衡调试Plus
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       vo body api.MockPowerVO true "模拟功率注入参数"
// @Success     200 {object} response.ApiResult{data=boolean} "调试成功"
// @Router      /lineBalance/mockLineBalancePlus [post]
func (c *LineBalanceController) MockLineBalancePlus(ctx *gin.Context) {
	var vo api.MockPowerVO
	if err := ctx.ShouldBindJSON(&vo); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.lineBalanceService.MockLineBalancePlus(ctx, &vo)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// GetLineLastParam godoc
// @Summary     查询馈线最新的主动平衡参数
// @Description 查询馈线最新的主动平衡参数
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       feederId query string true "馈线ID"
// @Success     200 {object} response.ApiResult{data=api.LineBalanceParamVo} "查询成功"
// @Router      /lineBalance/getLineLastParam [get]
func (c *LineBalanceController) GetLineLastParam(ctx *gin.Context) {
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.FailWithMessage(ctx, 400, "馈线ID不能为空")
		return
	}

	result, err := c.lineBalanceService.GetLineLastParam(ctx, feederId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// PageLineBalanceLog godoc
// @Summary     馈线主动平衡-分页列表
// @Description 分页查询馈线主动平衡日志
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       query body api.LineBalanceLogQuery true "分页查询参数"
// @Success     200 {object} response.ApiResult{data=api.LineBalanceLogPageResult} "查询成功"
// @Router      /lineBalance/pageLineBalanceLog [post]
func (c *LineBalanceController) PageLineBalanceLog(ctx *gin.Context) {
	var query api.LineBalanceLogQuery
	if err := ctx.ShouldBindJSON(&query); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	// 设置默认分页参数
	if query.PageIndex <= 0 {
		query.PageIndex = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	result, err := c.switchEquipmentStatusService.PageLineBalanceLog(ctx, &query)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// SendLbYkCmd godoc
// @Summary     馈线平衡调控命令下发
// @Description 根据管理ID下发馈线平衡调控命令
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       param body api.LbYkCmdParamVO true "调控命令参数"
// @Success     200 {object} response.ApiResult{data=bool} "下发成功"
// @Router      /lineBalance/sendLbYkCmd [post]
func (c *LineBalanceController) SendLbYkCmd(ctx *gin.Context) {
	var param api.LbYkCmdParamVO
	if err := ctx.ShouldBindJSON(&param); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.lineBalanceService.SendLbYkCmd(ctx, &param)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// GetSwitchEquipmentStatus godoc
// @Summary     获取馈线主动平衡-开关的状态
// @Description 获取馈线主动平衡-开关的状态
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       query body api.SwitchEquipmentStatusQueryVO true "查询参数"
// @Success     200 {object} response.ApiResult{data=[]api.SwitchEquipmentStatus} "查询成功"
// @Router      /lineBalance/getSwitchEquipmentStatus [post]
func (c *LineBalanceController) GetSwitchEquipmentStatus(ctx *gin.Context) {
	var queryVO api.SwitchEquipmentStatusQueryVO
	if err := ctx.ShouldBindJSON(&queryVO); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.switchEquipmentStatusService.GetSwitchEquipmentStatus(ctx, &queryVO)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// ClearMockData godoc
// @Summary     清除模拟数据
// @Description 清除本地缓存和线程本地变量中的模拟数据
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       vo body api.ClearMockDataVO true "清除模拟数据参数"
// @Success     200 {object} response.ApiResult{data=bool} "清除成功"
// @Router      /lineBalance/clearMockData [post]
func (c *LineBalanceController) ClearMockData(ctx *gin.Context) {
	var vo api.ClearMockDataVO
	if err := ctx.ShouldBindJSON(&vo); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.lineBalanceService.ClearMockData(ctx, &vo)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}
