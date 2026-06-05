package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// ControlAssessController 控制评价相关接口
type ControlAssessController struct {
	controlAssessService service.ControlAssessService
}

// InstallControlAssessRouter 控制评价接口路由注册
func InstallControlAssessRouter(router *gin.Engine) {
	g := router.Group("/assess")
	controlAssessCtrl := newControlAssessController(service.NewService().ControlAssessService())
	g.GET("/queryActivePower", controlAssessCtrl.GetActiveControlAssess)
	g.GET("/queryReactivePower", controlAssessCtrl.GetReactiveControlAssess)
}

func newControlAssessController(controlAssessService service.ControlAssessService) *ControlAssessController {
	return &ControlAssessController{controlAssessService: controlAssessService}
}

// GetActiveControlAssess godoc
// @Summary     获取有功控制评价信息
// @Description 根据台区ID获取控制评价信息，包括日控制次数、准确响应率、响应延迟时间、控制精度、投入率、在线率等
// @Tags        控制评价管理
// @Accept      json
// @Produce     json
// @Param       area_id query string false "台区ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /assess/queryActivePower [get]
func (c *ControlAssessController) GetActiveControlAssess(ctx *gin.Context) {
	regionId := ctx.GetHeader("region")
	result, err := c.controlAssessService.GetActiveControlAssess(ctx, regionId, enums.AssessActive)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetReactiveControlAssess godoc
// @Summary     获取无功控制评价信息
// @Description 根据台区ID获取控制评价信息，包括日控制次数、准确响应率、响应延迟时间、控制精度、投入率、在线率等
// @Tags        控制评价管理
// @Accept      json
// @Produce     json
// @Param       area_id query string false "台区ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /assess/queryReactivePower [get]
func (c *ControlAssessController) GetReactiveControlAssess(ctx *gin.Context) {
	regionId := ctx.GetHeader("region")
	result, err := c.controlAssessService.GetReactiveControlAssess(ctx, regionId, enums.AssessReactive)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}
