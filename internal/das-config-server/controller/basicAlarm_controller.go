package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/basicAlarm"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	_ "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type BasicAlarmController struct {
	//注入服务
	basicAlarmService srv_interface.BasicAlarmService
}

func newBasicAlarmController(srv srv_interface.BasicAlarmService) *BasicAlarmController {
	return &BasicAlarmController{
		basicAlarmService: srv,
	}
}

func InstallBasicAlarmRouter(router *gin.Engine) {
	g := router.Group("/alarm/basicAlarm")
	basicAlarmCtrl := newBasicAlarmController(service.NewService().BasicAlarmService())
	//g.POST("/add", basicAlarmCtrl.Add)
	//g.POST("/update", basicAlarmCtrl.Update)
	//g.GET("/delete", basicAlarmCtrl.Delete)
	//g.POST("/batchDelete", basicAlarmCtrl.BatchDelete)
	//g.GET("/list", basicAlarmCtrl.List)
	g.GET("/page", basicAlarmCtrl.Page)
	//g.POST("/listRegion", basicAlarmCtrl.ListRegion)
	// 基础告警信息查询接口
	g.GET("/basicAlarmInfo", basicAlarmCtrl.BasicAlarmInfo)
}

func (ctrl BasicAlarmController) Page(context *gin.Context) {
	var req basicAlarm.BasicAlarmReqPage
	err := context.ShouldBindQuery(&req)
	if err != nil {
		response.WriteDasResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}

	// 将BasicAlarmReqPage结构体参数转换为Page方法所需的具体参数
	pageNum := 1
	if req.Page != nil && *req.Page > 0 {
		pageNum = int(*req.Page)
	}

	pageSize := 10
	if req.Rows != nil && *req.Rows > 0 {
		pageSize = int(*req.Rows)
	}

	res, total, err := ctrl.basicAlarmService.Page(
		context,
		pageNum,
		pageSize,
		req.StationMrid,
		req.SubregionMrid,
		req.RadioAreaMrid,
		req.FeederMrid,
		req.OperationType,
		req.AlarmState,
		req.Keyword,
	)
	if err != nil {
		response.WriteDasResponse(context, err, nil)
		return
	}
	response.WriteDasResponse(context, nil, response.WrapDasResponsePage2(res, pageNum, pageSize, int(total)))
}

// BasicAlarmInfo 基础告警信息查询接口
// @Summary 基础告警信息查询
// @Description 分页查询基础告警信息并统计不同类型告警数量
// @Tags 基础告警管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param rows query int false "每页条数" default(10)
// @Param stationMrid query string false "厂站MRID"
// @Param subregionMrid query string false "子区域MRID"
// @Param radioAreaMrid query string false "台区MRID"
// @Param feederMrid query string false "馈线MRID"
// @Param operationType query int false "操作类型(-1表示全部)"
// @Param alarmState query int false "告警状态(-1表示全部)"
// @Param keyword query string false "关键字"
// @Success 200 {object} response.YfkResponse{data=api.TBasicAlarmDTO} "查询成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/basicAlarm/basicAlarmInfo [get]
func (ctrl *BasicAlarmController) BasicAlarmInfo(context *gin.Context) {
	var req basicAlarm.BasicAlarmReqPage
	err := context.ShouldBindQuery(&req)
	if err != nil {
		response.WriteCoreResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}

	// 将BasicAlarmReqPage结构体参数转换为BasicAlarmInfo方法所需的具体参数
	pageNum := 1
	if req.Page != nil && *req.Page > 0 {
		pageNum = int(*req.Page)
	}

	pageSize := 10
	if req.Rows != nil && *req.Rows > 0 {
		pageSize = int(*req.Rows)
	}

	res, err := ctrl.basicAlarmService.BasicAlarmInfo(
		context,
		pageNum,
		pageSize,
		req.StationMrid,
		req.SubregionMrid,
		req.RadioAreaMrid,
		req.FeederMrid,
		req.OperationType,
		req.AlarmState,
		req.Keyword,
	)
	if err != nil {
		response.WriteCoreResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
