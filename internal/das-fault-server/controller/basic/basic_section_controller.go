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
	g.GET("/status", ctrl.status)
	g.GET("/getYcDataList", ctrl.getYcDataList)
	g.POST("/updateYxData", ctrl.updateYxData)
	g.POST("/getYxData", ctrl.getYxData)
	g.POST("/getSectionDeviceHangTagList", ctrl.getSectionDeviceHangTagList)
	g.GET("/deleteSection", ctrl.deleteSection)
	// g.POST("/saveDeviceHangTagSection", ctrl.saveDeviceHangTagSection)
	// g.POST("/deleteDeviceHangTagSection", ctrl.deleteDeviceHangTagSection)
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

// status 断面状态
// @Summary     断面状态
// @Description 根据断面id获取断面开关遥信着色后的电气岛信息
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       sectionId query string true "断面id"
// @Success     200 {object} response.DasResponse{data=[]api.IslandDTO} "断面状态"
// @Router      /basic/section/status [get]
func (c *BasicSectionController) status(ctx *gin.Context) {
	sectionId := ctx.Query("sectionId")
	result, err := c.sectionRecordService.Status(ctx, sectionId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getYcDataList 获取断面遥测数据
// @Summary     获取断面遥测数据
// @Description 根据断面id查询断面遥测数据列表（对齐Java SectionYcDataController#getYcDataList）
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       sectionId query string true "断面id"
// @Success     200 {object} response.DasResponse{data=[]api.SectionYcData} "断面遥测数据列表"
// @Router      /basic/section/getYcDataList [get]
func (c *BasicSectionController) getYcDataList(ctx *gin.Context) {
	sectionId := ctx.Query("sectionId")
	result, err := c.sectionRecordService.GetYcDataList(ctx, sectionId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// updateYxData 修改遥信数据
// @Summary     修改遥信数据
// @Description 按断面id+测点mrid修改遥信值/质量码（对齐Java SectionYxDataController#updateYxData）
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       body body api.SectionYxDataDTO true "遥信数据修改参数"
// @Success     200 {object} response.DasResponse{data=bool} "修改成功返回true"
// @Router      /basic/section/updateYxData [post]
func (c *BasicSectionController) updateYxData(ctx *gin.Context) {
	var req api.SectionYxDataDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	result, err := c.sectionRecordService.UpdateYxData(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getYxData 查询遥信数据
// @Summary     查询遥信数据
// @Description 按条件查询单条遥信断面数据，结果必须唯一（对齐Java SectionYxDataController#getYxData）
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       body body api.SectionYxDataDTO true "遥信数据查询参数"
// @Success     200 {object} response.DasResponse{data=api.SectionYxData} "遥信断面数据"
// @Router      /basic/section/getYxData [post]
func (c *BasicSectionController) getYxData(ctx *gin.Context) {
	var req api.SectionYxDataDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	result, err := c.sectionRecordService.GetYxData(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getSectionDeviceHangTagList 获取设备挂牌断面数据列表
// @Summary     获取设备挂牌断面数据列表
// @Description 按断面id+设备mrid查询挂牌断面数据列表（对齐Java SectionDeviceHangTagController#getSectionDeviceHangTagList）
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       body body api.DeviceHangTagDTO true "设备挂牌查询参数"
// @Success     200 {object} response.DasResponse{data=[]api.SectionDeviceHangTag} "设备挂牌断面数据列表"
// @Router      /basic/section/getSectionDeviceHangTagList [post]
func (c *BasicSectionController) getSectionDeviceHangTagList(ctx *gin.Context) {
	var req api.DeviceHangTagDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	result, err := c.sectionRecordService.GetSectionDeviceHangTagList(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// deleteSection 删除断面
// @Summary     删除断面
// @Description 根据断面id删除断面（清理Redis缓存并删除保存断面涉及的6张表数据）
// @Tags        运行操作断面管理
// @Accept      json
// @Produce     json
// @Param       sectionId query string true "断面id"
// @Success     200 {object} response.DasResponse{data=bool} "删除成功返回true"
// @Router      /basic/section/deleteSection [get]
func (c *BasicSectionController) deleteSection(ctx *gin.Context) {
	sectionId := ctx.Query("sectionId")
	result, err := c.sectionRecordService.DeleteSection(ctx, sectionId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
