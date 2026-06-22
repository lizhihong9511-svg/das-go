package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

func InstallMicrogridConfigRouter(router *gin.Engine) {
	g := router.Group("/microgrid/config")
	microgridCtrl := newMicrogridConfigController(service.NewService().MicrogridConfigService())
	g.POST("/strategyAdd", microgridCtrl.StrategyAdd)
	g.GET("/strategyList", microgridCtrl.StrategyList)
}

type MicrogridConfigController struct {
	microgridConfigService srv_interface.MicrogridConfigService
}

func newMicrogridConfigController(srv srv_interface.MicrogridConfigService) *MicrogridConfigController {
	return &MicrogridConfigController{microgridConfigService: srv}
}

// StrategyAdd godoc
// @Summary 添加微电网策略
// @Description 添加微电网策略
// @Tags         微网策略配置接口
// @Accept       json
// @Produce      json
// @Param        strategyVoList body []*teconomicstrategy.TEconomicStrategy true "策略列表"
// @Success      200 {object}
// @Router       /microgrid/config/strategyAdd [post]
func (c MicrogridConfigController) StrategyAdd(context *gin.Context) {
	var strategyVoList []*api.EconomicStrategyVo
	if err := context.ShouldBindBodyWithJSON(&strategyVoList); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.microgridConfigService.StrategyAdd(context, strategyVoList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// StrategyList godoc
// @Summary 获取微电网策略列表
// @Description 获取微电网策略列表
// @Tags         微网策略配置接口
// @Accept       json
// @Produce      json
// @Param        microgridMrid query string true "微电网ID"
// @Success      200 {object}
// @Router       /microgrid/config/strategyList [get]
func (c MicrogridConfigController) StrategyList(context *gin.Context) {
	microgridMrid := context.Query("microgridMrid")
	result, err := c.microgridConfigService.StrategyList(context, microgridMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)

}
