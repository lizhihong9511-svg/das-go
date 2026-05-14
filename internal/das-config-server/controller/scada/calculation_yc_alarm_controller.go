package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type calculationYcAlarmController struct {
	//注入服务
	calculationYcAlarmService srv_interface.CalculationYcAlarmService
}

func newCalculationYcAlarmController(srv srv_interface.CalculationYcAlarmService) *calculationYcAlarmController {
	return &calculationYcAlarmController{
		calculationYcAlarmService: srv,
	}
}

func InstallCalculationYcAlarmRouter(router *gin.Engine) {
	g := router.Group("/config/calculation/calculationYcAlarm")
	calculationYcAlarmCtrl := newCalculationYcAlarmController(service.NewService().CalculationYcAlarmService())
	g.POST("add", calculationYcAlarmCtrl.Add)
	g.PATCH("update", calculationYcAlarmCtrl.Update)
	g.DELETE("delete", calculationYcAlarmCtrl.Delete)
	g.POST("batchDelete", calculationYcAlarmCtrl.BatchDelete)
	g.GET("getById", calculationYcAlarmCtrl.GetById)
}

// Add godoc
// @Summary      添加遥测告警计算点
// @Description  添加遥测告警计算点
// @Tags         遥测告警计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body tcalculationycalarm.TCalculationYcAlarm true "calculationYcAlarm"
// @Success      200 {object} int
// @Router       /config/calculation/add [post]
func (ctrl calculationYcAlarmController) Add(context *gin.Context) {
	var calculationYcAlarm tcalculationycalarm.TCalculationYcAlarm
	if err := context.ShouldBindBodyWithJSON(&calculationYcAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYcAlarmService.Add(context, calculationYcAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥测告警计算点
// @Description  更新遥测告警计算点
// @Tags         遥测告警计算点管理
// @Accept       json
// @Produce      json
// @Param        dto body tcalculationycalarm.TCalculationYcAlarm true "calculationYcAlarm"
// @Success      200 {object} int
// @Router       /config/calculation/update [patch]
func (ctrl calculationYcAlarmController) Update(context *gin.Context) {
	var calculationYcAlarm tcalculationycalarm.TCalculationYcAlarm
	if err := context.ShouldBindBodyWithJSON(&calculationYcAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYcAlarmService.Update(context, calculationYcAlarm)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥测告警计算点
// @Description  删除遥测告警计算点
// @Tags         遥测告警计算点管理
// @Accept       json
// @Produce      json
// @Param        id body int true "id"
// @Success      200 {object} int
// @Router       /config/calculation/delete [delete]
func (ctrl calculationYcAlarmController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.calculationYcAlarmService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除遥测告警计算点
// @Description  批量删除遥测告警计算点
// @Tags         遥测告警计算点管理
// @Accept       json
// @Produce      json
// @Param        mrids body api.BatchDeleteMridsDTO true "mrids"
// @Success      200 {object} int
// @Router       /config/calculation/batchDelete [post]
func (ctrl calculationYcAlarmController) BatchDelete(context *gin.Context) {
	var mridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&mridsDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYcAlarmService.BatchDelete(context, mridsDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetById godoc
// @Summary      根据id获取遥测告警计算点
// @Description  根据id获取遥测告警计算点
// @Tags         遥测告警计算点管理
// @Accept       json
// @Produce      json
// @Param        id body int true "id"
// @Success      200 {object} tcalculationycalarm.TCalculationYcAlarm
// @Router       /config/calculation/getById [get]
func (ctrl calculationYcAlarmController) GetById(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.calculationYcAlarmService.GetById(context, mrid)
	response.WriteYfkResponse(context, err, res)
}
