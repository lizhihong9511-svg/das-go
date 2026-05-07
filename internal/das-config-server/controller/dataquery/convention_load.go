package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// ConventionLoadController 常规负荷监视控制器
type ConventionLoadController struct {
	conventionLoadService srv_interface.ConventionLoadService
}

// newConventionLoadController 创建常规负荷监视控制器实例
func newConventionLoadController(srv srv_interface.ConventionLoadService) *ConventionLoadController {
	return &ConventionLoadController{
		conventionLoadService: srv,
	}
}

// InstallConventionLoadRouter 安装常规负荷监视路由
func InstallConventionLoadRouter(router *gin.Engine) {
	g := router.Group("/common/dataquery/conventionLoad")
	ctrl := newConventionLoadController(service.NewService().DataQueryService().ConventionLoadService())

	// 获取统计数据
	g.GET("/getStaticsData", ctrl.GetStaticsData)

	// 获取本周绿电供应占比
	g.GET("/getGreenEnergySupply", ctrl.GetGreenEnergySupply)

	// 总用电量占比
	g.GET("/getTotalPowerConsumption", ctrl.GetTotalPowerConsumption)

	// 台区用户负荷详情
	g.GET("/getUserInfoByRadio", ctrl.GetUserInfoByRadio)
}

// GetStaticsData 获取统计数据
// @Summary 获取统计数据
// @Description 获取统计数据
// @Tags 常规负荷监视接口
// @Param subregionMrid query string true "子区域MRID"
// @Success 200 {object} response.DasResponse{data=dataquery_api.ConventionLoadDTO} "成功"
// @Router /common/dataquery/conventionLoad/getStaticsData [get]
func (ctrl *ConventionLoadController) GetStaticsData(c *gin.Context) {
	subregionMrid := c.Query("subregionMrid")
	if subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "subregionMrid不能为空", nil), nil)
		return
	}

	result, err := ctrl.conventionLoadService.GetStaticsData(c.Request.Context(), subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetGreenEnergySupply 获取本周绿电供应占比
// @Summary 获取本周绿电供应占比
// @Description 获取本周绿电供应占比
// @Tags 常规负荷监视接口
// @Param subregionMrid query string true "子区域MRID"
// @Success 200 {object} response.DasResponse{data=[]dataquery_api.GreenPowerBarDTO} "成功"
// @Router /common/dataquery/conventionLoad/getGreenEnergySupply [get]
func (ctrl *ConventionLoadController) GetGreenEnergySupply(c *gin.Context) {
	subregionMrid := c.Query("subregionMrid")
	if subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "subregionMrid不能为空", nil), nil)
		return
	}

	result, err := ctrl.conventionLoadService.GetGreenEnergySupply(c.Request.Context(), subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetTotalPowerConsumption 获取总用电量占比
// @Summary 总用电量占比
// @Description 总用电量占比
// @Tags 常规负荷监视接口
// @Param subregionMrid query string true "子区域MRID"
// @Success 200 {object} response.DasResponse{data=dataquery_api.TotalPowerDTO} "成功"
// @Router /common/dataquery/conventionLoad/getTotalPowerConsumption [get]
func (ctrl *ConventionLoadController) GetTotalPowerConsumption(c *gin.Context) {
	subregionMrid := c.Query("subregionMrid")
	if subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "subregionMrid不能为空", nil), nil)
		return
	}

	result, err := ctrl.conventionLoadService.GetTotalPowerConsumption(c.Request.Context(), subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetUserInfoByRadio 获取台区用户负荷详情
// @Summary 台区用户负荷详情
// @Description 台区用户负荷详情
// @Tags 常规负荷监视接口
// @Param radioAreaMrid query string true "台区MRID"
// @Success 200 {object} response.DasResponse{data=[]dataquery_api.UserLoadInfoDTO} "成功"
// @Router /common/dataquery/conventionLoad/getUserInfoByRadio [get]
func (ctrl *ConventionLoadController) GetUserInfoByRadio(c *gin.Context) {
	radioAreaMrid := c.Query("radioAreaMrid")
	if radioAreaMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "radioAreaMrid不能为空", nil), nil)
		return
	}

	result, err := ctrl.conventionLoadService.GetUserInfoByRadio(c.Request.Context(), radioAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}
