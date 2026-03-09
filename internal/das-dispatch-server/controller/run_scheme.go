package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// RunSchemeController 线路运行方案控制器
type RunSchemeController struct {
	runSchemeService service.RunSchemeService
}

// InstallRunSchemeRouter 注册线路运行方案路由
func InstallRunSchemeRouter(router *gin.Engine) {
	g := router.Group("/runScheme")
	ctrl := newRunSchemeController(service.NewService().RunSchemeService())
	g.GET("/getRunScheme", ctrl.GetRunScheme)
}

// newRunSchemeController 创建控制器
func newRunSchemeController(svc service.RunSchemeService) *RunSchemeController {
	return &RunSchemeController{runSchemeService: svc}
}

// GetRunScheme godoc
// @Summary     获取线路运行方案
// @Description 根据图形ID获取线路运行方案
// @Tags        线路运行方案
// @Accept      json
// @Produce     json
// @Param       graphId query string true "图形ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /runScheme/getRunScheme [get]
func (c *RunSchemeController) GetRunScheme(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.FailWithMessage(ctx, 400, "图形ID不能为空")
		return
	}

	// 从请求头获取 token
	token := ctx.GetHeader("Authorization")

	result, err := c.runSchemeService.GetRunScheme(ctx, token, graphId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}
