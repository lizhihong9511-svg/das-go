package controller

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/api/auto_balance"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallAutoBalanceRouter 注册自平衡服务路由
func InstallAutoBalanceRouter(router *gin.Engine) {
	g := router.Group("/auto/balance")
	svc, err := service.NewService().AutoBalanceService()
	if err != nil {
		log.Panicf("自平衡服务初始化失败: %v", err)
	}
	autoBalanceCtrl := newAutoBalanceController(svc)

	// 启动指定微网的自平衡服务
	g.GET("/start", autoBalanceCtrl.Start)

	// 停止指定微网的自平衡服务
	g.GET("/stop", autoBalanceCtrl.Stop)

	// 获取指定微网的自平衡状态
	g.GET("/state", autoBalanceCtrl.GetState)

	// 手动触发指定微网的调控周期(用于测试)
	g.GET("/trigger", autoBalanceCtrl.TriggerCycle)

	// 获取指定微网的自平衡实时总览数据
	g.GET("/overview", autoBalanceCtrl.Overview)

	// 分页查询自平衡调控记录
	g.GET("/history", autoBalanceCtrl.QueryHistory)

	// 获取指定微网下全部储能设备的实时状态
	g.GET("/storage-status", autoBalanceCtrl.StorageStatus)
}

// AutoBalanceController 自平衡服务控制器
type AutoBalanceController struct {
	autoBalanceService srv_interface.AutoBalanceService
}

// newAutoBalanceController 创建自平衡控制器实例
func newAutoBalanceController(srv srv_interface.AutoBalanceService) *AutoBalanceController {
	return &AutoBalanceController{
		autoBalanceService: srv,
	}
}

// Start 启动指定微网的自平衡服务
func (c *AutoBalanceController) Start(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	err := c.autoBalanceService.Start(context.Background(), microgridMrid)
	if err != nil {
		response.WriteYfkResponse(ctx, err, nil)
		return
	}

	response.WriteYfkResponse(ctx, nil, nil)
}

// Stop 停止指定微网的自平衡服务
func (c *AutoBalanceController) Stop(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	c.autoBalanceService.Stop(microgridMrid)
	response.WriteYfkResponse(ctx, nil, nil)
}

// GetState 获取指定微网的自平衡状态
func (c *AutoBalanceController) GetState(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	state := c.autoBalanceService.GetState(microgridMrid)
	response.WriteYfkResponse(ctx, nil, gin.H{
		"microgridMrid": microgridMrid,
		"state":         state,
	})
}

// Overview 获取指定微网的自平衡实时总览数据
func (c *AutoBalanceController) Overview(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	overview, err := c.autoBalanceService.GetOverview(microgridMrid)
	if err != nil {
		response.WriteYfkResponse(ctx, err, nil)
		return
	}

	response.WriteYfkResponse(ctx, nil, overview)
}

// TriggerCycle 手动触发指定微网的调控周期
func (c *AutoBalanceController) TriggerCycle(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	c.autoBalanceService.TriggerCycle(microgridMrid)
	response.WriteYfkResponse(ctx, nil, nil)
}

// QueryHistory 分页查询自平衡调控记录
func (c *AutoBalanceController) QueryHistory(ctx *gin.Context) {
	var dto auto_balance.AutoBalanceHistoryQueryDTO
	if err := ctx.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "参数绑定失败: "+err.Error()), nil)
		return
	}

	// 验证必填参数
	if dto.Page <= 0 {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "页码必须大于0"), nil)
		return
	}
	if dto.Size <= 0 || dto.Size > 100 {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "每页记录数必须在1-100之间"), nil)
		return
	}

	result, err := c.autoBalanceService.QueryHistory(ctx, &dto)
	if err != nil {
		response.WriteYfkResponse(ctx, err, nil)
		return
	}

	response.WriteYfkResponse(ctx, nil, result)
}

// StorageStatus 获取指定微网下全部储能设备的实时状态
func (c *AutoBalanceController) StorageStatus(ctx *gin.Context) {
	microgridMrid := ctx.Query("microgridMrid")
	if microgridMrid == "" {
		response.WriteYfkResponse(ctx, errors.WithCode(code.ErrValidation, "微网MRID不能为空"), nil)
		return
	}

	result, err := c.autoBalanceService.GetStorageStatus(microgridMrid)
	if err != nil {
		response.WriteYfkResponse(ctx, err, nil)
		return
	}

	response.WriteYfkResponse(ctx, nil, result)
}
