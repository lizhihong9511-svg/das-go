package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func InstallTopoAnalysisRouter(router *gin.Engine) {
	topoCtrl := newTopoController(service.NewService())
	router.GET("/color/islandColor", topoCtrl.islandColor)
	router.GET("/graph/getBaseVoltageMap", topoCtrl.getBaseVoltageMap)
	router.GET("/graph/getPSRTypeMap", topoCtrl.getPSRTypeMap)
	router.GET("/graph/getEquipmentContainerMap", topoCtrl.getEquipmentContainerMap)
	router.GET("/graph/queryNode", topoCtrl.queryNode)

}

type topoController struct {
	srv *service.Service
}

func (c *topoController) islandColor(ctx *gin.Context) {
	graphId := ctx.Query("fileName")
	result, err := c.srv.TopoAnalysisService().IslandColor(ctx, graphId)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func (c *topoController) getBaseVoltageMap(ctx *gin.Context) {
	type voltageInfo struct {
		Name  string
		Rgba  string
		Class string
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

func (c *topoController) getPSRTypeMap(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetPSRTypeMap(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

func (c *topoController) getEquipmentContainerMap(ctx *gin.Context) {
	result, err := c.srv.TopoAnalysisService().GetEquipmentContainerMap(ctx)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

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
func newTopoController(srv *service.Service) *topoController {
	return &topoController{srv: srv}
}
