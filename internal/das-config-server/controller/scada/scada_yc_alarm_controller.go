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
