package controller

/**
 * @author wangshuo1
 * @description 故障脏数据清理接口
 * @date 2026/11/16
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type FaultDirtyDataCleanController struct {
	faultDirtyDataCleanService service.FaultDirtyDataCleanService
}

func newFaultDirtyDataCleanController(svc service.FaultDirtyDataCleanService) *FaultDirtyDataCleanController {
	return &FaultDirtyDataCleanController{faultDirtyDataCleanService: svc}
}

func InstallFaultDirtyDataCleanRouter(router *gin.Engine) {
	g := router.Group("/faultDirtyData")
	ctrl := newFaultDirtyDataCleanController(service.NewService().FaultDirtyDataCleanService())

	g.POST("/clean", ctrl.clean)
	g.GET("/preview", ctrl.preview)
}

// clean 清理故障脏数据
// @Summary     清理故障脏数据
// @Description 以 t_fault_recovery_record 为基准，删除 t_operation 中无对应故障记录的操作票，
// @Description 以及 Redis DB1 中后缀 faultId 已失效的key。默认预览模式，需显式传 dryRun=false 才真正删除。
// @Tags        故障脏数据清理
// @Accept      json
// @Produce     json
// @Param       body body api.FaultDirtyDataCleanReqDTO false "清理参数（不传则默认预览全部）"
// @Success     200 {object} core.Response{data=api.FaultDirtyDataCleanRespDTO} "清理成功"
// @Router      /faultDirtyData/clean [post]
func (c *FaultDirtyDataCleanController) clean(ctx *gin.Context) {
	if c.faultDirtyDataCleanService == nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "脏数据清理服务初始化失败"), nil)
		return
	}
	// 请求体可选：不传 body 时按默认（预览模式、清理全部）执行
	var req api.FaultDirtyDataCleanReqDTO
	if ctx.Request != nil && ctx.Request.ContentLength > 0 {
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			response.WriteDasResponse(ctx, err, nil)
			return
		}
	}
	result, err := c.faultDirtyDataCleanService.Clean(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// preview 预览故障脏数据（只统计不删除）
// @Summary     预览故障脏数据
// @Description 统计 t_operation 与 Redis DB1 中的脏数据，不执行任何删除，用于清理前确认。
// @Tags        故障脏数据清理
// @Produce     json
// @Success     200 {object} core.Response{data=api.FaultDirtyDataCleanRespDTO} "预览成功"
// @Router      /faultDirtyData/preview [get]
func (c *FaultDirtyDataCleanController) preview(ctx *gin.Context) {
	if c.faultDirtyDataCleanService == nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "脏数据清理服务初始化失败"), nil)
		return
	}
	dryRun := true
	req := api.FaultDirtyDataCleanReqDTO{DryRun: &dryRun}
	result, err := c.faultDirtyDataCleanService.Clean(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
