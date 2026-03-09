package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// ReactivePowerControlController 无功控制控制器
type ReactivePowerControlController struct {
	reactivePowerService service.ReactivePowerControlService
}

// InstallReactivePowerControlRouter 注册无功控制路由
func InstallReactivePowerControlRouter(router *gin.Engine) {
	g := router.Group("/reactive")
	ctrl := newReactivePowerControlController(service.NewService().ReactivePowerControlService())
	g.GET("/getCourtsInfo", ctrl.GetCourtsInfo)
}

// newReactivePowerControlController 创建控制器
func newReactivePowerControlController(svc service.ReactivePowerControlService) *ReactivePowerControlController {
	return &ReactivePowerControlController{reactivePowerService: svc}
}

// GetCourtsInfo godoc
// @Summary     查询台区统计信息
// @Description 根据馈线ID查询该馈线下的台区统计信息
// @Tags        无功控制
// @Accept      json
// @Produce     json
// @Param       lineId query string true "馈线ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /reactive/getCourtsInfo [get]
func (c *ReactivePowerControlController) GetCourtsInfo(ctx *gin.Context) {
	lineId := ctx.Query("lineId")
	if lineId == "" {
		response.FailWithMessage(ctx, 400, "馈线ID不能为空")
		return
	}

	// 从请求头获取 token
	token := ctx.GetHeader("Authorization")

	result, err := c.reactivePowerService.GetCourtsInfo(ctx, lineId, token)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}
