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
	faultYKService  service.FaultYKService
	faBasicFunction *service.FaBasicFunction
}

func newFaultController(faultYKService service.FaultYKService, faBasicFunction *service.FaBasicFunction) *FaultController {
	return &FaultController{faultYKService: faultYKService, faBasicFunction: faBasicFunction}
}

func InstallFaultRouter(router *gin.Engine) {
	g := router.Group("/fault")
	svc := service.NewService()
	faultCtrl := newFaultController(svc.FaultYKService(), svc.FaBasicFunction())
	g.POST("/faultYKCmd", faultCtrl.faultYKCmd)
	g.GET("/getAllFaAreaColour", faultCtrl.getAllFaAreaColour)
	g.POST("/getAllFaDevColour", faultCtrl.getAllFaDevColour)
}

// getAllFaAreaColour 实时获取故障区间所有设备实时着色
// @Summary     实时获取故障区间所有设备实时着色
// @Description 从Redis读取 t_fa_area_alllsonline 的hash数据，返回馈线段ID与名称列表
// @Tags        故障处理
// @Produce     json
// @Success     200 {object} response.DasResponse
// @Router      /fault/getAllFaAreaColour [get]
func (c *FaultController) getAllFaAreaColour(ctx *gin.Context) {
	if c.faBasicFunction == nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrValidation, "故障基础功能未初始化"), nil)
		return
	}

	result, err := c.faBasicFunction.GetLsColour()
	if err != nil {
		response.WriteDasResponse(ctx, err, nil)
		return
	}
	response.WriteDasResponse(ctx, nil, result)
}

// getAllFaDevColour 实时获取故障设备实时着色
// @Summary     实时获取故障设备实时着色
// @Description 根据设备ID列表查询实时着色结果，body为设备ID数组（可为空）
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       body body []string false "设备ID列表"
// @Success     200 {object} response.DasResponse
// @Router      /fault/getAllFaDevColour [post]
func (c *FaultController) getAllFaDevColour(ctx *gin.Context) {
	if c.faBasicFunction == nil {
		core.WriteResponse(ctx, errors.WithCode(code.ErrValidation, "故障基础功能未初始化"), nil)
		return
	}

	var devlist []string
	if err := ctx.ShouldBindJSON(&devlist); err != nil && err.Error() != "EOF" {
		core.WriteResponse(ctx, errors.WithCode(code.ErrValidation, "参数解析失败: "+err.Error()), nil)
		return
	}

	result := c.faBasicFunction.GetDevColour(ctx.Request.Context(), devlist)
	response.WriteDasResponse(ctx, nil, result)
}

// faultYKCmd 下发遥控命令
// @Summary     下发遥控命令
// @Description 根据faultId和faultStepType下发遥控命令
// @Tags        故障处理
// @Accept      json
// @Produce     json
// @Param       faultId query string true "故障ID"
// @Param       faultStepType query string false "故障步骤类型"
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
