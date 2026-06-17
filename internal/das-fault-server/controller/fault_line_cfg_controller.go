package controller

/**
 * @author lizhihong
 * @description 馈线自动化功能配置API
 * @date 2023-10-23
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

type FaultLineCfgController struct {
	faultLineConfigService service.FaultLineConfigService
}

func newFaultLineCfgController(faultLineConfigService service.FaultLineConfigService) *FaultLineCfgController {
	return &FaultLineCfgController{faultLineConfigService: faultLineConfigService}
}

func InstallFaultLineCfgRouter(router *gin.Engine) {
	g := router.Group("/faultLineCfg")
	ctrl := newFaultLineCfgController(service.NewService().FaultLineConfigService())

	g.POST("/saveLineCfg", ctrl.saveLineCfg)
	g.POST("/queryPage", ctrl.queryPage)
	g.GET("/getById", ctrl.getById)
	g.POST("/getByFeedId", ctrl.getByFeedId)
	g.POST("/updateLineCfg", ctrl.updateLineCfg)
	g.GET("/delLineCfg", ctrl.delLineCfg)
	g.POST("/getByLineId", ctrl.getLineCfg)
	g.GET("/getLineTree", ctrl.getLineTree)
}

// saveLineCfg 保存配置
// @Summary     保存配置
// @Description 保存馈线自动化线路配置
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       body body api.FaultConfigDTO true "配置参数"
// @Success     200 {object} core.Response{data=bool}
// @Router      /faultLineCfg/saveLineCfg [post]
func (c *FaultLineCfgController) saveLineCfg(ctx *gin.Context) {
	var req api.FaultConfigDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if err := c.faultLineConfigService.SaveLineCfg(ctx, &req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, true)
}

// queryPage 分页查询配置列表
// @Summary     分页查询配置列表
// @Description 分页获取馈线自动化线路配置列表
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       body body api.FaultConfigPageDTO true "分页查询参数"
// @Success     200 {object} core.Response{data=[]api.FaultConfigVO,meta=v1.ListMeta} "查询成功"
// @Router      /faultLineCfg/queryPage [post]
func (c *FaultLineCfgController) queryPage(ctx *gin.Context) {
	var req api.FaultConfigPageDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	// 从上下文中获取 regionId, tenantId, tokenId
	regionID := ctx.GetHeader("region")
	tenantID := ctx.GetHeader("tenantId")
	tokenID := ctx.GetHeader("tokenId")
	res, total, err := c.faultLineConfigService.QueryPage(ctx, &req, regionID, tenantID, tokenID)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, response.WrapDasResponsePage(res, req.PageIndex, req.PageSize, total))
}

// getById 根据主键id获取配置
// @Summary     根据主键id获取配置
// @Description 根据配置id获取馈线自动化线路配置详情
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       configId query string true "配置ID"
// @Success     200 {object} core.Response{data=api.FaultConfigVO}
// @Router      /faultLineCfg/getById [get]
func (c *FaultLineCfgController) getById(ctx *gin.Context) {
	configId := ctx.Query("configId")
	result, err := c.faultLineConfigService.GetByKey(ctx, configId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getByFeedId 根据feedid获取关联feedid的配置
// @Summary     根据feedid获取关联feedid的配置
// @Description 根据馈线ID获取关联馈线配置
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       body body []string true "馈线ID列表"
// @Success     200 {object} core.Response{data=[]string}
// @Router      /faultLineCfg/getByFeedId [post]
func (c *FaultLineCfgController) getByFeedId(ctx *gin.Context) {
	var req []string
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.faultLineConfigService.GetByFeedID(ctx, req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// updateLineCfg 修改配置
// @Summary     修改配置
// @Description 修改馈线自动化线路配置
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       body body api.FaultConfigDTO true "配置参数"
// @Success     200 {object} core.Response{data=bool}
// @Router      /faultLineCfg/updateLineCfg [post]
func (c *FaultLineCfgController) updateLineCfg(ctx *gin.Context) {
	var req api.FaultConfigDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if err := c.faultLineConfigService.UpdateLineCfg(ctx, &req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, true)
}

// delLineCfg 删除配置
// @Summary     删除配置
// @Description 删除馈线自动化线路配置（逻辑删除）
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       configId query string true "配置ID"
// @Success     200 {object} core.Response{data=bool}
// @Router      /faultLineCfg/delLineCfg [get]
func (c *FaultLineCfgController) delLineCfg(ctx *gin.Context) {
	configId := ctx.Query("configId")
	if err := c.faultLineConfigService.DelLineCfg(ctx, configId); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, true)
}

// getLineCfg 根据线路id或名称，获取配置
// @Summary     根据线路id或名称获取配置
// @Description 根据线路id或名称获取馈线自动化配置
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Param       body body api.FaultConfigParamDTO true "查询参数"
// @Success     200 {object} core.Response{data=api.FaultConfigVO}
// @Router      /faultLineCfg/getByLineId [post]
func (c *FaultLineCfgController) getLineCfg(ctx *gin.Context) {
	var req api.FaultConfigParamDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.faultLineConfigService.GetLineCfg(ctx, &req)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getLineTree 获取变电站-线路树形结构信息
// @Summary     获取变电站-线路树形结构信息
// @Description 获取变电站-线路树形结构信息
// @Tags        故障自愈方式配置
// @Accept      json
// @Produce     json
// @Success     200 {object} core.Response{data=[]api.DataTreeNode}
// @Router      /faultLineCfg/getLineTree [get]
func (c *FaultLineCfgController) getLineTree(ctx *gin.Context) {
	// 从上下文中获取 tenantId, regionId, tokenId
	regionID := ctx.GetHeader("region")
	tenantID := ctx.GetHeader("tenantId")
	tokenID := ctx.GetHeader("tokenId")
	result, err := c.faultLineConfigService.GetLineTree(ctx, tenantID, regionID, tokenID)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
