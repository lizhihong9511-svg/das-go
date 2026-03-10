package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// LineBalanceController 馈线主动平衡控制器
type LineBalanceController struct {
	lineBalanceService service.LineBalanceService
}

// InstallLineBalanceRouter 注册馈线主动平衡路由
func InstallLineBalanceRouter(router *gin.Engine) {
	g := router.Group("/lineBalance")
	ctrl := newLineBalanceController(service.NewService().LineBalanceService())
	g.POST("/mockLineBalance", ctrl.MockLineBalance)
}

// newLineBalanceController 创建控制器
func newLineBalanceController(svc service.LineBalanceService) *LineBalanceController {
	return &LineBalanceController{lineBalanceService: svc}
}

// MockLineBalance godoc
// @Summary     模拟馈线主动平衡调试
// @Description 模拟馈线主动平衡调试
// @Tags        馈线主动平衡
// @Accept      json
// @Produce     json
// @Param       vo body api.MockLineBalanceVO true "模拟调试参数"
// @Success     200 {object} response.ApiResult "调试成功"
// @Router      /lineBalance/mockLineBalance [post]
func (c *LineBalanceController) MockLineBalance(ctx *gin.Context) {
	var vo api.MockLineBalanceVO
	if err := ctx.ShouldBindJSON(&vo); err != nil {
		response.FailWithMessage(ctx, 400, "参数绑定失败")
		return
	}

	result, err := c.lineBalanceService.MockLineBalance(ctx, &vo)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}
