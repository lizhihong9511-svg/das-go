package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	_ "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type HistoryAlarmController struct {
	historyAlarmService service.HistoryAlarmService
}

func newHistoryAlarmController(srv service.HistoryAlarmService) *HistoryAlarmController {
	return &HistoryAlarmController{
		historyAlarmService: srv,
	}
}

func InstallHistoryAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/history")
	historyAlarmCtrl := newHistoryAlarmController(service.NewService().HistoryAlarmService())

	// 根据时间范围和厂站ID分页查询
	g.GET("/page", historyAlarmCtrl.Page)
	// 根据条件分页查询
	g.POST("/pageByMrids", historyAlarmCtrl.PageByMrids)
	// 获取实时告警统计
	g.GET("/realTimeAlarmTotal", historyAlarmCtrl.GetRealTimeAlarmTotal)
	// 根据设备MRID列表分页查询
	g.POST("/queryByDeviceMrid", historyAlarmCtrl.QueryHistoryAlarmByDeviceMrid)
	// 根据馈线ID查询
	g.GET("/queryByFeederId", historyAlarmCtrl.QueryHistoryAlarmListByFeederId)
}

// Page 根据时间范围和厂站ID分页查询历史告警
func (ctrl HistoryAlarmController) Page(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	beginTimeStr := c.Query("beginTime")
	endTimeStr := c.Query("endTime")

	// 参数校验
	if beginTimeStr == "" || endTimeStr == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "beginTime和endTime不能为空"), nil)
		return
	}

	// 解析时间戳参数（支持秒级或毫秒级时间戳）
	beginTimestamp, err := strconv.ParseInt(beginTimeStr, 10, 64)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "beginTime格式错误，应为时间戳"), nil)
		return
	}

	endTimestamp, err := strconv.ParseInt(endTimeStr, 10, 64)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "endTime格式错误，应为时间戳"), nil)
		return
	}

	// 解析分页参数
	page := int64(1)
	rows := int64(10)
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.ParseInt(pageStr, 10, 64); err == nil && p > 0 {
			page = p
		}
	}
	if rowsStr := c.Query("rows"); rowsStr != "" {
		if r, err := strconv.ParseInt(rowsStr, 10, 64); err == nil && r > 0 {
			rows = r
		}
	}

	res, total, err := ctrl.historyAlarmService.Page(c, stationMrid, beginTimestamp, endTimestamp, page, rows)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res, response.WithYfkResponsePage(int(rows), int(total)))
}

// PageByMrids 根据条件分页查询历史告警
func (ctrl HistoryAlarmController) PageByMrids(c *gin.Context) {
	var req api.StatisticsDetailRealAlarmReqPage
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	res, total, err := ctrl.historyAlarmService.PageByMrids(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res, response.WithYfkResponsePage(int(*req.PageSize), int(total)))
}

// GetRealTimeAlarmTotal 获取实时告警统计
func (ctrl HistoryAlarmController) GetRealTimeAlarmTotal(c *gin.Context) {
	mrid := c.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "mrid不能为空"), nil)
		return
	}

	// 解析时间戳参数
	startOfDayTimestamp := parseInt64Param(c, "startOfDayTimestamp")
	endOfDayTimestamp := parseInt64Param(c, "endOfDayTimestamp")
	startOfWeekTimestamp := parseInt64Param(c, "startOfWeekTimestamp")
	endOfWeekTimestamp := parseInt64Param(c, "endOfWeekTimestamp")
	startOfMonthTimestamp := parseInt64Param(c, "startOfMonthTimestamp")
	endOfMonthTimestamp := parseInt64Param(c, "endOfMonthTimestamp")
	startOfYearTimestamp := parseInt64Param(c, "startOfYearTimestamp")
	endOfYearTimestamp := parseInt64Param(c, "endOfYearTimestamp")

	res, err := ctrl.historyAlarmService.GetRealTimeAlarmTotal(c, mrid,
		startOfDayTimestamp, endOfDayTimestamp,
		startOfWeekTimestamp, endOfWeekTimestamp,
		startOfMonthTimestamp, endOfMonthTimestamp,
		startOfYearTimestamp, endOfYearTimestamp)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res)
}

// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
func (ctrl HistoryAlarmController) QueryHistoryAlarmByDeviceMrid(c *gin.Context) {
	var req struct {
		DeviceMridList []string `json:"deviceMridList"`
		Page           int64    `json:"page"`
		Rows           int64    `json:"rows"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	if len(req.DeviceMridList) == 0 {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "deviceMridList不能为空"), nil)
		return
	}

	// 默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Rows <= 0 {
		req.Rows = 10
	}

	res, total, err := ctrl.historyAlarmService.QueryHistoryAlarmByDeviceMrid(c, req.DeviceMridList, req.Page, req.Rows)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res, response.WithYfkResponsePage(int(req.Rows), int(total)))
}

// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
func (ctrl HistoryAlarmController) QueryHistoryAlarmListByFeederId(c *gin.Context) {
	feederId := c.Query("feederId")
	if feederId == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "feederId不能为空"), nil)
		return
	}

	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")

	res, err := ctrl.historyAlarmService.QueryHistoryAlarmListByFeederId(c, feederId, beginTime, endTime)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res)
}

// parseInt64Param 解析int64类型的查询参数
func parseInt64Param(c *gin.Context, key string) int64 {
	value := c.Query(key)
	if value == "" {
		return 0
	}
	v, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return v
}
