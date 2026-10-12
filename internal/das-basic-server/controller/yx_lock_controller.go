package controller

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type YxLockController struct {
	yxLockService service.YxLockService
}

func newYxLockController(yxLockService service.YxLockService) *YxLockController {
	return &YxLockController{yxLockService: yxLockService}
}

func InstallYxLockRouter(router *gin.Engine) {
	g := router.Group("/yxLock")
	yxLockCtrl := newYxLockController(service.NewService().YxLockService())
	g.POST("/yxLock", yxLockCtrl.yxLock)
	g.POST("/yxUnlock", yxLockCtrl.yxUnlock)
}

// yxLock 遥信封锁
// @Summary     遥信封锁
// @Description 遥信封锁操作
// @Tags        遥信封锁解锁管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YxYcYkLockReqDTO true "封锁参数"
// @Success     200 {object} response.ApiResult
// @Router      /yxLock/yxLock [post]
func (c *YxLockController) yxLock(ctx *gin.Context) {
	var dto api.YxYcYkLockReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	if err := c.yxLockService.YxLock(ctx, token, status, &dto); err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}
	response.WriteApiResult(ctx, nil, true)
}

// yxUnlock 遥信解锁
// @Summary     遥信解锁
// @Description 遥信解锁操作
// @Tags        遥信封锁解锁管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.YxYcYkUnLockReqDTO true "解锁参数"
// @Success     200 {object} response.ApiResult
// @Router      /yxLock/yxUnlock [post]
func (c *YxLockController) yxUnlock(ctx *gin.Context) {
	var dto api.YxYcYkUnLockReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	if err := c.yxLockService.YxUnlock(ctx, token, status, &dto); err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}
	response.WriteApiResult(ctx, nil, true)
}
