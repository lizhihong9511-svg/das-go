package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallTopoTreeRouter 安装拓扑树查询路由
func InstallTopoTreeRouter(router *gin.Engine, srv *service.Service) {
	topoTreeCtrl := newTopoTreeController(srv)
	topoTreeGroup := router.Group("/topoTree")
	{
		// 查询图中全部出线开关的下游拓扑树
		topoTreeGroup.GET("/queryOutputSwitchTopoTree", topoTreeCtrl.QueryOutputSwitchTopoTree)
	}
}

// TopoTreeController 拓扑树查询控制器
type TopoTreeController struct {
	topoTreeSrv service.TopoTreeService
}

// newTopoTreeController 创建新的拓扑树查询控制器
func newTopoTreeController(srv *service.Service) *TopoTreeController {
	return &TopoTreeController{topoTreeSrv: srv.TopoTreeService()}
}

// QueryOutputSwitchTopoTree 查询出线开关拓扑树
// @Summary 查询出线开关拓扑树
// @Description 查询图中全部出线开关（Breaker 且 EquipmentContainer 以 PD_30000000_ 开头）的下游拓扑树，每棵树只展开馈线侧，不含站内母线侧；实时断面，ACLineSegment 节点带 kind 资产类型
// @Tags 拓扑树查询
// @Accept json
// @Produce json
// @Param graphId query string true "图形ID"
// @Success 200 {object} response.DasResponse{data=api.TopoTreeResponseDTO} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /topoTree/queryOutputSwitchTopoTree [get]
func (ctrl *TopoTreeController) QueryOutputSwitchTopoTree(c *gin.Context) {
	graphId := c.Query("graphId")
	if graphId == "" {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "graphId 不能为空"), nil)
		return
	}

	result, err := ctrl.topoTreeSrv.QueryOutputSwitchTopoTree(c.Request.Context(), graphId)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败: %s", err.Error()), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}
