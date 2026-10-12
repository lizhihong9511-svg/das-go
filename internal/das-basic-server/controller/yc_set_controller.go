package controller

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type YcSetController struct {
	ycSetService service.YcSetService
}

func newYcSetController(ycSetService service.YcSetService) *YcSetController {
	return &YcSetController{ycSetService: ycSetService}
}

func InstallYcSetRouter(router *gin.Engine) {
	g := router.Group("/yc")
	ycSetCtrl := newYcSetController(service.NewService().YcSetService())
	g.POST("/newManualSetYc", ycSetCtrl.newManualSetYc)
}

// newManualSetYc 遥测置数-送检
// @Summary     遥测置数-送检
// @Description 遥测置数操作
// @Tags        遥测置数管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YcSetReqDTO true "置数参数"
// @Success     200 {object} response.ApiResult
// @Router      /yc/newManualSetYc [post]
func (c *YcSetController) newManualSetYc(ctx *gin.Context) {
	var dto api.YcSetReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	// 从header提取region并设置到dto.SubregionMrid（与Java YcController对齐）
	region := ctx.GetHeader("region")
	if region != "" {
		dto.SubregionMrid = region
	}

	ch, err := c.ycSetService.NewManualSetYc(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	_ = ch
	response.WriteApiResult(ctx, nil, true)
}
