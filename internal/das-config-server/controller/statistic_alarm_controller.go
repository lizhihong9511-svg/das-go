package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

/**
 * 告警统计
 */
type StatisticAlarmController struct {
	statisticAlarmService srv_interface.StatisticAlarmService
}

func newStatisticAlarmController(srv srv_interface.StatisticAlarmService) *StatisticAlarmController {
	return &StatisticAlarmController{
		statisticAlarmService: srv,
	}
}

// InstallStatisticAlarmRouter 安装智能告警规则路由
func InstallStatisticAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/statistic")
	statisticAlarmCtrl := newStatisticAlarmController(service.NewService().StatisticAlarmService())
	gxjc := router.Group("/config/gxjc/alarm")
	gxjc.GET("getZoneErrors", statisticAlarmCtrl.GetZoneAreaErrors)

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

	// 调用服务层
	result, err := ctrl.statisticAlarmService.RecordStatistic(context, equipmenttypeIdStr, subRegionMrid)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]int64](err.Error()))
		return
	}

	// 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

// PageRecord godoc
// @Summary      根据条件查询告警分页列表
// @Description  根据设备类型和子区域查询告警统计分页数据，支持SCU、FTU、DTU设备类型
// @Tags         告警统计
// @Accept       json
// @Produce      json
// @Param        page query int64 true "页码" example(1)
// @Param        rows query int64 true "每页条数" example(10)
// @Param        equipmenttypeId query int64 true "设备类型ID" example(1)
// @Param        subRegionMrid query string false "子区域MRID" example("subregion001")
// @Success      200 {object} common.ResultData{data=[]api.AlarmStatisticDto} "成功"
// @Router       /alarm/statistic/pageRecord [get]
func (ctrl *StatisticAlarmController) PageRecord(context *gin.Context) {
	// 获取参数
	pageStr := context.Query("page")
	rowsStr := context.Query("rows")
	equipmenttypeIdStr := context.Query("equipmenttypeId")
	subRegionMrid := context.Query("subRegionMrid")

	// 参数校验
	if pageStr == "" || rowsStr == "" || equipmenttypeIdStr == "" {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("分页参数和设备类型ID不能为空"))
		return
	}

	page, err := strconv.ParseInt(pageStr, 10, 64)
	if err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("页码格式错误"))
		return
	}

	rows, err := strconv.ParseInt(rowsStr, 10, 64)
	if err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("每页条数格式错误"))
		return
	}

	// 调用服务层
	alarmDtoList, total, _, err := ctrl.statisticAlarmService.PageRecord(context, page, rows, equipmenttypeIdStr, subRegionMrid)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteDasResponse(context, err, nil)
		return
	}

	// 返回成功结果（带分页信息）
	response.WriteDasResponse(context, nil, response.WrapDasResponsePage2(alarmDtoList, int(page), int(rows), int(total)))
}

func (ctrl *StatisticAlarmController) AlarmStatistic(context *gin.Context) {
	// 调用服务层获取告警统计数据
	result, err := ctrl.statisticAlarmService.AlarmStatistic(context)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) AlarmStatisticQuery(context *gin.Context) {
	// 1. 解析请求参数
	var req api.AlarmRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("请求参数解析失败: "+err.Error()))
		return
	}

	// 2. 调用服务层获取告警统计数据
	result, err := ctrl.statisticAlarmService.AlarmStatisticQuery(context, &req)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 3. 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) GetZoneAreaErrors(context *gin.Context) {
	// 1. 获取查询参数
	zoneAreaId := context.Query("zoneAreaId")

	// 2. 参数校验
	if zoneAreaId == "" {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("台区ID不能为空"))
		return
	}

	// 3. 调用服务层获取台区错误数据
	result, err := ctrl.statisticAlarmService.GetZoneAreaErrors(context, zoneAreaId)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 4. 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) GetZoneErrorStaticsByTime(context *gin.Context) {
	// 1. 解析请求参数
	var req api.ZoneErrorDTO
	if err := context.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("请求参数解析失败: "+err.Error()))
		return
	}

	// 2. 调用服务层获取台区错误统计数据
	result, err := ctrl.statisticAlarmService.GetZoneErrorStaticsByTime(context, &req)
	if err != nil {
		// Service 层返回错误，包装成 ResultData 失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 3. 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) GetZoneAreaErrorsByTime(context *gin.Context) {
	// 1. 获取查询参数
	zoneAreaIds := context.QueryArray("zoneAreaIds")
	startTime := context.Query("startTime")
	endTime := context.Query("endTime")
	errorType := context.Query("type")

	// 2. 参数校验
	if len(zoneAreaIds) == 0 {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("台区ID列表不能为空"))
		return
	}

	// 3. 调用服务层获取台区错误数据
	result, err := ctrl.statisticAlarmService.GetZoneAreaErrorsByTime(context, zoneAreaIds, startTime, endTime, errorType)
	if err != nil {
		// Service 层返回错误，包装成失败响应
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 4. 直接返回数据，不使用 ResultData 包装
	response.WriteYfkResponse(context, nil, result)
}

func (ctrl *StatisticAlarmController) GetRealTimeAlarm(context *gin.Context) {
	// 1. 解析请求参数
	var req api.RealTimeDTO
	if err := context.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("请求参数解析失败: "+err.Error()))
		return
	}

	// 2. 校验mridList是否为空
	if len(req.MridList) == 0 {
		response.WriteYfkResponse(context, nil, common.SuccessData(&api.PaginateVO{}))
		return
	}

	// 3. 调用服务层获取实时告警数据（带分页）
	result, err := ctrl.statisticAlarmService.GetRealTimeAlarm(context, &req)
	if err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 4. 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}

func (ctrl *StatisticAlarmController) GetRealTimeAlarmTotal(context *gin.Context) {
	// 1. 解析请求参数
	var req api.RealTimeDTO
	if err := context.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("请求参数解析失败: "+err.Error()))
		return
	}

	// 2. 校验mridList是否为空
	if len(req.MridList) == 0 {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}]("查询用户实时告警统计数据失败, mridList为空!"))
		return
	}

	// 3. 调用服务层获取实时告警统计数据
	result, err := ctrl.statisticAlarmService.GetRealTimeAlarmTotal(context, req.MridList)
	if err != nil {
		response.WriteYfkResponse(context, nil, common.Failure[map[string]interface{}](err.Error()))
		return
	}

	// 4. 返回成功结果
	response.WriteYfkResponse(context, nil, common.SuccessData(result))
}
