package controller

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type YxSetController struct {
	yxSetService service.YxSetService
}

func newYxSetController(yxSetService service.YxSetService) *YxSetController {
	return &YxSetController{yxSetService: yxSetService}
}

func InstallYxSetRouter(router *gin.Engine) {
	g := router.Group("/yx")
	yxSetCtrl := newYxSetController(service.NewService().YxSetService())
	g.POST("/newManualSetYx", yxSetCtrl.newManualSetYx)
	g.POST("/batchManualSetYx", yxSetCtrl.batchManualSetYx)
	g.POST("/simulateControlWithSnap", yxSetCtrl.simulateControlWithSnap)
}

// newManualSetYx 遥信置位-送检
// @Summary     遥信置位-送检
// @Description 单条遥信置位操作
// @Tags        遥信置位管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YxSetReqDTO true "置位参数"
// @Success     200 {object} response.ApiResult
// @Router      /yx/newManualSetYx [post]
func (c *YxSetController) newManualSetYx(ctx *gin.Context) {
	var dto api.YxSetReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	ch, err := c.yxSetService.NewManualSetYx(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	_ = ch
	response.WriteApiResult(ctx, nil, true)
}

// batchManualSetYx 遥信批量置位-送检
// @Summary     遥信批量置位-送检
// @Description 批量遥信置位操作
// @Tags        遥信置位管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body []api.YxSetReqDTO true "批量置位参数"
// @Success     200 {object} response.ApiResult
// @Router      /yx/batchManualSetYx [post]
func (c *YxSetController) batchManualSetYx(ctx *gin.Context) {
	var list []*api.YxSetReqDTO
	if err := ctx.ShouldBindJSON(&list); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	ch, err := c.yxSetService.BatchManualSetYx(ctx, token, status, list)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	_ = ch
	response.WriteApiResult(ctx, nil, true)
}

// simulateControlWithSnap 遥信置位-断面适配
// @Summary     遥信置位-断面适配
// @Description 断面态遥信置位：校验断面挂牌禁止合/禁止分属性后，直接修改断面遥信值（对齐Java YxController#simulateControlWithSnap）
// @Tags        遥信置位管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YxSetWithSnapDTO true "断面遥信置位参数"
// @Success     200 {object} response.ApiResult
// @Router      /yx/simulateControlWithSnap [post]
func (c *YxSetController) simulateControlWithSnap(ctx *gin.Context) {
	var dto api.YxSetWithSnapDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	_, status := extractTokenAndStatus(ctx)

	ok, err := c.yxSetService.SimulateControlWithSnap(ctx, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, ok)
}
