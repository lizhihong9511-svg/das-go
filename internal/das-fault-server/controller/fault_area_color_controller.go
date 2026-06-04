package controller

import (
	"strconv"

	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 15:30
 * @desc
 * @version 1.0
 */

type FaultAreaColorController struct {
	faultAreaColorService service.FaultAreaColorService
}

func newFaultAreaColorController(faultAreaColorService service.FaultAreaColorService) *FaultAreaColorController {
	return &FaultAreaColorController{faultAreaColorService: faultAreaColorService}
}

func InstallFaultAreaColorRouter(router *gin.Engine) {
	g := router.Group("/faultAreaColor")
	faultAreaColorCtrl := newFaultAreaColorController(service.NewService().FaultAreaColorService())

	//注册路由，保存控制参数配置
	g.GET("/getAreaColor", faultAreaColorCtrl.getAreaColor)
}

func (c *FaultAreaColorController) getAreaColor(ctx *gin.Context) {
	faultId := ctx.Query("faultId")
	typeVal, err := strconv.Atoi(ctx.Query("type"))

	colorList, err := c.faultAreaColorService.GetAreaColor(ctx, faultId, typeVal)
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}

	// 4. 返回成功结果（等价 ApiResult.ok）
	response.WriteDasResponse(ctx, nil, colorList)
}
