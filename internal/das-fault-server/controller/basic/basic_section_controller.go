package basic

/**
 * @author wangshuo1
 * @version 1.0
 * @description: 运行操作断面管理（对齐Java das-inversion BasicSectionController）
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type BasicSectionController struct {
	sectionRecordService service.SectionRecordService
}

func newBasicSectionController(sectionRecordService service.SectionRecordService) *BasicSectionController {
	return &BasicSectionController{sectionRecordService: sectionRecordService}
}

// InstallBasicSectionRouter 注册断面管理路由
func InstallBasicSectionRouter(router *gin.Engine) {
	g := router.Group("/basic/section")
	ctrl := newBasicSectionController(service.NewService().SectionRecordService())

	// 以下方法暂未转换，保留注释以备后续实现
	g.POST("/manualSaveSection", ctrl.manualSaveSection)
	// g.POST("/saveDeviceHangTagSection", ctrl.saveDeviceHangTagSection)
	// g.GET("/deleteSection", ctrl.deleteSection)
	// g.POST("/deleteDeviceHangTagSection", ctrl.deleteDeviceHangTagSection)
	// g.GET("/status", ctrl.status)
	// g.POST("/sectionStatus", ctrl.sectionStatus)
	// g.GET("/getTopoSnapDevInfo", ctrl.getTopoSnapDevInfo)
}

// manualSaveSection 手动保存断面
// @Summary     手动保存断面
// @Description 手动保存断面（遥测/遥信/挂牌/遥控封锁/拓扑），返回断面id
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       Status header string false "断面状态（红线图状态，缺省为实时态）"
// @Param       body body api.SaveSectionDTO true "保存断面参数"
// @Success     200 {object} core.Response{data=string} "保存成功，返回断面id"
// @Router      /basic/section/manualSaveSection [post]
func (c *BasicSectionController) manualSaveSection(ctx *gin.Context) {
	var req api.SaveSectionDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	// 对应Java RpcTraceContext extraAttributes("status")，沿用HTTP Header Status传递惯例
	status := ctx.GetHeader("Status")
	sectionId, err := c.sectionRecordService.ManualSaveSection(ctx, &req, status)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, sectionId)
}
