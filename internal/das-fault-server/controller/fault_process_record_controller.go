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

}

// RegisterRoutes 注册路由
func (c *FaultProcessRecordController) RegisterRoutes(r *gin.Engine) {
	g := r.Group("/faultProcessRecord")
	{
		g.POST("/loadTransferAnalysis", c.loadTransferAnalysis)
		g.POST("/queryFaultStageRecord", c.queryFaultStageRecord)
		g.POST("/getOperationTicketSequence", c.getOperationTicketSequence)
		g.POST("/confirmScheme", c.confirmScheme)

	}
}

// queryFaultStageRecord 获取故障可视化过程
// @Summary     获取故障可视化过程
// @Description 根据故障ID查询故障可视化监视信息
// @Tags        故障处理详细记录
// @Accept      JSON
// @Produce     JSON
// @Param       faultId query string true "故障ID"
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
// @Param       faultId query string true "故障ID"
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
// @Param       faultId query string true "故障ID"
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
		log.Error("方案确认请求体为空，faultId: {}")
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
