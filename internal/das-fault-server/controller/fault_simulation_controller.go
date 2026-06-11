package controller

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/26 13:45
* @description:  故障模拟
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type FaultSimulationController struct {
	faultSimulationRecordService service.FaultSimulationRecordService
}

func newFaultSimulationController(faultSimulationRecordService service.FaultSimulationRecordService) *FaultSimulationController {
	return &FaultSimulationController{faultSimulationRecordService: faultSimulationRecordService}
}

func InstallFaultSimulationRouter(router *gin.Engine) {
	g := router.Group("/newSimulation")
	faultSimulationCtrl := newFaultSimulationController(service.NewService().FaultSimulationRecordService())
	g.POST("/saveFaultSimulationScheme", faultSimulationCtrl.saveFaultSimulationScheme)
	g.POST("/updateFaultSimulationScheme", faultSimulationCtrl.updateFaultSimulationScheme)
}

func (c *FaultSimulationController) RegisterRoutes(r *gin.Engine) {
	g := r.Group("/newSimulation")
	{
		g.POST("/saveFaultSimulationScheme", c.saveFaultSimulationScheme)
		g.POST("/updateFaultSimulationScheme", c.updateFaultSimulationScheme)
	}
}

func (c *FaultSimulationController) saveFaultSimulationScheme(ctx *gin.Context) {
	var req api.GraphInfoVO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := c.faultSimulationRecordService.SaveFaultSimulationScheme(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func (c *FaultSimulationController) updateFaultSimulationScheme(ctx *gin.Context) {
	var req api.OperationInfoVO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := c.faultSimulationRecordService.UpdateFaultSimulationScheme(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
