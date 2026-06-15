package controller

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 11:48
 * @desc 故障记录处理
 * @version 1.0
 */

type FaultProcessRecordController struct {
	faultProcessRecordService service.FaultProcessRecordService
}

func newFaultProcessRecordController(faultProcessRecordService service.FaultProcessRecordService) *FaultProcessRecordController {
	return &FaultProcessRecordController{faultProcessRecordService: faultProcessRecordService}
}

func InstallFaultProcessRecordRouter(router *gin.Engine) {
	g := router.Group("/faultProcessRecord")
	faultProcessRecordCtrl := newFaultProcessRecordController(service.NewService().FaultProcessRecordService())

	//注册 POST 路由，保存控制参数配置
	g.POST("/queryFaultStageRecord", faultProcessRecordCtrl.queryFaultStageRecord)
	g.POST("/loadTransferAnalysis", faultProcessRecordCtrl.loadTransferAnalysis)
	g.POST("/getOperationTicketSequence", faultProcessRecordCtrl.getOperationTicketSequence)
	g.POST("/confirmScheme", faultProcessRecordCtrl.confirmScheme)
	g.POST("/executeSchemeOne", faultProcessRecordCtrl.executeSchemeOne)
	g.POST("/executeScheme", faultProcessRecordCtrl.executeScheme)
	g.POST("/releaseFaultInterval", faultProcessRecordCtrl.releaseFaultInterval)
	g.POST("/faultIsolation", faultProcessRecordCtrl.faultIsolation)
	g.POST("/faultRecovery", faultProcessRecordCtrl.faultRecovery)
	g.GET("/monitor", faultProcessRecordCtrl.monitor)
	g.GET("/loadTransfer", faultProcessRecordCtrl.loadTransfer)

}

// RegisterRoutes 注册路由
func (c *FaultProcessRecordController) RegisterRoutes(r *gin.Engine) {
	g := r.Group("/faultProcessRecord")
	{
		g.POST("/loadTransferAnalysis", c.loadTransferAnalysis)
		g.POST("/queryFaultStageRecord", c.queryFaultStageRecord)
		g.POST("/getOperationTicketSequence", c.getOperationTicketSequence)
		g.POST("/confirmScheme", c.confirmScheme)
		g.POST("/executeSchemeOne", c.executeSchemeOne)
		g.POST("/executeScheme", c.executeScheme)
		g.POST("/releaseFaultInterval", c.releaseFaultInterval)
		g.POST("/faultIsolation", c.faultIsolation)
		g.POST("/faultRecovery", c.faultRecovery)
		g.POST("/loadTransfer", c.loadTransfer)

	}
}

// queryFaultStageRecord 获取故障可视化过程
// @Summary     获取故障可视化过程
// @Description 根据故障ID查询故障可视化监视信息
// @Tags        故障处理详细记录
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse{data=api.FaultMonitorRespDTO}
// @Router      /faultProcessRecord/queryFaultStageRecord [post]
func (c *FaultProcessRecordController) queryFaultStageRecord(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := c.faultProcessRecordService.QueryFaultStageRecord(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// loadTransferAnalysis 转供方案分析
// @Summary     转供方案分析
// @Description 根据故障ID分析负荷转供方案
// @Tags        故障处理详细记录
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse{data=[]api.LoadTransferAnalysisDTO}
// @Router      /faultProcessRecord/loadTransferAnalysis [post]
func (c *FaultProcessRecordController) loadTransferAnalysis(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.faultProcessRecordService.LoadTransferAnalysis(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getOperationTicketSequence 操作票序列返回
// @Summary     操作票序列返回
// @Description 根据故障ID获取操作票序列
// @Tags        故障处理详细记录
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse{data=[]api.Operation}
// @Router      /faultProcessRecord/getOperationTicketSequence [post]
func (c *FaultProcessRecordController) getOperationTicketSequence(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.faultProcessRecordService.GetOperationTicketSequence(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// confirmScheme 方案确认
// @Summary     方案确认
// @Description 确认负荷转供方案
// @Tags        故障处理详细记录
// @Accept      JSON
// @Produce     JSON
// @Param       body []api.LoadTransferAnalysisDTO true "转供方案"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/confirmScheme [post]
func (c *FaultProcessRecordController) confirmScheme(ctx *gin.Context) {

	var loadTransferAnalysisDTOList []api.LoadTransferAnalysisDTO
	_ = ctx.ShouldBindJSON(&loadTransferAnalysisDTOList)

	if loadTransferAnalysisDTOList == nil {
		log.Error("方案确认请求体为空")
		response.WriteDasResponse(ctx, nil, "方案确认请求体为空")
		return
	}
	result, err := c.faultProcessRecordService.ConfirmScheme(ctx, loadTransferAnalysisDTOList)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}

	response.WriteDasResponse(ctx, nil, result)

}

// executeSchemeOne 方案执行1单步
// @Summary     方案执行1单步
// @Description 单步执行操作票方案
// @Tags        单步执行操作票方案
// @Accept      JSON
// @Produce     JSON
// @Param       body *api.Operation true "单步执行操作票方案"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/executeSchemeOne [post]
func (c *FaultProcessRecordController) executeSchemeOne(ctx *gin.Context) {
	var operation api.Operation

	if err := ctx.ShouldBindJSON(&operation); err != nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := c.faultProcessRecordService.ExecuteSchemeOne(ctx, operation)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// executeScheme 顺序执行操作票方案
// @Summary     顺序执行操作票方案
// @Description 顺序执行操作票方案
// @Tags        顺序执行操作票方案
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id" executeMethod query string true "执行方案"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/executeScheme [post]
func (c *FaultProcessRecordController) executeScheme(ctx *gin.Context) {

	var req struct {
		FaultId       string `json:"faultId"`
		ExecuteMethod int    `json:"executeMethod"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.faultProcessRecordService.ExecuteScheme(ctx, req.FaultId, req.ExecuteMethod)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// releaseFaultInterval 解除故障区间
// @Summary     解除故障区间
// @Description 解除故障区间
// @Tags        解除故障区间
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/releaseFaultInterval [post]
func (c *FaultProcessRecordController) releaseFaultInterval(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	err := c.faultProcessRecordService.ReleaseFaultInterval(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// faultIsolation 隔离故障
// @Summary     隔离故障
// @Description 隔离故障
// @Tags        隔离故障
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/faultIsolation [post]
func (c *FaultProcessRecordController) faultIsolation(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	err := c.faultProcessRecordService.FaultIsolation(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// faultRecovery 故障恢复
// @Summary     恢复故障前状态
// @Description 恢复故障前状态
// @Tags        恢复故障前状态
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/faultRecovery [post]
func (c *FaultProcessRecordController) faultRecovery(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	err := c.faultProcessRecordService.FaultRecovery(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// monitor 自愈记录监视
// @Summary     自愈记录监视
// @Description 自愈记录监视
// @Tags        自愈记录监视
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/monitor [get]
func (c *FaultProcessRecordController) monitor(ctx *gin.Context) {
	FaultId := ctx.Query("faultId")

	res, err := c.faultProcessRecordService.Monitor(ctx, FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, res)
}

// loadTransfer 负荷转供
// @Summary     计算负荷转供
// @Description 计算负荷转供
// @Tags        计算负荷转供
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障Id"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/loadTransfer [post]
func (c *FaultProcessRecordController) loadTransfer(ctx *gin.Context) {
	var req struct {
		FaultId string `json:"faultId"`
	}
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	err := c.faultProcessRecordService.LoadTransfer(ctx, req.FaultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}
