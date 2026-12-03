package controller

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallTopoAnalysisRouter(router *gin.Engine, srv *service.Service) {
	topoCtrl := newTopoController(srv)
	// 原着色服务
	router.GET("/color/islandColor", topoCtrl.islandColor)
	router.GET("/color/powerTrace", topoCtrl.powerTrace)
	router.GET("/color/getSubstationList", topoCtrl.getSubstationList)
	router.GET("/color/getFeederSupplyRangeColorByDeviceId", topoCtrl.getFeederSupplyRangeColorByDeviceId)
	router.GET("/color/getPowerSupplyRangeColor", topoCtrl.getPowerSupplyRangeColor)
	router.POST("/color/linkGraphIslandColorSimulation", topoCtrl.linkGraphIslandColorSimulation)

	// 合环分析（合环路径着色节点）
	router.GET("/color/closeRingColor", topoCtrl.analysisCloseRing)

	// 故障着色
	router.GET("/color/faultColor", topoCtrl.faultColor)

	// 原图形服务
	router.GET("/graph/getBaseVoltageMap", topoCtrl.getBaseVoltageMap)
	router.GET("/graph/getPSRTypeMap", topoCtrl.getPSRTypeMap)
	router.GET("/graph/getEquipmentContainerMap", topoCtrl.getEquipmentContainerMap)
	router.GET("/graph/queryNode", topoCtrl.queryNode)

	// 拓扑工具服务
	router.GET("/topo/queryGraphById", topoCtrl.queryGraphById)

	// 原故障服务
	router.GET("/fault/queryOutputSwitchByFeederId", topoCtrl.queryOutputSwitchByFeederId)
	router.GET("/fault/queryFeederByOutputSwitchId", topoCtrl.queryFeederByOutputSwitchId)
	// 原故障服务
	router.GET("/fault/queryAllOutputSwitchBusbarSectionPairMap", topoCtrl.queryAllOutputSwitchBusbarSectionPairMap)
	router.GET("/fault/queryAllOutputSwitchList", topoCtrl.queryAllOutputSwitchList)
	// 方式切换
	router.GET("/gda/getRunMode", topoCtrl.getRunMode)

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
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "文件名不能为空"), nil)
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
// linkGraphIslandColorSimulation godoc
// @Summary 联络图开关状态着色仿真
// @Description 按指定设备的实时开关状态（SwitchPos遥信）逐个着色：断开开关标记为 IslandNo=-1/NOT_ELECTRIC，其余为 IslandNo=1/ELECTRIC。不做电气岛连通分量划分。
// @Tags 拓扑分析
// @Accept json
// @Produce json
// @Param request body api.LinkGraphIslandColorSimulationReqDTO true "设备id列表"
// @Success 200 {object} response.DasResponse{data=[]api.IslandDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/linkGraphIslandColorSimulation [post]
func (c *topoController) linkGraphIslandColorSimulation(ctx *gin.Context) {
	var req api.LinkGraphIslandColorSimulationReqDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().LinkGraphIslandColorSimulation(ctx, req.Ids)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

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

// @Summary 根据出线开关ID查询馈线
// @Description 根据出线开关ID查询其对应的馈线信息
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param outputSwitchId query string true "出线开关ID"
// @Success 200 {object} response.DasResponse{data=[]api.FeederDTO}
// @Failure 400 {object} response.DasResponse
// @Router /fault/queryFeederByOutputSwitchId [get]
func (c *topoController) queryFeederByOutputSwitchId(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().QueryFeederByOutputSwitchId(ctx, ctx.Query("outputSwitchId"))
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

// queryGraphById 查询指定图的全部节点与连接关系
// @Summary 查询指定图的全部节点与连接关系
// @Description 根据图形ID和层级查询图数据
// @Tags 拓扑分析服务
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Param level query int false "层级：1-一级, 2-二级" default(1)
// @Success 200 {object} response.DasResponse{data=model.Graph}
// @Failure 400 {object} response.DasResponse
// @Router /topo/queryGraphById [get]
func (c *topoController) queryGraphById(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.New("graphId不能为空"), nil)
		return
	}
	level := 1
	if levelStr := ctx.Query("level"); levelStr != "" {
		fmt.Sscanf(levelStr, "%d", &level)
	}
	var graphLevel enums.GraphLevel
	if level == 2 {
		graphLevel = enums.LevelTwo
	} else {
		graphLevel = enums.LevelOne
	}
	result, err := c.srv.TopoToolbox().QueryGraphById(ctx, graphId, graphLevel)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// analysisCloseRing 合环分析
// @Summary 合环分析（合环路径着色节点）
// @Description 遍历图中所有出线开关，沿闭合开关搜索至对侧出线开关，返回所有当前处于合环运行状态的路径节点（供前端着色）。对应 Java analysisCloseRing。
// @Tags 拓扑分析
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=[]api.CloseRingNodeDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/closeRingColor [get]
func (c *topoController) analysisCloseRing(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "graphId不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().AnalysisCloseRing(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// faultColor 故障着色
// @Summary 故障着色
// @Description 以变电站母线段为上游起点定位故障点，返回故障点及其上游/下游着色节点集合。对应Java ColorServiceImpl.faultColor；snapName 断面参数 Go 当前仅支持实时图库，暂未承接（预留对齐契约）
// @Tags 拓扑分析
// @Accept json
// @Produce json
// @Param fileName query string true "图形文件名"
// @Param id query string true "故障设备ID"
// @Param snapName query string false "断面名称（预留对齐 Java 契约，当前未承接）"
// @Success 200 {object} response.DasResponse{data=api.FaultColorRespDTO}
// @Failure 400 {object} response.DasResponse
// @Router /color/faultColor [get]
func (c *topoController) faultColor(ctx *gin.Context) {
	fileName := ctx.Query("fileName")
	if fileName == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "fileName不能为空"), nil)
		return
	}
	id := ctx.Query("id")
	if id == "" {
		response.WriteDasResponse(ctx, errors.WithCode(code.ErrBusinessCode, "id不能为空"), nil)
		return
	}
	result, err := c.srv.TopoAnalysisService().FaultColor(ctx, fileName, id)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func newTopoController(srv *service.Service) *topoController {
	return &topoController{srv: srv}
}
