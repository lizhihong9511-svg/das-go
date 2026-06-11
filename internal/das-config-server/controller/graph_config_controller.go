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

func InstallGraphConfigRouter(router *gin.Engine) {
	g := router.Group("/config/base/graph")
	graphCtrl := newGraphConfigController(service.NewService().GraphConfigService())
	g.POST("/updateGraphId", graphCtrl.UpdateGraphId)
	g.POST("/getBalanceConfig", graphCtrl.GetBalanceConfig)
}

type GraphConfigController struct {
	graphConfigService srv_interface.GraphConfigService
}

func newGraphConfigController(srv srv_interface.GraphConfigService) *GraphConfigController {
	return &GraphConfigController{graphConfigService: srv}
}

// UpdateGraphId godoc
// @Summary 更新设备对应的图表id
// @Description 更新设备对应的图表id
// @Tags config/base/graph
// @Accept json
// @Produce json
// @Param body api.UpdateGraphIdDTO true "body"
// @Success 200 {object} response.YfkResponse{data=bool}
// @Router /config/base/graph/updateGraphId [post]
func (c GraphConfigController) UpdateGraphId(context *gin.Context) {
	var dto api.UpdateGraphIdDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "数据类型错误"), nil)
		return
	}
	result, err := c.graphConfigService.UpdateGraphId(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// GetBalanceConfig godoc
// @Summary 获取设备对应的图表id
// @Description 获取设备对应的图表id
// @Tags config/base/graph
// @Accept json
// @Produce json
// @Param body api.ActiveBalanceDTO true "body"
// @Success 200 {object} response.YfkResponse{data=bool}
// @Router /config/base/graph/getBalanceConfig [post]
func (c GraphConfigController) GetBalanceConfig(context *gin.Context) {
	var dto api.ActiveBalanceDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "数据类型错误"), nil)
		return
	}
	result, err := c.graphConfigService.GetBalanceConfig(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}
