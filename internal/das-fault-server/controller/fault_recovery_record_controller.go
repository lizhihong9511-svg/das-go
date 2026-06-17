package controller

/**
 * @author yangdingming
 * @description 故障自愈记录接口
 * @date 2024/7/25 15:21
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type FaultRecoveryRecordController struct {
	faultRecoveryRecordService service.FaultRecoveryRecordService
}

func newFaultRecoveryRecordController(faultRecoveryRecordService service.FaultRecoveryRecordService) *FaultRecoveryRecordController {
	return &FaultRecoveryRecordController{faultRecoveryRecordService: faultRecoveryRecordService}
}

func InstallFaultRecoveryRecordRouter(router *gin.Engine) {
	g := router.Group("/faultRecoveryRecord")
	ctrl := newFaultRecoveryRecordController(service.NewService().FaultRecoveryRecordService())

	g.POST("/queryFaultRecoveryRecordPage", ctrl.queryFaultRecoveryRecordPage)
	g.GET("/queryExecutingRecoveryRecordList", ctrl.queryExecutingRecoveryRecordList)

	// 以下方法暂未转换，保留注释以备后续实现
	// g.POST("/getFaultEventPage", ctrl.getFaultEventPage)
	// g.POST("/updateAckStatus", ctrl.updateAckStatus)
}

// queryFaultRecoveryRecordPage 分页查询故障记录
// @Summary     分页查询故障记录
// @Description 分页查询故障自愈记录列表
// @Tags        故障自愈记录
// @Accept      json
// @Produce     json
// @Param       body body api.FaultRecoveryRecordPageReqDTO true "分页查询参数"
// @Success     200 {object} core.Response{data=[]api.FaultRecoveryRecordDTO,meta=v1.ListMeta} "查询成功"
// @Router      /faultRecoveryRecord/queryFaultRecoveryRecordPage [post]
func (c *FaultRecoveryRecordController) queryFaultRecoveryRecordPage(ctx *gin.Context) {
	var req api.FaultRecoveryRecordPageReqDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	region := ctx.GetHeader("region")
	result, total, err := c.faultRecoveryRecordService.QueryFaultRecoveryRecordPage(ctx, &req, region)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, response.WrapDasResponsePage(result, req.PageIndex, req.PageSize, total))
}

// queryExecutingRecoveryRecordList 查询执行中的自愈记录
// @Summary     查询执行中的自愈记录
// @Description 查询当前区域下执行中的自愈记录列表
// @Tags        故障自愈记录
// @Accept      json
// @Produce     json
// @Success     200 {object} core.Response{data=[]api.FaultRecoveryRecordDTO}
// @Router      /faultRecoveryRecord/queryExecutingRecoveryRecordList [get]
func (c *FaultRecoveryRecordController) queryExecutingRecoveryRecordList(ctx *gin.Context) {
	region := ctx.GetHeader("region")
	result, err := c.faultRecoveryRecordService.QueryExecutingRecoveryRecordList(ctx, region)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// 以下方法暂未转换，保留方法签名注释以备后续实现：

// getFaultEventPage 分页查询调整跳闸事件--事件查询专用
// func (c *FaultRecoveryRecordController) getFaultEventPage(ctx *gin.Context) {
// 	var req api.AlarmEventRequest
// 	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
// 		response.WriteDasResponse(ctx, err, nil)
// 		return
// 	}
// 	result, err := c.faultRecoveryRecordService.GetFaultEventPage(ctx, &req)
// }

// updateAckStatus 更新跳闸事件确认状态--事件查询专用
// func (c *FaultRecoveryRecordController) updateAckStatus(ctx *gin.Context) {
// 	var req api.AlarmEventRequest
// 	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
// 		response.WriteDasResponse(ctx, err, nil)
// 		return
// 	}
// 	result, err := c.faultRecoveryRecordService.UpdateAckStatus(ctx, req.EventIds)
// }
