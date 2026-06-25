package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/iot_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallFeederInstallPlanRouter(router *gin.Engine) {
	g := router.Group("/config/base/feederLineInstallationPlans")
	feederInstallPlanCtrl := newFeederInstallPlanController(service.NewService().IotLedgerService())
	g.GET("/page", feederInstallPlanCtrl.Page)
	g.POST("/syncPlansByFeederTable", feederInstallPlanCtrl.SyncPlansByFeederTable)
	g.POST("/update", feederInstallPlanCtrl.Update)
}

type FeederInstallPlanController struct {
	iotLedgerService srv_interface.IotLedgerService
}

func newFeederInstallPlanController(srv srv_interface.IotLedgerService) *FeederInstallPlanController {
	return &FeederInstallPlanController{iotLedgerService: srv}
}

func (c FeederInstallPlanController) Page(context *gin.Context) {
	var feederInstallPlanDTO iot_api.FeederInstallPlanDTO
	if err := context.ShouldBindQuery(&feederInstallPlanDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.ListFeederInstallPlansPage(context, feederInstallPlanDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

func (c FeederInstallPlanController) SyncPlansByFeederTable(context *gin.Context) {
	result, err := c.iotLedgerService.SyncPlansByFeederTable(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

func (c FeederInstallPlanController) Update(context *gin.Context) {
	var request iot_api.UpdateFeederLineInstallationPlanRequest
	if err := context.ShouldBindBodyWithJSON(&request); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.UpdateFeederLineInstallationPlan(context, request)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}
