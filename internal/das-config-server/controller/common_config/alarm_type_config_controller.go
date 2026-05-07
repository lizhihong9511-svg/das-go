package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type alarmTypeConfigController struct {
	//注入服务
	alarmTypeConfigService srv_interface.AlarmTypeConfigService
}

func newAlarmTypeConfigController(srv srv_interface.AlarmTypeConfigService) *alarmTypeConfigController {
	return &alarmTypeConfigController{
		alarmTypeConfigService: srv,
	}
}

func InstallAlarmTypeConfigRouter(router *gin.Engine) {
	g := router.Group("/config/base/alarmType")
	alarmTypeConfigCtrl := newAlarmTypeConfigController(service.NewService().AlarmTypeConfigService())
	g.GET("list", alarmTypeConfigCtrl.List)
}

func (ctrl alarmTypeConfigController) List(context *gin.Context) {
	mridType := context.Query("mridType")
	res, err := ctrl.alarmTypeConfigService.List(context, mridType)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
