package controller

import (
	"git.utapp.cn/das-go/internal/das-graph-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallBalanceRouter 安装平衡服务路由
func InstallBalanceRouter(router *gin.Engine, srv *service.Service) {
	balanceCtrl := newBalanceController(srv)
	balanceGroup := router.Group("/balance")
	{
		// 根据变压器ID查询相关开关
		balanceGroup.GET("/queryRelatedSwitchByTransformerId", balanceCtrl.QueryRelatedSwitchByTransformerId)

		// 查询最近变压器列表
		balanceGroup.POST("/orderNearestTransformerList", balanceCtrl.OrderNearestTransformerList)

		// 根据图ID查询关系
		balanceGroup.GET("/queryRelationShipByGraphId", balanceCtrl.QueryRelationShipByGraphId)
		// 根据图ID查询资产类型映射
		balanceGroup.GET("/queryAssetKindMapByGraphId", balanceCtrl.QueryAssetKindMapByGraphId)
		// 根据图ID查询关系映射
		balanceGroup.GET("/queryRelationShipMapByGraphId", balanceCtrl.QueryRelationShipMapByGraphId)
	}

}

// BalanceController 平衡服务控制器
type BalanceController struct {
	balanceSrv service.BalanceService
}

// newBalanceController 创建新的平衡服务控制器
func newBalanceController(srv *service.Service) *BalanceController {
	return &BalanceController{balanceSrv: srv.BalanceService()}
}

// QueryRelatedSwitchByTransformerId 根据变压器ID查询相关开关
// @Summary 根据变压器ID查询相关开关
// @Description 根据变压器ID查询相关开关
// @Tags 主动平衡拓扑
// @Accept json
// @Produce json
// @Param transformerId query string true "变压器ID"
// @Success 200 {object} response.DasResponse{data=[]api.NodeDTO} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /balance/queryRelatedSwitchByTransformerId [get]
func (ctrl *BalanceController) QueryRelatedSwitchByTransformerId(c *gin.Context) {
	transformerId := c.Query("transformerId")

	result, err := ctrl.balanceSrv.QueryRelatedSwitchByTransformerId(c.Request.Context(), transformerId)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败"), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// OrderNearestTransformerList 查询最近变压器列表
// @Summary 查询最近变压器列表
// @Description 查询最近变压器列表，按距离排序
// @Tags 主动平衡拓扑
// @Accept json
// @Produce json
// @Param deviceId body string true "设备ID"
// @Param transformerIds body []string true "变压器ID列表"
// @Success 200 {object} response.DasResponse{data=[]api.BalanceRespDTO} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /balance/orderNearestTransformerList [post]
func (ctrl *BalanceController) OrderNearestTransformerList(c *gin.Context) {
	var req struct {
		DeviceId       string   `json:"deviceId"`
		TransformerIds []string `json:"transformerIds"`
	}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBind, "%s", err.Error()), nil)
		return
	}

	result, err := ctrl.balanceSrv.OrderNearestTransformerList(c.Request.Context(), req.DeviceId, req.TransformerIds)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败"), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// QueryRelationShipByGraphId 根据图ID查询关系
// @Summary 根据图ID查询关系
// @Description 根据图ID查询关系树
// @Tags 主动平衡拓扑
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Param outputBreakerId query string false "输出断路器ID"
// @Success 200 {object} response.DasResponse{data=api.TreeNodeDTO} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /balance/queryRelationShipByGraphId [get]
func (ctrl *BalanceController) QueryRelationShipByGraphId(c *gin.Context) {
	graphId := c.Query("graphId")
	outputBreakerId := c.Query("outputBreakerId")

	result, err := ctrl.balanceSrv.QueryRelationShipByGraphId(c.Request.Context(), graphId, outputBreakerId)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败"), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// QueryRelationShipMapByGraphId 根据图ID查询关系映
// QueryRelationShipMapByGraphId 根据图ID查询关系映射
// @Summary 根据图ID查询关系映射
// @Description 根据图ID查询关系映射
// @Tags 主动平衡拓扑
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Success 200 {object} response.DasResponse{data=map[string][]map[string]string} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /balance/queryRelationShipMapByGraphId [get]
func (ctrl *BalanceController) QueryRelationShipMapByGraphId(c *gin.Context) {
	graphId := c.Query("graphId")

	result, err := ctrl.balanceSrv.QueryRelationShipMapByGraphId(c.Request.Context(), graphId, "")
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败"), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}

// QueryAssetKindMapByGraphId 根据图ID查询资产类型映射
// @Summary 根据图ID查询资产类型映射
// @Description 根据图ID查询资产类型映射关系
// @Tags 主动平衡拓扑
// @Accept json
// @Produce json
// @Param graphId query string true "图ID"
// @Success 200 {object} response.DasResponse{data=map[string]string} "查询成功"
// @Failure 400 {object} response.DasResponse "请求错误"
// @Failure 500 {object} response.DasResponse "内部服务器错误"
// @Router /balance/queryAssetKindMapByGraphId [get]
func (ctrl *BalanceController) QueryAssetKindMapByGraphId(c *gin.Context) {
	graphId := c.Query("graphId")

	result, err := ctrl.balanceSrv.QueryAssetKindMapByGraphId(c.Request.Context(), graphId)
	if err != nil {
		response.WriteDasResponse(c, errors.WithCode(code.ErrBusinessCode, "查询失败"), nil)
		return
	}

	response.WriteDasResponse(c, nil, result)
}
