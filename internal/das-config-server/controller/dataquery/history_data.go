package dataquery

import (
	"strings"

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
		routeGroup.POST("/getYxStatisticData", ctrl.getYxStatisticData)
		routeGroup.GET("/getHisotryYcLine", ctrl.getHisotryYcLine)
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

// getYxStatisticData 获取遥信统计数据
// @Summary 获取遥信统计数据
// @Description 根据点mrid列表和时间范围获取遥信统计数据
// @Tags 历史数据查询
// @Accept json
// @Produce json
// @Param statisticReqInfo body dataquery_api.StatisticReqInfo true "遥信统计数据查询参数"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.StatisticVo}
// @Router /common/dataquery/history/getYxStatisticData [post]
func (ctrl *historyDataController) getYxStatisticData(context *gin.Context) {
	var statisticReqInfo struct {
		// 点mrid列表,英文逗号分隔
		Ids string `json:"ids"`
		//统计周期(1->日统计,2->月统计,3->年统计)
		StatCycle string `json:"statCycle"`

		// 开始时间(2023-03-09 00:00:00)
		BeginTime string `json:"beginTime"`

		// 结束时间(2023-03-09 00:00:00)
		EndTime string `json:"endTime"`
	}
	if err := context.ShouldBindBodyWithJSON(&statisticReqInfo); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数绑定失败"), nil)
		return
	}
	result, err := ctrl.historyService.GetYxStatisticData(context, statisticReqInfo.Ids, statisticReqInfo.StatCycle, statisticReqInfo.BeginTime, statisticReqInfo.EndTime)
	if err != nil {
		response.WriteYfkResponse(context, errors.Wrap(err, "查询统计数据失败"), nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// getHisotryYcLine 获取历史遥测数据折线图数据
// @Summary 获取历史遥测数据折线图数据
// @Description 根据点mrid和时间范围获取历史遥测数据折线图数据
// @Tags 历史数据查询
// @Accept json
// @Produce json
// @Param resq query dataquery_api.HisotryYcLineReq true "历史遥测数据折线图数据查询参数"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.HisotryYcLineVo}
// @Router /common/dataquery/history/getHisotryYcLine [get]
func (ctrl *historyDataController) getHisotryYcLine(context *gin.Context) {
	var resq struct {
		//最大点数量
		MaxCount int64 `form:"maxCount" json:"maxCount"`
		// 点mrid
		Mrid string `form:"mrid" json:"mrid"`

		// 开始时间(2023-03-09)
		BeginTime string `form:"beginTime" json:"beginTime"`

		// 结束时间(2023-03-09)
		EndTime string `form:"endTime" json:"endTime"`
	}
	if err := context.ShouldBindQuery(&resq); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数绑定失败"), nil)
		return
	}
	resq.Mrid = strings.TrimSpace(resq.Mrid)
	resq.BeginTime = strings.TrimSpace(resq.BeginTime)
	resq.EndTime = strings.TrimSpace(resq.EndTime)
	result, err := ctrl.historyService.GetHisotryYcLine(context, resq.MaxCount, resq.Mrid, resq.BeginTime, resq.EndTime)
	if err != nil {
		response.WriteYfkResponse(context, errors.Wrap(err, "查询历史数据失败"), nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}
