package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaYxAlarmController struct {
	//注入服务
	scadaYxAlarmService srv_interface.ScadaYxAlarmService
}

func newScadaYxAlarmController(srv srv_interface.ScadaYxAlarmService) *scadaYxAlarmController {
	return &scadaYxAlarmController{
		scadaYxAlarmService: srv,
	}
}

func InstallScadaYxAlarmRouter(router *gin.Engine) {
	g := router.Group("/config/scada/yxAlarm")
	scadaYxAlarmCtrl := newScadaYxAlarmController(service.NewService().ScadaYxAlarmService())
	g.POST("add", scadaYxAlarmCtrl.Add)
	g.PATCH("update", scadaYxAlarmCtrl.Update)
	g.POST("delete", scadaYxAlarmCtrl.Delete)
	g.POST("batchDelete", scadaYxAlarmCtrl.BatchDelete)
	g.POST("getById", scadaYxAlarmCtrl.GetById)
}

func (c scadaYxAlarmController) Add(context *gin.Context) {
	var yxAlarm tscadayxalarm.TScadaYxAlarm
	if err := context.ShouldBindBodyWithJSON(&yxAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxAlarmService.Add(context, yxAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYxAlarmController) Update(context *gin.Context) {
	var yxAlarm tscadayxalarm.TScadaYxAlarm
	if err := context.ShouldBindBodyWithJSON(&yxAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxAlarmService.Update(context, yxAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYxAlarmController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxAlarmService.Delete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYxAlarmController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxAlarmService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYxAlarmController) GetById(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxAlarmService.GetById(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}
