package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	_ "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type FrequentAlarmController struct {
	// 注入服务
	frequentAlarmService srv_interface.FrequentAlarmService
}

func newFrequentAlarmController(srv srv_interface.FrequentAlarmService) *FrequentAlarmController {
	return &FrequentAlarmController{
		frequentAlarmService: srv,
	}
}

// InstallFrequentAlarmRouter 注册频繁告警路由
func InstallFrequentAlarmRouter(router *gin.Engine) {
	g := router.Group("/frequentAlarm")
	frequentAlarmCtrl := newFrequentAlarmController(service.NewService().FrequentAlarmService())
	// 频繁告警列表（分页查询）
	g.POST("/page", frequentAlarmCtrl.Page)
	// 手动恢复告警
	g.POST("/restoreAlarm", frequentAlarmCtrl.RestoreAlarm)
}

// Page 频繁告警列表（分页查询）
// @Summary 频繁告警列表
// @Description 分页查询频繁告警信息
// @Tags 频繁告警管理
// @Accept json
// @Produce json
// @Param request body api.FrequentAlarmQuery true "查询条件"
// @Success 200 {object} response.YfkResponse "查询成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/frequentAlarm/page [post]
func (ctrl *FrequentAlarmController) Page(context *gin.Context) {
	var req api.FrequentAlarmQuery
	err := context.ShouldBindJSON(&req)
	if err != nil {
		response.WriteDasResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}

	// 调用Service层查询频繁告警
	res, err := ctrl.frequentAlarmService.PageFrequentAlarm(context, &req)
	if err != nil {
		response.WriteDasResponse(context, err, nil)
		return
	}

	// 设置默认分页参数
	pageIndex := req.Page
	pageSize := req.Rows
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	response.WriteDasResponse(context, nil, response.WrapDasResponsePage2(res.Records, pageIndex, pageSize, int(res.Total)))
}

// RestoreAlarm 手动恢复告警
// @Summary 手动恢复告警
// @Description 根据ID列表批量恢复频繁告警
// @Tags 频繁告警管理
// @Accept json
// @Produce json
// @Param ids body []string true "告警ID列表"
// @Success 200 {object} response.YfkResponse{data=bool} "恢复成功"
// @Failure 400 {object} response.YfkResponse "请求错误"
// @Failure 500 {object} response.YfkResponse "内部服务器错误"
// @Router /alarm/frequentAlarm/restoreAlarm [post]
func (ctrl *FrequentAlarmController) RestoreAlarm(context *gin.Context) {
	var ids []string
	err := context.ShouldBindJSON(&ids)
	if err != nil {
		response.WriteCoreResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}

	// 调用Service层恢复告警
	res, err := ctrl.frequentAlarmService.RestoreAlarm(context, ids)
	if err != nil {
		response.WriteCoreResponse(context, err, nil)
		return
	}

	response.WriteYfkResponse(context, nil, res)
}
