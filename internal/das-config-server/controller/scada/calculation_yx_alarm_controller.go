package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type calculationYxAlarmController struct {
	//注入服务
	calculationYxAlarmService srv_interface.CalculationYxAlarmService
}

func newCalculationYxAlarmController(srv srv_interface.CalculationYxAlarmService) *calculationYxAlarmController {
	return &calculationYxAlarmController{
		calculationYxAlarmService: srv,
	}
}

func InstallCalculationYxAlarmRouter(router *gin.Engine) {
	g := router.Group("/config/calculation/CalculationYxAlarm")
	calculationYxAlarmCtrl := newCalculationYxAlarmController(service.NewService().CalculationYxAlarmService())
	g.POST("add", calculationYxAlarmCtrl.Add)
	g.PATCH("update", calculationYxAlarmCtrl.Update)
	g.DELETE("delete", calculationYxAlarmCtrl.Delete)
	g.POST("batchDelete", calculationYxAlarmCtrl.BatchDelete)
	g.GET("getById", calculationYxAlarmCtrl.GetById)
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
func (ctrl calculationYxAlarmController) Add(context *gin.Context) {
	var calculationYxAlarm tcalculationyxalarm.TCalculationYxAlarm
	if err := context.ShouldBindBodyWithJSON(&calculationYxAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYxAlarmService.Add(context, calculationYxAlarm)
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
func (ctrl calculationYxAlarmController) Update(context *gin.Context) {
	var calculationYxAlarm tcalculationyxalarm.TCalculationYxAlarm
	if err := context.ShouldBindBodyWithJSON(&calculationYxAlarm); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYxAlarmService.Update(context, calculationYxAlarm)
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
func (ctrl calculationYxAlarmController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, nil, false)
		return
	}
	res, err := ctrl.calculationYxAlarmService.Delete(context, mrid)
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
func (ctrl calculationYxAlarmController) BatchDelete(context *gin.Context) {
	var mridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&mridsDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.calculationYxAlarmService.BatchDelete(context, mridsDTO.Mrids)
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
func (ctrl calculationYxAlarmController) GetById(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.calculationYxAlarmService.GetById(context, mrid)
	response.WriteYfkResponse(context, err, res)
}
