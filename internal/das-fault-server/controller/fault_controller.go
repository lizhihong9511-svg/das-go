package controller

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/26
* @description: 故障管理控制器
 */

import (
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type FaultController struct {
	faultYKService service.FaultYKService
}

func newFaultController(faultYKService service.FaultYKService) *FaultController {
	return &FaultController{faultYKService: faultYKService}
}

func InstallFaultRouter(router *gin.Engine) {
	g := router.Group("/fault")
	faultCtrl := newFaultController(service.NewService().FaultYKService())
	g.POST("/faultYKCmd", faultCtrl.faultYKCmd)
}

func (c *FaultController) RegisterRoutes(r *gin.Engine) {
	g := r.Group("/fault")
	{
		g.POST("/faultYKCmd", c.faultYKCmd)
	}
}

// faultYKCmd 下发遥控命令
// @Summary     下发遥控命令
// @Description 根据faultId和faultStepType下发遥控命令
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       body body object true "请求参数：faultId,faultStepType"
// @Success     200 {object} response.DasResponse
// @Router      /fault/faultYKCmd [post]
func (c *FaultController) faultYKCmd(ctx *gin.Context) {
	faultID := ctx.Query("faultId")
	faultStepType := ctx.Query("faultStepType")

	if faultID == "" {
		core.WriteResponse(ctx, errors.WithCode(code.ErrValidation, "故障ID不能为空"), nil)
		return
	}

	result, err := c.faultYKService.FaultYKCmd(ctx, faultID, faultStepType)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}
