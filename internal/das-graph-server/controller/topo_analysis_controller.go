package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallTopoAnalysisRouter(router *gin.Engine) {
	topoCtrl := newTopoController(service.NewService())
	// 原着色服务
	router.GET("/color/islandColor", topoCtrl.islandColor)
	router.GET("/color/powerTrace", topoCtrl.powerTrace)
	router.GET("/color/getSubstationList", topoCtrl.getSubstationList)
	router.GET("/color/getFeederSupplyRangeColorByDeviceId", topoCtrl.getFeederSupplyRangeColorByDeviceId)
	router.GET("/color/getPowerSupplyRangeColor", topoCtrl.getPowerSupplyRangeColor)

	// 原图形服务
	router.GET("/graph/getBaseVoltageMap", topoCtrl.getBaseVoltageMap)
	router.GET("/graph/getPSRTypeMap", topoCtrl.getPSRTypeMap)
	router.GET("/graph/getEquipmentContainerMap", topoCtrl.getEquipmentContainerMap)
	router.GET("/graph/queryNode", topoCtrl.queryNode)

	// 原故障服务
	router.GET("/fault/queryOutputSwitchByFeederId", topoCtrl.queryOutputSwitchByFeederId)
	// 原故障服务
	router.GET("/fault/queryAllOutputSwitchBusbarSectionPairMap", topoCtrl.queryAllOutputSwitchBusbarSectionPairMap)
	router.GET("/fault/queryAllOutputSwitchList", topoCtrl.queryAllOutputSwitchList)
	// 方式切换
	router.GET("/gda/getRunMode", topoCtrl.getRunMode)

	// 故障分析相关接口
	router.GET("/fault/queryBreakerByGraphId", topoCtrl.queryBreakerByGraphId)
	router.GET("/fault/queryRelationshipOfSwitchByGraphId", topoCtrl.queryRelationshipOfSwitchByGraphId)
	router.GET("/fault/searchFaultUpstreamBreakerById", topoCtrl.searchFaultUpstreamBreakerById)
	router.GET("/fault/queryLowVoltageSwitchByFaultAreaSwitchId", topoCtrl.queryLowVoltageSwitchByFaultAreaSwitchId)
	router.POST("/fault/querySingleNode", topoCtrl.querySingleNode)

}

type topoController struct {
	srv *service.Service
}

