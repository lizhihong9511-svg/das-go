package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type voltageBaseController struct {
	//注入服务
	voltageBaseService  srv_interface.VoltageBaseService
	voltageLevelService srv_interface.VoltageLevelService
}

func newVoltageBaseController(srv srv_interface.Service) *voltageBaseController {
	return &voltageBaseController{
		voltageBaseService:  srv.VoltageBaseService(),
		voltageLevelService: srv.VoltageLevelService(),
	}
}

func InstallVoltageBaseRouter(router *gin.Engine) {
	g := router.Group("/config/base/voltageBase")
	sysTableConfigCtrl := newVoltageBaseController(service.NewService())
	g.GET("list", sysTableConfigCtrl.List)
	g2 := router.Group("/config/base/voltageLevel")
	g2.GET("list", sysTableConfigCtrl.ListVoltageLevel)
}

// List godoc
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

// ListVoltageLevel godoc
// @Summary 获取电压等级列表
// @Description 获取电压等级列表
// @Tags 电压等级
// @Accept json
// @Produce json
// @Success 200 {object}
// @Router /config/base/voltageLevel/list [get]
func (ctrl voltageBaseController) ListVoltageLevel(context *gin.Context) {
	type VoltageLevelDTO struct {
		StationMrid string `json:"stationMrid"`
		VoltageBase *int64 `json:"voltageBase"`
		Name        string `json:"name"`
	}
	var voltageLevel VoltageLevelDTO
	if err := context.ShouldBindQuery(&voltageLevel); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.voltageLevelService.ListVoltageLevel(context, voltageLevel.StationMrid, voltageLevel.VoltageBase, voltageLevel.Name)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
