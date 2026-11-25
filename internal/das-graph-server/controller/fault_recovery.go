package controller

import (
	// 为了生成swagger文档，因为有结构体重复定义，这里需要显示导入
	_ "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallFaultRecoveryRouter 故障恢复服务路由
func InstallFaultRecoveryRouter(router *gin.Engine, srv *service.Service) {
	faultRecoveryCtrl := newFaultRecoveryController(srv)
	faultRecoveryGroup := router.Group("/faultRecovery")
	{
		faultRecoveryGroup.GET("/queryBreakerByGraphId", faultRecoveryCtrl.QueryBreakerByGraphId)
		faultRecoveryGroup.GET("/queryRelationshipOfSwitchByGraphId", faultRecoveryCtrl.QueryRelationshipOfSwitchByGraphId)
		faultRecoveryGroup.GET("/searchFaultUpstreamBreakerById", faultRecoveryCtrl.SearchFaultUpstreamBreakerById)
		faultRecoveryGroup.GET("/searchFaultUpstreamBreakerByIdV2", faultRecoveryCtrl.SearchFaultUpstreamBreakerByIdV2)
		faultRecoveryGroup.GET("/queryLowVoltageSwitchByFaultAreaSwitchId", faultRecoveryCtrl.QueryLowVoltageSwitchByFaultAreaSwitchId)
		faultRecoveryGroup.GET("/querySingleNode", faultRecoveryCtrl.QuerySingleNode)
		faultRecoveryGroup.GET("/queryBusbarSectionPathBySwitchId", faultRecoveryCtrl.QueryBusbarSectionPathBySwitchId)
		faultRecoveryGroup.GET("/searchFaultDownstreamLinkSwitchById", faultRecoveryCtrl.SearchFaultDownstreamLinkSwitchById)
		faultRecoveryGroup.GET("/querySwitchByGraphId", faultRecoveryCtrl.QuerySwitchByGraphId)
		faultRecoveryGroup.GET("/searchFaultUpstreamOpenSwitchById", faultRecoveryCtrl.SearchFaultUpstreamOpenSwitchById)
		faultRecoveryGroup.GET("/searchFaultAreaSwitchBySwitchId", faultRecoveryCtrl.SearchFaultAreaSwitchBySwitchId)
		faultRecoveryGroup.GET("/queryRelatedOpenSwitchBySwitchId", faultRecoveryCtrl.QueryRelatedOpenSwitchBySwitchId)
		faultRecoveryGroup.GET("/queryAdjacentFaGraphAndFeederTopology", faultRecoveryCtrl.QueryAdjacentFaGraphAndFeederTopology)
		faultRecoveryGroup.GET("/queryOneFeedRelatedBySwitchId", faultRecoveryCtrl.QueryOneFeedRelatedBySwitchId)
		faultRecoveryGroup.GET("/queryAllFeedRelatedBySwitchId", faultRecoveryCtrl.QueryAllFeedRelatedBySwitchId)
		faultRecoveryGroup.GET("/getDeviceElectricSides", faultRecoveryCtrl.GetDeviceElectricSides)
		faultRecoveryGroup.GET("/searchFaultUpstreamSwitchListById", faultRecoveryCtrl.SearchFaultUpstreamSwitchListById)
		faultRecoveryGroup.GET("/searchFaultAreaSwitchListById", faultRecoveryCtrl.SearchFaultAreaSwitchListById)
		// 对齐 Java FaultController（@RequestMapping("/fault")）原路由，客户端无需改动
		router.GET("/fault/searchAroundSwitchById", faultRecoveryCtrl.SearchAroundSwitchById)
		faultRecoveryGroup.GET("/searchFaultDownstreamLinkSwitchListById", faultRecoveryCtrl.SearchFaultDownstreamLinkSwitchListById)
		faultRecoveryGroup.GET("/queryDownStreamACLineSegmentBySwitchId", faultRecoveryCtrl.QueryDownStreamACLineSegmentBySwitchId)
		faultRecoveryGroup.POST("/queryNodeByIds", faultRecoveryCtrl.QueryNodeByIds)
		faultRecoveryGroup.POST("/searchFaultDownstreamLinkSwitchMapBySwitchDTOList", faultRecoveryCtrl.SearchFaultDownstreamLinkSwitchMapBySwitchDTOList)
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

// SearchFaultUpstreamBreakerByIdV2 根据ID搜索上游故障断路器
// @Summary 根据ID搜索上游故障断路器
// @Description 根据设备ID搜索上游故障断路器
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultUpstreamBreakerByIdV2 [get]
func (f *FaultRecoveryController) SearchFaultUpstreamBreakerByIdV2(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultUpstreamBreakerByIdV2(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultUpstreamBreakerById 根据图ID和设备ID搜索上游故障断路器列表
// @Summary 根据图ID和设备ID搜索上游故障断路器列表
// @Description 对齐Java双参数版本：从目标开关出发查找通往变电站母线的最短路径（路径上开关需全部闭合），返回路径上的断路器/负荷开关列表
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultUpstreamBreakerById [get]
func (f *FaultRecoveryController) SearchFaultUpstreamBreakerById(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultUpstreamBreakerById(ctx, graphId, id)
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
// @Success 200 {object} response.DasResponse{data=api.NodeDTO} "成功"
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
// @Success 200 {object} response.DasResponse{data=[][]api.NodeDTO} "成功"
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

// QueryNodeByIds 根据ID列表查询节点
// @Summary 根据ID列表查询节点
// @Description 根据节点ID列表批量查询节点信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param ids body []string true "节点ID列表"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryNodeByIds [post]
func (f *FaultRecoveryController) QueryNodeByIds(ctx *gin.Context) {
	var req struct {
		Ids []string `json:"ids"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := f.faultSrv.QueryNodeByIds(ctx, req.Ids)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultDownstreamLinkSwitchById 根据ID搜索下游链接开关
// @Summary 根据ID搜索下游链接开关
// @Description 根据开关ID搜索下游链接开关
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param id query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultDownstreamLinkSwitchById [get]
func (f *FaultRecoveryController) SearchFaultDownstreamLinkSwitchById(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultDownstreamLinkSwitchById(ctx, graphId, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QuerySwitchByGraphId 根据图ID查询开关
// @Summary 根据图ID查询开关
// @Description 根据图ID查询开关信息
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/querySwitchByGraphId [get]
func (f *FaultRecoveryController) QuerySwitchByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}

	result, err := f.faultSrv.QuerySwitchByGraphId(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
func (f *FaultRecoveryController) SearchFaultUpstreamOpenSwitchById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}

	result, err := f.faultSrv.SearchFaultUpstreamOpenSwitchById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultAreaSwitchBySwitchId 根据开关ID搜索故障区域开关
// @Summary 根据开关ID搜索故障区域开关
// @Description 根据开关ID搜索故障区域开关
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultAreaSwitchBySwitchId [get]
func (f *FaultRecoveryController) SearchFaultAreaSwitchBySwitchId(ctx *gin.Context) {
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
	result, err := f.faultSrv.SearchFaultAreaSwitchBySwitchId(ctx, graphId, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultDownstreamLinkSwitchMapBySwitchDTOList 根据开关列表搜索下游链接开关映射
// @Summary 根据开关列表搜索下游链接开关映射
// @Description 根据开关列表搜索下游链接开关映射关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param ids body []string true "开关ID列表"
// @Param graphId body string true "图ID"
// @Success 200 {object} response.DasResponse{data=api.TopoRelationshipDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultDownstreamLinkSwitchMapBySwitchDTOList [post]
func (f *FaultRecoveryController) SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx *gin.Context) {
	var req struct {
		Ids     []string `json:"ids" binding:"required"`
		GraphId string   `json:"graphId" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx, req.GraphId, req.Ids)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryAdjacentFaGraphAndFeederTopology 查询相邻馈线图和馈线拓扑
// @Summary 查询相邻馈线图和馈线拓扑
// @Description 查询与指定馈线相邻的馈线图和馈线拓扑关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param feederId query string true "馈线ID"
// @Success 200 {object} response.DasResponse{data=map[string]string} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryAdjacentFaGraphAndFeederTopology [get]
func (f *FaultRecoveryController) QueryAdjacentFaGraphAndFeederTopology(ctx *gin.Context) {
	id := ctx.Query("feederId")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "feederId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryAdjacentFaGraphAndFeederTopology(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryRelatedOpenSwitchBySwitchId 根据图形id和开关id查询开关关系
// @Summary 根据图形id和开关id查询开关关系
// @Description 根据图形id和开关id查询开关关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=api.GraphFaData} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryRelatedOpenSwitchBySwitchId [get]
func (f *FaultRecoveryController) QueryRelatedOpenSwitchBySwitchId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "feederId不能为空"), nil)
		return
	}
	switchId := ctx.Query("switchId")
	if switchId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "switchId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryRelatedOpenSwitchBySwitchId(ctx, graphId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryOneFeedRelatedBySwitchId 查询单个馈线相关的开关关系
// @Summary 查询单个馈线相关的开关关系
// @Description 查询与指定馈线和开关ID相关的开关关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param feederId query string true "馈线ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=api.GraphFaData} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryOneFeedRelatedBySwitchId [get]
func (f *FaultRecoveryController) QueryOneFeedRelatedBySwitchId(ctx *gin.Context) {
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "feederId不能为空"), nil)
		return
	}
	switchId := ctx.Query("switchId")
	if switchId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "switchId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryOneFeedRelatedBySwitchId(ctx, feederId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryAllFeedRelatedBySwitchId 查询所有相关馈线的开关关系
// @Summary 查询所有相关馈线的开关关系
// @Description 查询与指定馈线和开关ID相关的所有馈线的开关关系
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param feederId query string true "馈线ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.GraphFaData} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryAllFeedRelatedBySwitchId [get]
func (f *FaultRecoveryController) QueryAllFeedRelatedBySwitchId(ctx *gin.Context) {
	feederId := ctx.Query("feederId")
	if feederId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "feederId不能为空"), nil)
		return
	}
	switchId := ctx.Query("switchId")
	if switchId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "switchId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.QueryAllFeedRelatedBySwitchId(ctx, feederId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// GetDeviceElectricSides 获取开关的电源侧和负荷侧方向的节点
// @Summary 获取开关的电源侧和负荷侧方向的节点
// @Description 获取开关的电源侧和负荷侧方向的节点
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.DeviceElectricSide} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/getDeviceElectricSides [get]
func (f *FaultRecoveryController) GetDeviceElectricSides(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	switchId := ctx.Query("switchId")
	if switchId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "switchId不能为空"), nil)
		return
	}
	result, err := f.faultSrv.GetDeviceElectricSides(ctx, graphId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultUpstreamSwitchListById 根据ID查询上游开关列表
// @Summary 根据ID查询上游开关列表
// @Description 根据设备ID查询到电源点路径上的全部开关（不过滤闭合状态）
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultUpstreamSwitchListById [get]
func (f *FaultRecoveryController) SearchFaultUpstreamSwitchListById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultUpstreamSwitchListById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultAreaSwitchListById 根据ID查询故障区域开关列表
// @Summary 根据ID查询故障区域开关列表
// @Description 根据设备ID查询故障区域开关列表（按同图约束定位，无需图ID）
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultAreaSwitchListById [get]
func (f *FaultRecoveryController) SearchFaultAreaSwitchListById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultAreaSwitchListById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchFaultDownstreamLinkSwitchListById 根据ID查询下游联络开关列表
// @Summary 根据ID查询下游联络开关列表
// @Description 根据设备ID查询下游联络开关列表（按同图约束定位，返回全部）
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/searchFaultDownstreamLinkSwitchListById [get]
func (f *FaultRecoveryController) SearchFaultDownstreamLinkSwitchListById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchFaultDownstreamLinkSwitchListById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// QueryDownStreamACLineSegmentBySwitchId 查询指定开关下游的交流线段（终端）
// @Summary 查询指定开关下游的交流线段（终端）
// @Description 根据图ID和开关ID，查找从变电站母线到该开关路径上倒数第二个节点为该开关的交流线段，返回该线段节点
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=api.NodeDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /faultRecovery/queryDownStreamACLineSegmentBySwitchId [get]
func (f *FaultRecoveryController) QueryDownStreamACLineSegmentBySwitchId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	switchId := ctx.Query("switchId")
	result, err := f.faultSrv.QueryDownStreamACLineSegmentBySwitchId(ctx, graphId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// SearchAroundSwitchById 根据设备ID搜索周边开关
// @Summary 根据设备ID搜索周边开关
// @Description 从目标设备出发沿拓扑连接 BFS 扩散，碰到开关即收进结果且不穿过开关继续扩散（开关截停分支）；起点自身是开关时返回起点。对应Java FaultServiceImpl.searchAroundSwitchById
// @Tags 故障恢复
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO} "成功"
// @Failure 400 {object} response.DasResponse "请求参数错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /fault/searchAroundSwitchById [get]
func (f *FaultRecoveryController) SearchAroundSwitchById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := f.faultSrv.SearchAroundSwitchById(ctx, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
