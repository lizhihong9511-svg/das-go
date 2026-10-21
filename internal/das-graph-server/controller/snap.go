package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallSnapRouter 注册拓扑断面相关路由。
//
// 路径与查询参数需与下游客户端契约严格一致：
// 见 internal/pkg/httpclient/dasclient/snap.go。
func InstallSnapRouter(router *gin.Engine, srv *service.Service) {
	snapCtrl := newSnapController(srv)

	g := router.Group("/snap")
	g.GET("/exportSnapGraphToFile", snapCtrl.exportSnapGraphToFile)
	g.GET("/getSnapGraphFromFile", snapCtrl.getSnapGraphFromFile)
	g.GET("/getSwitchIdsFromSnap", snapCtrl.getSwitchIdsFromSnap)
	g.GET("/getSwitchesFromSnap", snapCtrl.getSwitchesFromSnap)
	g.POST("/snapIslandColor", snapCtrl.snapIslandColor)
}

type snapController struct {
	snapSrv service.SnapService
}

func newSnapController(srv *service.Service) *snapController {
	return &snapController{snapSrv: srv.SnapService()}
}

// exportSnapGraphToFile godoc
// @Summary      保存断面到文件中去
// @Description  导出当前拓扑断面并落盘，返回断面名称
// @Tags         拓扑断面操作接口
// @Produce      json
// @Param        graphId query string true "图ID"
// @Param        status  query string false "断面状态"
// @Success      200 {object} response.DasResponse{data=string}
// @Router       /snap/exportSnapGraphToFile [get]
func (ctrl *snapController) exportSnapGraphToFile(c *gin.Context) {
	graphId := c.Query("graphId")
	status := c.Query("status")

	result, err := ctrl.snapSrv.ExportSnapGraphToFile(c, graphId, status)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// getSnapGraphFromFile godoc
// @Summary      获取断面图形
// @Description  从断面文件中读取图形，返回节点开关状态映射
// @Tags         拓扑断面操作接口
// @Produce      json
// @Param        snapName query string true "断面名称"
// @Success      200 {object} response.DasResponse{data=api.SnapGraphDTO}
// @Router       /snap/getSnapGraphFromFile [get]
func (ctrl *snapController) getSnapGraphFromFile(c *gin.Context) {
	snapName := c.Query("snapName")

	result, err := ctrl.snapSrv.GetSnapGraphFromFile(c, snapName)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// getSwitchIdsFromSnap godoc
// @Summary      获取断面下的开关id列表
// @Description  根据断面名称获取该断面包含的开关设备id列表
// @Tags         拓扑断面操作接口
// @Produce      json
// @Param        snapName query string true "断面名称"
// @Success      200 {object} response.DasResponse{data=[]string}
// @Router       /snap/getSwitchIdsFromSnap [get]
func (ctrl *snapController) getSwitchIdsFromSnap(c *gin.Context) {
	snapName := c.Query("snapName")

	result, err := ctrl.snapSrv.GetSwitchIdsFromSnap(c, snapName)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// getSwitchesFromSnap godoc
// @Summary      获取断面下的开关节点
// @Description  根据断面名称获取该断面包含的完整开关节点信息（已剔除小推车开关）
// @Tags         拓扑断面操作接口
// @Produce      json
// @Param        snapName query string true "断面名称"
// @Success      200 {object} response.DasResponse{data=[]api.SnapSwitchDTO}
// @Router       /snap/getSwitchesFromSnap [get]
func (ctrl *snapController) getSwitchesFromSnap(c *gin.Context) {
	snapName := c.Query("snapName")

	result, err := ctrl.snapSrv.GetSwitchesFromSnap(c, snapName)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}

// snapIslandColor godoc
// @Summary      断面电气岛着色
// @Description  基于断面文件与设备遥信数据计算断面内的电气岛着色结果
// @Tags         拓扑断面操作接口
// @Accept       json
// @Produce      json
// @Param        request body api.SnapIslandColorReqDTO true "断面着色请求"
// @Success      200 {object} response.DasResponse{data=[]api.IslandDTO}
// @Router       /snap/snapIslandColor [post]
func (ctrl *snapController) snapIslandColor(c *gin.Context) {
	var req api.SnapIslandColorReqDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}

	result, err := ctrl.snapSrv.SnapIslandColor(c, req.SnapName, req.YxData)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}
	response.WriteDasResponse(c, nil, result)
}
