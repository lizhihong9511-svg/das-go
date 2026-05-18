package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallFeederMonitoringRouter 安装常规负荷监视路由
func InstallHistoryDataRouter(router *gin.Engine) {
	ctrl := newHistoryDataController(service.NewService().DataQueryService().HistoryService())
	routeGroup := router.Group("/common/dataquery/history")
	{
		routeGroup.POST("/listHisYcByCondition", ctrl.listHisYcByCondition)
	}

}

// FeederMonitoringController 馈线实时监视控制器
type historyDataController struct {
	historyService srv_interface.HistoryService
}

// newFeederMonitoringController 创建馈线实时监视控制器实例
func newHistoryDataController(srv srv_interface.HistoryService) *historyDataController {
	return &historyDataController{
		historyService: srv,
	}
}

// listHisYcByCondition 查询采集点历史数据
// @Summary 查询采集点历史数据
// @Description 查询采集点历史数据，根据设备MRID列表和时间范围获取历史遥测数据
// @Tags 历史数据查询
// @Accept json
// @Produce json
// @Param historyRecordDTO body dataquery_api.HistoryRecordDTO true "历史记录查询参数"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.HistoryRecordVo}
// @Failure 400 {object} response.YfkResponse
// @Failure 500 {object} response.YfkResponse
// @Router /common/dataquery/history/listHisYcByCondition [post]
func (ctrl *historyDataController) listHisYcByCondition(c *gin.Context) {
	var req struct {
		// 采集点id（设备：点位）
		MridList []string `json:"mridList"`

		// 开始时间(2023-03-09 00:00:00)
		BeginTime string `json:"beginTime"`

		// 结束时间(2023-03-09 00:00:00)
		EndTime string `json:"endTime"`
	}
	// 绑定JSON请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数绑定失败"), nil)
		return
	}
	// 调用服务层方法
	result, err := ctrl.historyService.GetHistoryRecordVoList(c, req.MridList, req.BeginTime, req.EndTime)
	if err != nil {
		response.WriteYfkResponse(c, errors.Wrap(err, "查询历史数据失败"), nil)
		return
	}

	// 返回成功响应
	response.WriteYfkResponse(c, nil, result)
}
