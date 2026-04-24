package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/service/dataquery"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// InstallRealtimeDataQueryRouter 注册实时数据查询路由
func InstallRealtimeDataQueryRouter(router *gin.Engine) {
	realtimeDataQueryCtrl := NewRealtimeDataQueryController(dataquery.NewDataQueryService()) // 传入实际的 service
	g := router.Group("/common/dataquery/realtime")
	g.GET("/data", realtimeDataQueryCtrl.getRealtimeData)
	//g.GET("/getDtYxPage", realtimeDataQueryCtrl.GetStatisticsData)
	//g.GET("/getDtYx", realtimeDataQueryCtrl.GetStatisticDataPlus)

}

// RealtimeDataQueryController 实时数据查询控制器
type RealtimeDataQueryController struct {
	realtimeDataQueryService srv_interface.RealtimeDataQueryService
}

// NewRealtimeDataQueryController 创建实时数据查询控制器
func NewRealtimeDataQueryController(srv srv_interface.DataQueryService) *RealtimeDataQueryController {
	return &RealtimeDataQueryController{realtimeDataQueryService: srv.RealtimeDataQueryService()}
}

// Data godoc
// @Summary 获取实时数据
// @Description 获取实时数据
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param type query string true "类型"
// @Param mridList query string true "mrid列表"
// @Success 200 {object} core.Response{data=object}
// @Router /common/dataquery/realtime/data [get]
func (ctrl *RealtimeDataQueryController) getRealtimeData(c *gin.Context) {
	var req struct {
		// Type 类型
		Type string `json:"type"`
		// MridList mrid列表
		MridList string `json:"mridList"`
	}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	result, err := ctrl.realtimeDataQueryService.GetRealTimeData(c, req.Type, req.MridList)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}
