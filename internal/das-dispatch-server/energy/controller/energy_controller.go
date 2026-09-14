package controller

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/optimizer"
	energyService "git.utapp.cn/das-go/internal/das-dispatch-server/energy/service"
	dispatchService "git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// EnergyController 能源调控控制器
type EnergyController struct {
	regulationService energyService.RegulationService
	optimizer         *optimizer.UnifiedOptimizer
}

// newEnergyController 创建能源调控控制器
func newEnergyController(regulationService energyService.RegulationService, optimizer *optimizer.UnifiedOptimizer) *EnergyController {
	return &EnergyController{
		regulationService: regulationService,
		optimizer:         optimizer,
	}
}

// InstallEnergyRouter 注册能源调控路由
func InstallEnergyRouter(router *gin.Engine) {
	svc := dispatchService.NewService()
	regulationSvc := svc.RegulationService()
	// 创建优化器
	opt := optimizer.NewUnifiedOptimizer()
	// 设置策略加载函数：从yfk客户端获取策略并转换
	opt.SetStrategyLoader(func(areaId string) []*optimizer.TimePeriodStrategy {
		list, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().StrategyList(context.TODO(), areaId)
		if err != nil || len(list) == 0 {
			return nil
		}
		var result []*optimizer.TimePeriodStrategy
		for _, item := range list {
			strategy := optimizer.ConvertToTimePeriodStrategy(item)
			if strategy != nil {
				result = append(result, strategy)
			}
		}
		return result
	})
	ctrl := newEnergyController(regulationSvc, opt)
	g := router.Group("/energy")
	{
		g.POST("/getSimulationResult", ctrl.GetSimulationResult)
		g.POST("/regulate", ctrl.Regulate)
	}
}

// GetSimulationResult
// @Summary     能源优化模拟
// @Description 根据负荷和光伏数据执行能源优化模拟
// @Tags        能源调控
// @Accept      json
// @Produce     json
// @Param       dto body api.SimulationReqDTO true "模拟请求参数"
// @Success     200 {object} response.ApiResult{data=api.SimulationRspDTO} "模拟成功"
// @Router      /energy/getSimulationResult [post]
func (c *EnergyController) GetSimulationResult(ctx *gin.Context) {
	var dto api.SimulationReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	if c.optimizer == nil {
		response.FailWithMessage(ctx, 500, "优化器未初始化")
		return
	}

	result := c.optimizer.SimulateAndOptimize(&dto)
	response.OkWithData(ctx, result)
}

// Regulate godoc
// @Summary     手动触发能源调控
// @Description 手动执行一次能源调控任务
// @Tags        能源调控
// @Accept      json
// @Produce     json
// @Success     200 {object} response.ApiResult "调控任务已触发"
// @Router      /energy/regulate [post]
func (c *EnergyController) Regulate(ctx *gin.Context) {
	if c.regulationService == nil {
		response.FailWithMessage(ctx, 500, "调控服务未初始化")
		return
	}

	if err := c.regulationService.RegulateEnergy(ctx); err != nil {
		response.FailWithMessage(ctx, 500, err.Error())
		return
	}

	response.OkWithMessage(ctx, "调控任务已触发")
}
