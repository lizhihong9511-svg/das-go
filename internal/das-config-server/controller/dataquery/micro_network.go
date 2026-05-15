package dataquery

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallMicroNetworkRouter 注册微网服务路由
func InstallMicroNetworkRouter(router *gin.Engine) {
	microNetworkCtrl := NewMicroNetworkController(service.NewService())
	g := router.Group("/common/dataquery/micro-network")

	g.GET("/getMonitorData", microNetworkCtrl.getMonitorData)
	g.GET("/getMonitorHistoryData", microNetworkCtrl.getMonitorHistoryData)
	g.GET("/getNetworkHistoryData", microNetworkCtrl.getNetworkHistoryData)
	g.GET("/getRunData", microNetworkCtrl.getRunData)
	g.GET("/getAdjustRange", microNetworkCtrl.getAdjustRange)
	g.GET("/getBreakerStatus", microNetworkCtrl.getBreakerStatus)
	g.GET("/getRealTimeData", microNetworkCtrl.getRealTimeData)
	g.GET("/getNetworkDataVo", microNetworkCtrl.getNetworkDataVo)
	g.GET("/getNetworkEquipment", microNetworkCtrl.getNetworkEquipment)
	g.GET("/getNetworkPower", microNetworkCtrl.getNetworkPower)
	g.GET("/getStrategyMonitor", microNetworkCtrl.getStrategyMonitor)
}

// MicroNetworkController 微网服务控制器
type MicroNetworkController struct {
	microNetworkService srv_interface.MicroNetworkService
}

// NewMicroNetworkController 创建微网服务控制器
func NewMicroNetworkController(srv srv_interface.Service) *MicroNetworkController {
	return &MicroNetworkController{microNetworkService: srv.DataQueryService().MicroNetworkService()}
}

// GetMonitorData godoc
// @Summary 查询微网监视总览数据
// @Description 查询微网监视总览数据
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.MonitorDataVO}
// @Router /common/dataquery/micro-network/getMonitorData [get]
func (ctrl *MicroNetworkController) getMonitorData(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetMonitorData(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微网监视总览数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetMonitorHistoryData godoc
// @Summary 查询微网监视功率曲线
// @Description 查询微网监视功率曲线
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param beginTime query string true "开始时间" example(2023-03-09 00:00:00)
// @Param endTime query string true "结束时间" example(2023-03-11 00:00:00)
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.HistoryRecordVo}
// @Router /common/dataquery/micro-network/getMonitorHistoryData [get]
func (ctrl *MicroNetworkController) getMonitorHistoryData(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetMonitorHistoryData(c, beginTime, endTime, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微网监视功率曲线发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetNetworkHistoryData godoc
// @Summary 查询微网监视并网点监视曲线
// @Description 查询微网监视并网点监视曲线
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param beginTime query string true "开始时间" example(2023-03-09 00:00:00)
// @Param endTime query string true "结束时间" example(2023-03-11 00:00:00)
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.HistoryRecordVo}
// @Router /common/dataquery/micro-network/getNetworkHistoryData [get]
func (ctrl *MicroNetworkController) getNetworkHistoryData(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetNetworkHistoryData(c, beginTime, endTime, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微网监视并网点监视曲线发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetRunData godoc
// @Summary 查询运行信息-配网
// @Description 查询运行信息-配网
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.StatisticsDataVO}
// @Router /common/dataquery/micro-network/getRunData [get]
func (ctrl *MicroNetworkController) getRunData(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetRunData(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询运行信息-配网发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetAdjustRange godoc
// @Summary 查询可调能力-配网
// @Description 查询可调能力-配网
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.RangeDataVO}
// @Router /common/dataquery/micro-network/getAdjustRange [get]
func (ctrl *MicroNetworkController) getAdjustRange(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetAdjustRange(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询可调能力-配网发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetBreakerStatus godoc
// @Summary 查询可控断路器状态
// @Description 查询可控断路器状态
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.YxStatusVO}
// @Router /common/dataquery/micro-network/getBreakerStatus [get]
func (ctrl *MicroNetworkController) getBreakerStatus(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetBreakerStatus(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询可控断路器状态发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetRealTimeData godoc
// @Summary 查询微网当前实时数据
// @Description 查询微网当前实时数据
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.RealTimeDataVO}
// @Router /common/dataquery/micro-network/getRealTimeData [get]
func (ctrl *MicroNetworkController) getRealTimeData(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetRealTimeData(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微网当前实时数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetNetworkDataVo godoc
// @Summary 查询微电网实时数据-彭家沟
// @Description 查询微电网实时数据-彭家沟
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.NetworkDataVO}
// @Router /common/dataquery/micro-network/getNetworkDataVo [get]
func (ctrl *MicroNetworkController) getNetworkDataVo(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetNetworkDataVo(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微电网实时数据-彭家沟发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetNetworkEquipment godoc
// @Summary 查询微电网下绑定的设备-彭家沟
// @Description 查询微电网下绑定的设备-彭家沟
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Param type query int false "设备类型id"
// @Param smallType query int false "设备小类ID"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.Equipment}
// @Router /common/dataquery/micro-network/getNetworkEquipment [get]
func (ctrl *MicroNetworkController) getNetworkEquipment(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")
	typeStr := c.Query("type")
	smallTypeStr := c.Query("smallType")

	var equipmentType, smallType *int
	if typeStr != "" {
		// 将字符串转换为int指针
		var t int
		fmt.Sscanf(typeStr, "%d", &t)
		equipmentType = &t
	}
	if smallTypeStr != "" {
		var st int
		fmt.Sscanf(smallTypeStr, "%d", &st)
		smallType = &st
	}

	result, err := ctrl.microNetworkService.GetNetworkEquipment(c, powerAreaMrid, equipmentType, smallType)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微电网下绑定的设备-彭家沟发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetNetworkPower godoc
// @Summary 查询微电网下的用电成本-彭家沟
// @Description 查询微电网下的用电成本-彭家沟
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.MicroPowerVO}
// @Router /common/dataquery/micro-network/getNetworkPower [get]
func (ctrl *MicroNetworkController) getNetworkPower(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetNetworkPower(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询微电网下的用电成本-彭家沟发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetStrategyMonitor godoc
// @Summary 查询策略监视详情
// @Description 查询策略监视详情
// @Tags 微网服务
// @Accept json
// @Produce json
// @Param powerAreaMrid query string true "微网id"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.StrategyMonitorVO}
// @Router /common/dataquery/micro-network/getStrategyMonitor [get]
func (ctrl *MicroNetworkController) getStrategyMonitor(c *gin.Context) {
	powerAreaMrid := c.Query("powerAreaMrid")

	result, err := ctrl.microNetworkService.GetStrategyMonitor(c, powerAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询策略监视详情发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}
