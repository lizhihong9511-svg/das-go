package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

/**
 * 告警统计
 */
type StatisticAlarmController struct {
	statisticAlarmService service.StatisticAlarmService
}

func newStatisticAlarmController(srv service.StatisticAlarmService) *StatisticAlarmController {
	return &StatisticAlarmController{
		statisticAlarmService: srv,
	}
}

// InstallStatisticAlarmRouter 安装智能告警规则路由
func InstallStatisticAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/statistic")
	statisticAlarmCtrl := newStatisticAlarmController(service.NewService().StatisticAlarmService())

	//告警统计
	g.GET("/recordStatistic", statisticAlarmCtrl.RecordStatistic)
	// 根据条件查询分页
	g.GET("/pageRecord", statisticAlarmCtrl.PageRecord)
	// 告警统计-配网
	g.GET("/alarmStatistic", statisticAlarmCtrl.AlarmStatistic)
	// 根据条件统计告警-配网
	g.POST("/alarmStatisticQuery", statisticAlarmCtrl.AlarmStatisticQuery)
	// 查询台区异常数据
	g.GET("/getZoneAreaErrors", statisticAlarmCtrl.GetZoneAreaErrors)
	//查询指定时间内台区异常数据
	g.POST("/getZoneErrorStaticsByTime", statisticAlarmCtrl.GetZoneErrorStaticsByTime)
	//查询台区异常数据
	g.GET("/getZoneAreaErrorsByTime", statisticAlarmCtrl.GetZoneAreaErrorsByTime)
	//查询用户实时告警数据
	g.POST("/getRealTimeAlarm", statisticAlarmCtrl.GetRealTimeAlarm)
	//查询用户实时告警统计数据
	g.POST("/getRealTimeAlarmTotal", statisticAlarmCtrl.GetRealTimeAlarmTotal)
}

func (ctrl *StatisticAlarmController) RecordStatistic(context *gin.Context) {
	// 获取参数
	equipmenttypeIdStr := context.Query("equipmenttypeId")
	subRegionMrid := context.Query("subRegionMrid")

	// 参数校验
	if equipmenttypeIdStr == "" {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]int64]("设备类型ID不能为空"))
		return
	}

	equipmenttypeId, err := strconv.ParseInt(equipmenttypeIdStr, 10, 64)
	if err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]int64]("设备类型ID格式错误"))
		return
	}

	// 调用服务层
	result, err := ctrl.statisticAlarmService.RecordStatistic(context, equipmenttypeId, subRegionMrid)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]int64](err.Error()))
		return
	}

	// 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) PageRecord(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) AlarmStatistic(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) AlarmStatisticQuery(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) GetZoneAreaErrors(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) GetZoneErrorStaticsByTime(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) GetZoneAreaErrorsByTime(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) GetRealTimeAlarm(context *gin.Context) {

}

func (ctrl *StatisticAlarmController) GetRealTimeAlarmTotal(context *gin.Context) {

}
