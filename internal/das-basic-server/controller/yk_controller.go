package controller

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type YkController struct {
	ykService service.YkService
}

func newYkController(ykService service.YkService) *YkController {
	return &YkController{ykService: ykService}
}

func InstallYkRouter(router *gin.Engine) {
	g := router.Group("/yk")
	ykCtrl := newYkController(service.NewService().YkService())
	g.POST("/ykCancelControl", ykCtrl.ykCancelControl)
	g.POST("/ykPreControl", ykCtrl.ykPreControl)
	g.POST("/ykExecuteControl", ykCtrl.ykExecuteControl)
}

// ykCancelControl 遥控取消
// @Summary     遥控取消
// @Description 遥控取消操作
// @Tags        遥控操作
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YkReqDTO true "遥控参数"
// @Success     200 {object} response.ApiResult
// @Router      /yk/ykCancelControl [post]
func (c *YkController) ykCancelControl(ctx *gin.Context) {
	var dto api.YkReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	if err := c.ykService.YkCancelControl(ctx, token, status, &dto); err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, true)
}

// ykPreControl 遥控预置
// @Summary     遥控预置
// @Description 遥控预置操作
// @Tags        遥控操作
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YkReqDTO true "遥控参数"
// @Success     200 {object} response.ApiResult
// @Router      /yk/ykPreControl [post]
func (c *YkController) ykPreControl(ctx *gin.Context) {
	var dto api.YkReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	if err := c.ykService.YkPreControl(ctx, token, status, &dto); err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, true)
}

// ykExecuteControl 遥控执行
// @Summary     遥控执行
// @Description 遥控执行操作
// @Tags        遥控操作
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YkReqDTO true "遥控参数"
// @Success     200 {object} response.ApiResult
// @Router      /yk/ykExecuteControl [post]
func (c *YkController) ykExecuteControl(ctx *gin.Context) {
	var dto api.YkReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	if err := c.ykService.YkExecuteControl(ctx, token, status, &dto); err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, true)
}
