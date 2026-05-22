package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type voltageBaseController struct {
	//注入服务
	voltageBaseService srv_interface.VoltageBaseService
}

func newVoltageBaseController(srv srv_interface.VoltageBaseService) *voltageBaseController {
	return &voltageBaseController{
		voltageBaseService: srv,
	}
}

func InstallVoltageBaseRouter(router *gin.Engine) {
	g := router.Group("/config/base/voltageBase")
	sysTableConfigCtrl := newVoltageBaseController(service.NewService().VoltageBaseService())
	g.GET("list", sysTableConfigCtrl.List)
}

// List 获取电压等级基础配置列表
// @Summary 获取电压等级基础配置列表
// @Description 获取电压等级基础配置列表
// @Tags 电压等级基础配置
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /config/base/voltageBase/list [get]
func (ctrl voltageBaseController) List(context *gin.Context) {
	res, err := ctrl.voltageBaseService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
