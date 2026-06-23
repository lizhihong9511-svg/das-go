package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallFaultRecoveryRouter 故障恢复服务路由
func InstallFaultRecoveryRouter(router *gin.Engine) {
	faultRecoveryCtrl := newFaultRecoveryController(service.NewService())
	faultRecoveryGroup := router.Group("/faultRecovery")
	{
		faultRecoveryGroup.GET("/queryBreakerByGraphId", faultRecoveryCtrl.QueryBreakerByGraphId)
		faultRecoveryGroup.GET("/queryRelationshipOfSwitchByGraphId", faultRecoveryCtrl.QueryRelationshipOfSwitchByGraphId)
		faultRecoveryGroup.GET("/searchFaultUpstreamBreakerById", faultRecoveryCtrl.SearchFaultUpstreamBreakerById)
		faultRecoveryGroup.GET("/queryLowVoltageSwitchByFaultAreaSwitchId", faultRecoveryCtrl.QueryLowVoltageSwitchByFaultAreaSwitchId)
		faultRecoveryGroup.GET("/querySingleNode", faultRecoveryCtrl.QuerySingleNode)
		faultRecoveryGroup.GET("/queryBusbarSectionPathBySwitchId", faultRecoveryCtrl.QueryBusbarSectionPathBySwitchId)
	}

}

// FaultRecoveryController 故障恢复控制器
type FaultRecoveryController struct {
	faultSrv service.FaultRecoveryService
}

// newFaultRecoveryController 创建新的故障恢复控制器
func newFaultRecoveryController(srv *service.Service) *FaultRecoveryController {
	return &FaultRecoveryController{faultSrv: srv.FaultRecoveryService()}
}

// QueryBreakerByGraphId 根据图ID查询断路器
// @Summary 根据图ID查询断路器
// @Description 根据图ID查询断路器信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Success 200 {object} response.DasResponse{data=map[string]map[string]string} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryBreakerByGraphId [get]
func (f *FaultRecoveryController) QueryBreakerByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryBreakerByGraphId(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryRelationshipOfSwitchByGraphId 根据图ID查询开关关系
// @Summary 根据图ID查询开关关系
// @Description 根据图ID查询开关之间的关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Success 200 {object} response.DasResponse{data=api.TopoRelationshipDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryRelationshipOfSwitchByGraphId [get]
func (f *FaultRecoveryController) QueryRelationshipOfSwitchByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryRelationshipOfSwitchByGraphId(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultUpstreamBreakerById 根据ID搜索上游故障断路器
// @Summary 根据ID搜索上游故障断路器
// @Description 根据设备ID搜索上游故障断路器
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultUpstreamBreakerById [get]
func (f *FaultRecoveryController) SearchFaultUpstreamBreakerById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultUpstreamBreakerById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryLowVoltageSwitchByFaultAreaSwitchId 根据故障区域开关ID查询低压开关
// @Summary 根据故障区域开关ID查询低压开关
// @Description 根据故障区域开关ID查询相关的低压开关信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryLowVoltageSwitchByFaultAreaSwitchId [get]
func (f *FaultRecoveryController) QueryLowVoltageSwitchByFaultAreaSwitchId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	id := ctx.Query("switchId")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "switchId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, graphId, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QuerySingleNode 根据ID查询单个节点
// @Summary 根据ID查询单个节点
// @Description 根据ID查询相关的单个节点信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "节点ID"
// @Success 200 {object} response.DasResponse{data=*api.NodeDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/querySingleNode [get]
func (f *FaultRecoveryController) QuerySingleNode(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QuerySingleNode(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryBusbarSectionPathBySwitchId 根据开关ID查询母线段路径
// @Summary 根据开关ID查询母线段路径
// @Description 根据开关ID查询相关的母线段路径信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[][]*api.NodeDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryBusbarSectionPathBySwitchId [get]
func (f *FaultRecoveryController) QueryBusbarSectionPathBySwitchId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	switchId := ctx.Query("switchId")
	result, err := f.faultSrv.QueryBusbarSectionPathBySwitchId(ctx, graphId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
