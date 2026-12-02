package controller

import (
	"net/http"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	_ "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type HistoryAlarmController struct {
	historyAlarmService   srv_interface.HistoryAlarmService
	unifiedHistoryService srv_interface.UnifiedHistoryService
}

func newHistoryAlarmController(srv srv_interface.Service) *HistoryAlarmController {
	return &HistoryAlarmController{
		historyAlarmService:   srv.HistoryAlarmService(),
		unifiedHistoryService: srv.UnifiedHistoryService(),
	}
}

func InstallHistoryAlarmRouter(router *gin.Engine) {
	srv := service.NewService()
	historyAlarmCtrl := newHistoryAlarmController(srv)

	// 路由前缀统一为 /alarm/history；本 controller 同时承载告警 + 统一历史（SOE）。
	// SOE 端点：POST /alarm/history/querySOEPage（数据来源：告警 + 操作 + 故障 三源聚合）
	g := router.Group("/alarm/history")
	// 根据时间范围和厂站ID分页查询
	g.GET("/page", historyAlarmCtrl.Page)
	// 根据条件分页查询
	g.POST("/pageByMrids", historyAlarmCtrl.PageByMrids)
	// 查询历史告警BY设备mrids
	g.POST("/queryHistoryAlarmByDeviceMrid", historyAlarmCtrl.QueryHistoryAlarmByDeviceMrid)
	// 根据馈线ID查询
	g.POST("/queryHistoryAlarmListByFeederId", historyAlarmCtrl.QueryHistoryAlarmListByFeederId)
	// 通过条件查询历史告警数据
	g.GET("/queryHistoryAlarm", historyAlarmCtrl.QueryHistoryAlarm)
	// 分页查询历史告警-配网
	g.POST("/queryHistoryAlarmPage", historyAlarmCtrl.QueryHistoryAlarmPage)
	// 查询用户实时告警数据
	g.POST("/queryRealAlarmPage", historyAlarmCtrl.QueryRealAlarmPage)
	// 告警确认
	g.POST("/confirmAlarm", historyAlarmCtrl.ConfirmAlarm)
	// 根据电源ID获取告警信息
	g.POST("/getAlarmByPowerId", historyAlarmCtrl.GetAlarmByPowerId)

	// 统一历史（SOE）查询：与告警共用 HistoryAlarmController；三源聚合
	// （见 service.unifiedHistoryService）。
	g.POST("/querySOEPage", historyAlarmCtrl.QuerySOEPage)
}

// QuerySOEPage SOE 记录查询（告警 + 操作 + 故障 三源聚合）。
//
// @Summary      SOE 记录查询（告警 + 操作 + 故障 三源聚合）
// @Description  按时间范围 + 设备/馈线/厂站条件，把"告警 / 操作 / 故障"三源数据聚合成统一时间序列返回
// @Tags         SOE 统一历史
// @Accept       json
// @Produce      json
// @Param        request body history.UnifiedHistoryReqDTO true "查询条件"
// @Success      200 {object} response.YfkResponse{data=history.IPageUnifiedHistoryRecordVO}
// @Router       /alarm/history/querySOEPage [post]
func (ctrl *HistoryAlarmController) QuerySOEPage(c *gin.Context) {
	var req history.UnifiedHistoryReqDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// region 优先取 header（与 das-fault-server 约定一致），其次取 body
	if req.Region == "" {
		req.Region = c.GetHeader("region")
	}

	result, err := ctrl.unifiedHistoryService.QuerySOERecord(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result,
		response.WithYfkResponsePage(req.PageSize, int(result.Total)))
}

// Page 根据时间范围和厂站ID分页查询历史告警
func (ctrl HistoryAlarmController) Page(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	beginTimeStr := c.Query("beginTime")
	endTimeStr := c.Query("endTime")

	// 参数校验
	if beginTimeStr == "" || endTimeStr == "" {
		writeHistoryAlarmValidation(c, configerr.HistoryErrTimeRangeRequired)
		return
	}

	// 解析时间戳参数（支持秒级或毫秒级时间戳）
	beginTimestamp, err := strconv.ParseInt(beginTimeStr, 10, 64)
	if err != nil {
		writeHistoryAlarmValidation(c, configerr.HistoryErrStartTimestampInvalid)
		return
	}

	endTimestamp, err := strconv.ParseInt(endTimeStr, 10, 64)
	if err != nil {
		writeHistoryAlarmValidation(c, configerr.HistoryErrEndTimestampInvalid)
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
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, int(page), int(rows), int(total)))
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
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, int(*req.PageNo), int(*req.PageSize), int(total)))
}

// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
func (ctrl HistoryAlarmController) QueryHistoryAlarmByDeviceMrid(c *gin.Context) {
	var alarmRequest api.AlarmRequest
	if err := c.ShouldBindJSON(&alarmRequest); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	deviceMridList := alarmRequest.EquipmentMrids
	page := int64(alarmRequest.PageIndex)
	size := int64(alarmRequest.PageSize)

	// 设置默认值
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	if len(deviceMridList) == 0 {
		writeHistoryAlarmValidation(c, configerr.HistoryErrDeviceMRIDListRequired)
		return
	}

	res, total, err := ctrl.historyAlarmService.QueryHistoryAlarmByDeviceMrid(c, deviceMridList, page, size)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res, response.WithYfkResponsePage(int(size), int(total)))
}

// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
func (ctrl HistoryAlarmController) QueryHistoryAlarmListByFeederId(c *gin.Context) {
	feederId := c.Query("feederId")
	if feederId == "" {
		writeHistoryAlarmValidation(c, configerr.HistoryErrFeederIDRequired)
		return
	}

	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	// 参数校验
	if beginTime == "" || endTime == "" {
		writeHistoryAlarmValidation(c, configerr.HistoryErrTimeRangeRequired)
		return
	}

	res, err := ctrl.historyAlarmService.QueryHistoryAlarmListByFeederId(c, feederId, beginTime, endTime)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res)
}

func (h *HistoryAlarmController) QueryHistoryAlarm(c *gin.Context) {
	var req api.QueryHistoryAlarmRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	result, err := h.historyAlarmService.QueryHistoryAlarm(
		c,
		req.Page,
		req.Size,
		req.StartTime,
		req.EndTime,
		req.SubregionMrid,
		req.FeederMrid,
		req.StationMrid,
	)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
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

// QueryHistoryAlarmPage 分页查询历史告警-配网
// @Summary 分页查询历史告警
// @Description 根据多种条件分页查询历史告警信息
// @Tags 历史告警管理
// @Accept json
// @Produce json
// @Param request body api.AlarmRequest true "查询条件"
// @Success 200 {object} response.YfkResponse{data=[]api.HistoryAlarmVO} "查询成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/history/queryHistoryAlarmPage [post]
func (ctrl *HistoryAlarmController) QueryHistoryAlarmPage(c *gin.Context) {
	var req api.AlarmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 设置默认分页参数
	if req.PageIndex <= 0 {
		req.PageIndex = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	res, total, err := ctrl.historyAlarmService.QueryHistoryAlarmPage(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, req.PageIndex, req.PageSize, int(total)))
}

// QueryRealAlarmPage 查询用户实时告警数据（分页）
// @Summary 查询用户实时告警数据（分页）
// @Description 根据条件查询用户侧设备实时告警列表（当天数据）
// @Tags 历史告警管理
// @Accept json
// @Produce json
// @Param alarmRequest body api.AlarmRequest true "告警查询请求"
// @Success 200 {object} response.YfkResponse{data=[]api.HistoryAlarmVO} "查询成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/history/queryRealAlarmPage [post]
func (ctrl *HistoryAlarmController) QueryRealAlarmPage(c *gin.Context) {
	var req api.AlarmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 设置当天的开始时间和结束时间（对应Java的LocalDateTime.now().with(LocalTime.MIN/MAX)）
	now := time.Now()
	startTime := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endTime := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())

	// 格式化为 "yyyy-MM-dd HH:mm:ss" 格式
	req.StartTime = startTime.Format("2006-01-02 15:04:05")
	req.EndTime = endTime.Format("2006-01-02 15:04:05")

	// 设置默认分页参数
	if req.PageIndex <= 0 {
		req.PageIndex = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 调用分页查询方法
	res, total, err := ctrl.historyAlarmService.QueryHistoryAlarmPage(c, &req)
	if err != nil {
		response.WriteDasResponse(c, err, nil)
		return
	}

	response.WriteDasResponse(c, nil, response.WrapDasResponsePage2(res, req.PageIndex, req.PageSize, int(total)))
}

// ConfirmAlarm 告警确认
// @Summary 告警确认
// @Description 确认单个或多个历史告警，支持全部确认
// @Tags 历史告警管理
// @Accept json
// @Produce json
// @Param request body api.AlarmConfirmVO true "确认信息"
// @Success 200 {object} response.YfkResponse{data=bool} "确认成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/history/confirmAlarm [post]
func (ctrl *HistoryAlarmController) ConfirmAlarm(c *gin.Context) {
	var req api.AlarmConfirmVO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	res, err := ctrl.historyAlarmService.ConfirmAlarm(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res)
}

// GetAlarmByPowerId 根据电源ID获取告警信息
// @Summary 根据电源ID获取告警信息
// @Description 根据电源（台区）ID分页查询告警信息
// @Tags 历史告警管理
// @Accept json
// @Produce json
// @Param id query string true "电源ID（台区MRID）"
// @Param pageIndex query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.YfkResponse{data=[]api.HistoryAlarmVO} "查询成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/history/getAlarmByPowerId [post]
func (ctrl *HistoryAlarmController) GetAlarmByPowerId(c *gin.Context) {
	var req struct {
		Id        string `json:"id" binding:"required"`
		PageIndex int    `json:"pageIndex"`
		PageSize  int    `json:"pageSize"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}

	// 参数校验
	if req.Id == "" {
		writeHistoryAlarmValidation(c, configerr.HistoryErrPowerSourceIDRequired)
		return
	}

	// 设置默认分页参数
	if req.PageIndex <= 0 {
		req.PageIndex = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	res, total, err := ctrl.historyAlarmService.GetAlarmByPowerId(c, req.PageIndex, req.PageSize, req.Id)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, res, response.WithYfkResponsePage(req.PageSize, int(total)))
}

func writeHistoryAlarmValidation(c *gin.Context, value int) {
	err := configerr.New(value, bizerr.ResponsePolicy{HTTPStatus: http.StatusBadRequest, Success: true})
	response.WriteYfkResponse(c, err, nil)
}
