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

// List godoc
// @Summary      列出所有告警类型
// @Description  列出所有告警类型
// @Tags         告警类型管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.AlarmTypeDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/alarmType/list [get]
func (ctrl alarmTypeConfigController) List(context *gin.Context) {
	mridType := context.Query("mridType")
	res, err := ctrl.alarmTypeConfigService.List(context, mridType)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
