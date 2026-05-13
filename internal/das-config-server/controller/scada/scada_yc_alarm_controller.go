package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaYcAlarmController struct {
	//注入服务
	scadaYcAlarmService srv_interface.ScadaYcAlarmService
}

func newScadaYcAlarmController(srv srv_interface.ScadaYcAlarmService) *scadaYcAlarmController {
	return &scadaYcAlarmController{
		scadaYcAlarmService: srv,
	}
}

func InstallScadaYcAlarmRouter(router *gin.Engine) {
	g := router.Group("/config/scada/ycAlarm")
	scadaYxAlarmCtrl := newScadaYcAlarmController(service.NewService().ScadaYcAlarmService())
	g.POST("add", scadaYxAlarmCtrl.Add)
	g.PATCH("update", scadaYxAlarmCtrl.Update)
	g.POST("delete", scadaYxAlarmCtrl.Delete)
	g.POST("batchDelete", scadaYxAlarmCtrl.BatchDelete)
	g.POST("getById", scadaYxAlarmCtrl.GetById)

}

// Add godoc
// @Summary      新增遥测点告警配置信息
// @Description  新增遥测点告警配置信息
// @Tags         遥测点告警管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaycalarm.TScadaYcAlarm true "ycAlarm"
// @Success      200 {object}
// @Router       /config/scada/ycAlarm/add [post]
func (c scadaYcAlarmController) Add(context *gin.Context) {
	var ycAlarm tscadaycalarm.TScadaYcAlarm
	if err := context.ShouldBindBodyWithJSON(&ycAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcAlarmService.Add(context, ycAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      修改遥测点告警配置信息
// @Description  修改遥测点告警配置信息
// @Tags         遥测点告警管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaycalarm.TScadaYcAlarm true "ycAlarm"
// @Success      200 {object}
// @Router       /config/scada/ycAlarm/update [patch]
func (c scadaYcAlarmController) Update(context *gin.Context) {
	var ycAlarm tscadaycalarm.TScadaYcAlarm
	if err := context.ShouldBindBodyWithJSON(&ycAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcAlarmService.Update(context, ycAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除遥测点告警配置信息
// @Description  删除遥测点告警配置信息
// @Tags         遥测点告警管理
// @Accept       json
// @Produce      json
// @Param        id body api.BatchDeleteMridsDTO true "id"
// @Success      200 {object}
// @Router       /config/scada/ycAlarm/delete [post]
func (c scadaYcAlarmController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcAlarmService.Delete(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除遥测点告警配置信息
// @Description  批量删除遥测点告警配置信息
// @Tags         遥测点告警管理
// @Accept       json
// @Produce      json
// @Param        ids body api.BatchDeleteMridsDTO true "ids"
// @Success      200 {object}
// @Router       /config/scada/ycAlarm/batchDelete [post]
func (c scadaYcAlarmController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcAlarmService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetById godoc
// @Summary      获取遥测点告警配置信息
// @Description  获取遥测点告警配置信息
// @Tags         遥测点告警管理
// @Accept       json
// @Produce      json
// @Param        id body api.BatchDeleteMridsDTO true "id"
// @Success      200 {object}
// @Router       /config/scada/ycAlarm/getById [post]
func (c scadaYcAlarmController) GetById(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcAlarmService.GetById(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
