package controller

import (
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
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

}

// RegisterRoutes 注册路由
func (c *FaultProcessRecordController) RegisterRoutes(r *gin.Engine) {
	g := r.Group("/faultProcessRecord")
	{
		//g.GET("/list", c.list)
		g.POST("/loadTransferAnalysis", c.loadTransferAnalysis)
		g.POST("/queryFaultStageRecord", c.queryFaultStageRecord)
		g.POST("/getOperationTicketSequence", c.getOperationTicketSequence)
		//g.POST("/releaseFaultInterval", c.releaseFaultInterval)
		//g.POST("/faultIsolation", c.faultIsolation)
		//g.POST("/faultRecovery", c.faultRecovery)
		//g.POST("/getOperationTicketSequence", c.getOperationTicketSequence)
		//g.POST("/confirmScheme", c.confirmScheme)
		//g.POST("/executeScheme", c.executeScheme)
		//g.POST("/executeSchemeOne", c.executeSchemeOne)
		//g.POST("/loadTransfer", c.loadTransfer)
	}
}

// list 获取故障处理详细记录列表
// @Summary     获取故障处理详细记录列表
// @Description 根据故障ID获取故障处理详细记录列表
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response{data=[]vo.FaultProcessRecordVO}
// @Router      /faultProcessRecord/list [get]
//func (c *FaultProcessRecordController) list(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	data, err := c.faultProcessRecordService.List(ctx, faultId)
//	if err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.SuccessData(ctx, data)
//}

// queryFaultStageRecord 获取故障可视化过程
// @Summary     获取故障可视化过程
// @Description 根据故障ID查询故障可视化监视信息
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response{data=dto.FaultMonitorRespDTO}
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
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response{data=[]dto.LoadTransferAnalysisDTO}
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
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response{data=[]model.Operation}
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

// releaseFaultInterval 解除故障区间
// @Summary     解除故障区间
// @Description 根据故障ID解除故障区间
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/releaseFaultInterval [post]
//func (c *FaultProcessRecordController) releaseFaultInterval(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	if err := c.faultProcessRecordService.ReleaseFaultInterval(ctx, faultId); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// faultIsolation 故障隔离
// @Summary     故障隔离
// @Description 根据故障ID执行故障隔离
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/faultIsolation [post]
//func (c *FaultProcessRecordController) faultIsolation(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	if err := c.faultProcessRecordService.FaultIsolation(ctx, faultId); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// faultRecovery 故障恢复
// @Summary     故障恢复
// @Description 根据故障ID执行故障恢复
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/faultRecovery [post]
//func (c *FaultProcessRecordController) faultRecovery(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	if err := c.faultProcessRecordService.FaultRecovery(ctx, faultId); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// confirmScheme 方案确认
// @Summary     方案确认
// @Description 确认负荷转供方案
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       body body []dto.LoadTransferAnalysisDTO true "转供方案"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/confirmScheme [post]
//func (c *FaultProcessRecordController) confirmScheme(ctx *gin.Context) {
//	var req []*dto.LoadTransferAnalysisDTO
//	if err := ctx.ShouldBindJSON(&req); err != nil {
//		core.Fail(ctx, "请求体不能为空")
//		return
//	}
//
//	if err := c.faultProcessRecordService.ConfirmScheme(ctx, req); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// executeScheme 方案执行
// @Summary     方案执行 1单步 2顺序 3并发
// @Description 根据故障ID和执行方式执行转供方案
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       executeMethod query int true "执行方式 1单步 2顺序 3并发"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/executeScheme [post]
//func (c *FaultProcessRecordController) executeScheme(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	executeMethod := ctx.DefaultQuery("executeMethod", "0")
//	method := 0
//	fmt.Sscanf(executeMethod, "%d", &method)
//
//	if err := c.faultProcessRecordService.ExecuteScheme(ctx, faultId, method); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// executeSchemeOne 单步执行
// @Summary     单步执行方案
// @Description 单步执行操作
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       body body dto.Operation true "操作信息"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/executeSchemeOne [post]
//func (c *FaultProcessRecordController) executeSchemeOne(ctx *gin.Context) {
//	var op *dto.Operation
//	if err := ctx.ShouldBindJSON(&op); err != nil {
//		core.Fail(ctx, "参数错误")
//		return
//	}
//
//	if err := c.faultProcessRecordService.ExecuteSchemeOne(ctx, op); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}

// loadTransfer 负荷转供
// @Summary     负荷转供
// @Description 根据故障ID执行负荷转供
// @Tags        故障处理详细记录
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} core.Response
// @Router      /faultProcessRecord/loadTransfer [post]
//func (c *FaultProcessRecordController) loadTransfer(ctx *gin.Context) {
//	faultId := strings.TrimSpace(ctx.Query("faultId"))
//	if err := c.faultProcessRecordService.LoadTransfer(ctx, faultId); err != nil {
//		core.Fail(ctx, err.Error())
//		return
//	}
//	core.Success(ctx)
//}
