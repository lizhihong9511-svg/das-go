package controller

import (
	"strconv"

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
	g.POST("/faultIsolation2", faultProcessRecordCtrl.faultIsolation2)
	g.POST("/faultIsolation", faultProcessRecordCtrl.faultIsolation)
	g.POST("/faultRecovery", faultProcessRecordCtrl.faultRecovery)
	g.POST("/loadTransfer", faultProcessRecordCtrl.loadTransfer)

}

// queryFaultStageRecord 获取故障可视化过程
// @Summary     获取故障可视化过程
// @Description 根据故障ID查询故障可视化监视信息
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse{data=api.FaultMonitorRespDTO}
// @Router      /faultProcessRecord/queryFaultStageRecord [post]
func (c *FaultProcessRecordController) queryFaultStageRecord(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}

	result, err := c.faultProcessRecordService.QueryFaultStageRecord(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// loadTransferAnalysis 转供方案分析
// @Summary     转供方案分析
// @Description 根据故障ID分析负荷转供方案
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse{data=[]api.LoadTransferAnalysisDTO}
// @Router      /faultProcessRecord/loadTransferAnalysis [post]
func (c *FaultProcessRecordController) loadTransferAnalysis(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	result, err := c.faultProcessRecordService.LoadTransferAnalysis(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getOperationTicketSequence 操作票序列返回
// @Summary     操作票序列返回
// @Description 根据故障ID获取操作票序列
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse{data=[]api.OperationTicketSequenceVO}
// @Router      /faultProcessRecord/getOperationTicketSequence [post]
func (c *FaultProcessRecordController) getOperationTicketSequence(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	result, err := c.faultProcessRecordService.GetOperationTicketSequence(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// confirmScheme 方案确认
// @Summary     方案确认
// @Description 确认负荷转供方案
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       body body []api.LoadTransferAnalysisDTO true "转供方案列表"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/confirmScheme [post]
func (c *FaultProcessRecordController) confirmScheme(ctx *gin.Context) {

	var loadTransferAnalysisDTOList []api.LoadTransferAnalysisDTO
	_ = ctx.ShouldBindJSON(&loadTransferAnalysisDTOList)

	if loadTransferAnalysisDTOList == nil {
		log.Error("方案确认请求体为空")
		// 返回失败响应
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "请求体不能为空"), nil)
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
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       body body api.Operation true "单步执行操作票方案"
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
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       body body object true "请求参数：faultId,executeMethod"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/executeScheme [post]
func (c *FaultProcessRecordController) executeScheme(ctx *gin.Context) {
	// 优先从 URL query 读取参数，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	executeMethodStr := ctx.Query("executeMethod")
	var executeMethod int
	if executeMethodStr != "" {
		v, err := strconv.Atoi(executeMethodStr)
		if err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, "executeMethod必须为整数: %v", err), nil)
			return
		}
		executeMethod = v
	}

	if faultId == "" || executeMethodStr == "" {
		var req struct {
			FaultId       string `json:"faultId"`
			ExecuteMethod int    `json:"executeMethod"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		if faultId == "" {
			faultId = req.FaultId
		}
		if executeMethodStr == "" {
			executeMethod = req.ExecuteMethod
		}
	}

	result, err := c.faultProcessRecordService.ExecuteScheme(ctx, faultId, executeMethod)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// releaseFaultInterval 解除故障区间
// @Summary     解除故障区间
// @Description 解除故障区间
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/releaseFaultInterval [post]
func (c *FaultProcessRecordController) releaseFaultInterval(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	err := c.faultProcessRecordService.ReleaseFaultInterval(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// faultIsolation 隔离故障2
// @Summary     隔离故障2
// @Description 隔离故障2
// @Tags        故障处理2
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/faultIsolation [post]
func (c *FaultProcessRecordController) faultIsolation2(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	err := c.faultProcessRecordService.FaultIsolation2(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// faultIsolation 隔离故障
// @Summary     隔离故障
// @Description 隔离故障
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/faultIsolation [post]
func (c *FaultProcessRecordController) faultIsolation(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	err := c.faultProcessRecordService.FaultIsolation(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// faultRecovery 故障恢复
// @Summary     恢复故障前状态
// @Description 恢复故障前状态
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       body body object false "请求参数：faultId（query 未传时生效）"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/faultRecovery [post]
func (c *FaultProcessRecordController) faultRecovery(ctx *gin.Context) {
	// 优先从 URL query 读取 faultId，为空时回退从 JSON body 读取
	faultId := ctx.Query("faultId")
	if faultId == "" {
		var req struct {
			FaultId string `json:"faultId"`
		}
		if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
			core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
			return
		}
		faultId = req.FaultId
	}
	err := c.faultProcessRecordService.FaultRecovery(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}

// loadTransfer 负荷转供
// @Summary     计算负荷转供
// @Description 计算负荷转供
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Success     200 {object} response.DasResponse
// @Router      /faultProcessRecord/loadTransfer [post]
func (c *FaultProcessRecordController) loadTransfer(ctx *gin.Context) {
	faultId := ctx.Query("faultId")

	err := c.faultProcessRecordService.LoadTransfer(ctx, faultId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, nil)
}
