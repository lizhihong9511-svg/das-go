package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type alarmLevelConfigController struct {
	//注入服务
	alarmLevelConfigService srv_interface.AlarmLevelConfigService
}

func newAlarmLevelConfigController(srv srv_interface.AlarmLevelConfigService) *alarmLevelConfigController {
	return &alarmLevelConfigController{
		alarmLevelConfigService: srv,
	}
}

func InstallAlarmLevelConfigRouter(router *gin.Engine) {
	g := router.Group("/config/base/alarmLevel")
	alarmLevelConfigCtrl := newAlarmLevelConfigController(service.NewService().AlarmLevelConfigService())
	g.GET("list", alarmLevelConfigCtrl.List)
	g.GET("page", alarmLevelConfigCtrl.Page)
	g.POST("update", alarmLevelConfigCtrl.Update)
	g.GET("resetColor", alarmLevelConfigCtrl.ResetColor)
}

func (ctrl alarmLevelConfigController) List(context *gin.Context) {
	res, err := ctrl.alarmLevelConfigService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl alarmLevelConfigController) Page(context *gin.Context) {
	page := context.Query("page")
	rows := context.Query("rows")
	name := context.Query("name")
	if page == "" || rows == "" {
		response.WriteYfkResponse(context, errors.New("参数错误"), nil)
		return
	}
	newRows, _ := strconv.Atoi(rows)
	newPage, _ := strconv.Atoi(page)
	res, total, err := ctrl.alarmLevelConfigService.Page(context, newPage, newRows, name)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(newRows, total))
}

func (ctrl alarmLevelConfigController) Update(context *gin.Context) {
	var alarmLevelConfig tbasealarmlevel.TBaseAlarmLevel
	if err := context.ShouldBindBodyWithJSON(&alarmLevelConfig); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "参数错误"), nil)
		return
	}
	res, err := ctrl.alarmLevelConfigService.Update(context, alarmLevelConfig)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl alarmLevelConfigController) ResetColor(context *gin.Context) {
	id := context.Query("id")
	res, err := ctrl.alarmLevelConfigService.ResetColor(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