// @Summary 电气岛着色
// @Description 对电网模型进行电气岛着色分析
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param fileName query string true "图形文件名"
// @Success 200 {object} response.DasResponse{data=[]api.IslandDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/islandColor [get]
func (c *topoController) islandColor(ctx *gin.Context) {
	graphId := ctx.Query("fileName")
	result, err := c.srv.TopoAnalysisService().IslandColor(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 获取基准电压映射
// @Description 获取系统中基准电压的映射关系
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Success 200 {object} response.DasResponse{data=map[string]interface{}}
// @Failure 400 {object} response.DasResponse
// @Router /graph/getBaseVoltageMap [get]
func (c *topoController) getBaseVoltageMap(ctx *gin.Context) {
	type voltageInfo struct {
		Name  string `json:"name"`
		Rgba  string `json:"rgba"`
		Class string `json:"class"`
	}
	var voltageMap = map[string]voltageInfo{
		"PD_BaseVoltage_7":  {Name: "交流220V", Rgba: "255,128,128,128", Class: "KV0_22"},
		"PD_BaseVoltage_8":  {Name: "交流380V（含400V）", Rgba: "162,162,1,255", Class: "KV0_38"},
		"PD_BaseVoltage_08": {Name: "交流380V（含400V）", Rgba: "162,162,1,255", Class: "KV0_38"},
		"PD_BaseVoltage_10": {Name: "交流1000V（含1140V）", Rgba: "255,192,192,255", Class: "KV1"},
		"PD_BaseVoltage_22": {Name: "交流10kV", Rgba: "217,0,27,255", Class: "KV10"},
		"PD_BaseVoltage_32": {Name: "交流110kV", Rgba: "255,240,65,85", Class: "KV110"},
		"PD_BaseVoltage_33": {Name: "交流220kV", Rgba: "255,128,0,128", Class: "KV220"},
		"PD_BaseVoltage_37": {Name: "交流1000kV", Rgba: "255,0,0,255", Class: "KV1000"},
		"BD_BaseVoltage_22": {Name: "交流10kV", Rgba: "217,0,27,255", Class: "KV10"},
		"BD_BaseVoltage_32": {Name: "交流110kV", Rgba: "255,240,65,85", Class: "KV110"},
		"BD_BaseVoltage_8":  {Name: "交流380V（含400V）", Rgba: "162,162,1,255", Class: "KV0_38"},
	}
	response.WriteDasResponse(ctx, nil, voltageMap)
}

// @Summary 获取PSR类型映射
// @Description 获取PSR类型的映射关系
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Success 200 {object} response.DasResponse{data=map[string]api.PSRTypeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /graph/getPSRTypeMap [get]
func (c *topoController) getPSRTypeMap(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetPSRTypeMap(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 获取设备容器映射
// @Description 获取设备容器的映射关系
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Success 200 {object} response.DasResponse{data=map[string]map[string]string{}}
// @Failure 400 {object} response.DasResponse
// @Router /graph/getEquipmentContainerMap [get]
func (c *topoController) getEquipmentContainerMap(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetEquipmentContainerMap(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 查询指定标签的节点
// @Description 根据图形ID和标签查询节点信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Param label query string true "节点标签"
// @Success 200 {object} response.DasResponse{data=[]map[string]string}
// @Failure 400 {object} response.DasResponse
// @Router /graph/queryNode [get]
func (c *topoController) queryNode(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	label := ctx.Query("label")

	result, err := c.srv.TopoAnalysisService().QueryNode(ctx, graphId, label)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}

	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 电源点追溯
// @Description 对指定设备进行电源点追溯分析
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param id query string true "设备ID"
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/powerTrace [get]
func (c *topoController) powerTrace(ctx *gin.Context) {
	var req = struct {
		ID      string `form:"id" binding:"required"`
		GraphID string `form:"graphId" binding:"required"`
	}{}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().PowerTrace(ctx, req.ID, req.GraphID)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 获取变电站列表
// @Description 根据图形文件名获取变电站列表
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param fileName query string true "图形文件名"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/getSubstationList [get]
func (c *topoController) getSubstationList(ctx *gin.Context) {
	fileName := ctx.Query("fileName")
	if fileName == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "文件名不能为空", nil), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().GetSubstationList(ctx, fileName)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据设备ID获取馈线供电范围着色
// @Description 根据设备ID获取馈线供电范围的颜色信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param deviceId query string true "设备ID"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/getFeederSupplyRangeColorByDeviceId [get]
func (c *topoController) getFeederSupplyRangeColorByDeviceId(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetFeederSupplyRangeColorByDeviceId(ctx, ctx.Query("deviceId"))
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 获取电源供电范围着色
// @Description 根据图形文件名和变电站ID获取电源供电范围的颜色信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param fileName query string true "图形文件名"
// @Param substationId query string true "变电站ID"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/getPowerSupplyRangeColor [get]
func (c *topoController) getPowerSupplyRangeColor(ctx *gin.Context) {
	fileName := ctx.Query("fileName")
	substationId := ctx.Query("substationId")
	result, err := c.srv.TopoAnalysisService().GetPowerSupplyRangeColor(ctx, fileName, substationId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据馈线ID查询出线开关
// @Description 根据馈线ID查询其对应的出线开关信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param feederId query string true "馈线ID"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /fault/queryOutputSwitchByFeederId [get]
func (c *topoController) queryOutputSwitchByFeederId(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().QueryOutputSwitchByFeeder(ctx, ctx.Query("feederId"))
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func (c *topoController) getRunMode(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetRunMode(ctx, ctx.Query("graphId"))
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func (c *topoController) queryAllOutputSwitchBusbarSectionPairMap(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().QueryAllOutputSwitchBusbarSectionPairMap(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// queryAllOutputSwitchList 查询所有出线开关列表
// @Summary 查询所有出线开关列表
// @Description 查询所有出线开关列表
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Success 200 {object} response.DasResponse{data=[]interface{}} "查询成功"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topo/queryAllOutputSwitchList [get]
func (c *topoController) queryAllOutputSwitchList(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().QueryAllOutputSwitchList(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据图形ID查询所有断路器节点
// @Description 根据图形ID查询所有断路器节点信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=map[string]map[string]string}
// @Failure 400 {object} response.DasResponse
// @Router /fault/queryBreakerByGraphId [get]
func (c *topoController) queryBreakerByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "图形ID不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().QueryBreakerByGraphId(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据图形ID查询开关的上下游关系
// @Description 根据图形ID查询开关的上下游关系
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchRelationship}
// @Failure 400 {object} response.DasResponse
// @Router /fault/queryRelationshipOfSwitchByGraphId [get]
func (c *topoController) queryRelationshipOfSwitchByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "图形ID不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().QueryRelationshipOfSwitchByGraphId(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据故障开关ID查找上游断路器
// @Description 根据故障开关ID查找上游断路器
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Param switchId query string true "开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO}
// @Failure 400 {object} response.DasResponse
// @Router /fault/searchFaultUpstreamBreakerById [get]
func (c *topoController) searchFaultUpstreamBreakerById(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	switchId := ctx.Query("switchId")
	if graphId == "" || switchId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "图形ID和开关ID不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().SearchFaultUpstreamBreakerById(ctx, graphId, switchId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据故障区域开关ID查找低压进线侧开关
// @Description 根据故障区域开关ID查找有分布式电源的低压进线侧开关
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param switchId query string true "开关ID"
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=[]api.SwitchDTO}
// @Failure 400 {object} response.DasResponse
// @Router /fault/queryLowVoltageSwitchByFaultAreaSwitchId [get]
func (c *topoController) queryLowVoltageSwitchByFaultAreaSwitchId(ctx *gin.Context) {
	switchId := ctx.Query("switchId")
	graphId := ctx.Query("graphId")
	if switchId == "" || graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "开关ID和图形ID不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, switchId, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// @Summary 根据属性查询单个节点
// @Description 根据图形ID和属性查询单个节点
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param request body object{graphId=string,propertyMap=object} true "查询参数"
// @Success 200 {object} response.DasResponse{data=api.NodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /fault/querySingleNode [post]
func (c *topoController) querySingleNode(ctx *gin.Context) {
	var req struct {
		GraphID     string            `json:"graphId" binding:"required"`
		PropertyMap map[string]string `json:"propertyMap" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().QuerySingleNode(ctx, req.GraphID, req.PropertyMap)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func newTopoController(srv *service.Service) *topoController {
	return &topoController{srv: srv}
}
