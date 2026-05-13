package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallRadioAreaMonitorRouter 注册实时数据查询路由
func InstallRadioAreaMonitorRouter(router *gin.Engine) {
	ctrl := NewRadioAreaMonitorController(service.NewService()) // 传入实际的 service
	routeGroup := router.Group("/monitor/radioArea")
	{
		routeGroup.POST("/getRadioUserList", ctrl.GetRadioUserList)
		routeGroup.GET("/getHistroyUserList", ctrl.GetHistoryUserList)
		routeGroup.GET("/getHistoryBreakerList", ctrl.GetHistoryBreakerList)
		routeGroup.GET("/getRadioResource", ctrl.GetRadioResource)
	}
}

// RadioAreaMonitorController 实时数据查询控制器
type RadioAreaMonitorController struct {
	radioAreaMonitorService srv_interface.RadioAreaMonitorService
}

// NewRadioAreaMonitorController 台区实时监视接口
func NewRadioAreaMonitorController(srv srv_interface.Service) *RadioAreaMonitorController {
	return &RadioAreaMonitorController{radioAreaMonitorService: srv.DataQueryService().RadioAreaMonitorService()}
}

// GetRadioUserList 通过用户mrid获取聚合数据-配网
// @Summary 通过用户mrid获取聚合数据-配网
// @Description 通过用户mrid获取聚合数据-配网
// @Tags 台区实时监视接口
// @Accept json
// @Produce json
// @Param userIds body []string true "用户MRID列表"
// @Success 200 {object} response.Response{data=[]dataquery_api.RadioAreaUserVO}
// @Router /monitor/radioArea/getRadioUserList [post]
func (ctrl *RadioAreaMonitorController) GetRadioUserList(c *gin.Context) {
	var userIds []string
	if err := c.ShouldBindJSON(&userIds); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "参数绑定失败", nil), nil)
		return
	}

	result, err := ctrl.radioAreaMonitorService.GetRadioUserList(c, userIds)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetHistoryUserList 通过台区mrid获取历史数据曲线-配网
// @Summary 通过台区mrid获取历史数据曲线-配网
// @Description 通过台区mrid获取历史数据曲线-配网
// @Tags 台区实时监视接口
// @Accept json
// @Produce json
// @Param beginTime query string true "开始时间" example "2023-03-09 00:00:00"
// @Param endTime query string true "结束时间" example "2023-03-11 00:00:00"
// @Param mrid query string true "台区id"
// @Success 200 {object} response.Response{data=[]dataquery_api.HistoryRecordVo}
// @Router /monitor/radioArea/getHistroyUserList [get]
func (ctrl *RadioAreaMonitorController) GetHistoryUserList(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	mrid := c.Query("mrid")

	if beginTime == "" || endTime == "" || mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "参数不能为空", nil), nil)
		return
	}

	result, err := ctrl.radioAreaMonitorService.GetHistoryUserList(c, beginTime, endTime, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetHistoryBreakerList 通过馈线id获取出线侧开关历史数据曲线-配网
// @Summary 通过馈线id获取出线侧开关历史数据曲线-配网
// @Description 通过馈线id获取出线侧开关历史数据曲线-配网
// @Tags 台区实时监视接口
// @Accept json
// @Produce json
// @Param beginTime query string true "开始时间" example "2023-03-09 00:00:00"
// @Param endTime query string true "结束时间" example "2023-03-11 00:00:00"
// @Param mrid query string true "馈线id"
// @Success 200 {object} response.Response{data=[]dataquery_api.HistoryRecordVo}
// @Router /monitor/radioArea/getHistoryBreakerList [get]
func (ctrl *RadioAreaMonitorController) GetHistoryBreakerList(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	mrid := c.Query("mrid")

	if beginTime == "" || endTime == "" || mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "参数不能为空", nil), nil)
		return
	}

	result, err := ctrl.radioAreaMonitorService.GetHistoryBreakerList(c, beginTime, endTime, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetRadioResource 查询台区资源-配网
// @Summary 查询台区资源-配网
// @Description 查询台区资源-配网
// @Tags 台区实时监视接口
// @Accept json
// @Produce json
// @Param mrid query string true "台区MRID"
// @Success 200 {object} response.Response{data=dataquery_api.RadioResourceVO}
// @Router /monitor/radioArea/getRadioResource [get]
func (ctrl *RadioAreaMonitorController) GetRadioResource(c *gin.Context) {
	mrid := c.Query("mrid")

	if mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "参数mrid不能为空", nil), nil)
		return
	}

	result, err := ctrl.radioAreaMonitorService.GetRadioResource(c, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}
