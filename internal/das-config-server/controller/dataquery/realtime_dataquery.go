package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

// InstallRealtimeDataQueryRouter 注册实时数据查询路由
func InstallRealtimeDataQueryRouter(router *gin.Engine) {
	realtimeDataQueryCtrl := NewRealtimeDataQueryController(service.NewService()) // 传入实际的 service
	g := router.Group("/common/dataquery/realtime")
	g.GET("/data", realtimeDataQueryCtrl.getRealtimeData)
	g.GET("/getDtYxPage", realtimeDataQueryCtrl.getDtYxPage)
	g.GET("/getDtYx", realtimeDataQueryCtrl.getDtYx)
	g.GET("/getDtYcPage")
	g.GET("/getDtYc")
	g.GET("/getDtCalcPage", realtimeDataQueryCtrl.getDtCalcPage)
	g.GET("/getDtStatPage")
	g.GET("/getSCDtYxPage")
	g.GET("/pageDtYm")
	g.GET("/getStatisticData", realtimeDataQueryCtrl.getStatisticData)
	g.GET("/getStatisticDataPlus", realtimeDataQueryCtrl.getStatisticDataPlus)
	g.GET("/getRangeData", realtimeDataQueryCtrl.getRangeData)
	g.GET("/getRangeDataFromRedis", realtimeDataQueryCtrl.getRangeDataFromRedis)

	g.POST("/getRadioAreaByType", realtimeDataQueryCtrl.getRadioAreaByType)
	g.POST("/getRangeDataList", realtimeDataQueryCtrl.getRangeDataList)

}

// RealtimeDataQueryController 实时数据查询控制器
type RealtimeDataQueryController struct {
	realtimeDataQueryService srv_interface.RealtimeDataQueryService
}

// NewRealtimeDataQueryController 创建实时数据查询控制器
func NewRealtimeDataQueryController(srv srv_interface.Service) *RealtimeDataQueryController {
	return &RealtimeDataQueryController{realtimeDataQueryService: srv.DataQueryService().RealtimeDataQueryService()}
}

// Data godoc
// @Summary 获取实时数据
// @Description 获取实时数据
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param type query string true "类型"
// @Param mridList query string true "mrid列表"
// @Success 200 {object} core.Response{data=object}
// @Router /common/dataquery/realtime/data [get]
func (ctrl *RealtimeDataQueryController) getRealtimeData(c *gin.Context) {
	var req struct {
		// Type 类型
		Type string `json:"type"`
		// MridList mrid列表
		MridList string `json:"mridList"`
	}
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	result, err := ctrl.realtimeDataQueryService.GetRealTimeData(c, req.Type, req.MridList)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetDtYxPage godoc
// @Summary 分页查询实时遥信数据
// @Description 分页查询实时遥信数据，支持按厂站、间隔、设备等条件筛选，并补充实时数据和术语
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param stationMrid query string false "所属厂站号"
// @Param bayMrids query string false "间隔(多个用逗号分隔)"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param types query string false "量测类型(多个用逗号分隔)"
// @Param keyword query string false "关键字(名称或前缀模糊查询)"
// @Param sourceType query int false "0:采集;1:非采集"
// @Success 200 {object} response.YfkResponse{data=common.ResultData[dataquery_api.YxPageResult]}
// @Router /common/dataquery/realtime/getDtYxPage [get]
func (ctrl *RealtimeDataQueryController) getDtYxPage(c *gin.Context) {

	// 解析查询参数
	var req dataquery_api.YxPageQueryDTO
	if c.ShouldBindQuery(&req) != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	// 调用服务层
	result, total, err := ctrl.realtimeDataQueryService.GetDtYxPage(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetDtYx godoc
// @Summary 查询实时遥信数据
// @Description 查询实时遥信数据，支持按厂站、间隔、设备等条件筛选，并补充实时数据和术语
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param stationMrid query string false "所属厂站号"
// @Param bayMrids query string false "间隔(多个用逗号分隔)"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param types query string false "量测类型(多个用逗号分隔)"
// @Param keyword query string false "关键字(名称或前缀模糊查询)"
// @Param sourceType query int false "0:采集;1:非采集"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YxPageVo}
// @Router /common/dataquery/realtime/getDtYx [get]
func (ctrl *RealtimeDataQueryController) getDtYx(c *gin.Context) {
	var req dataquery_api.YxPageQueryDTO
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, err := ctrl.realtimeDataQueryService.GetDtYx(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时遥信发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetDtCalcPage godoc
// @Summary 分页查询实时逻辑计算数据
// @Description 分页查询实时逻辑计算数据，支持按厂站、设备、计算类型等条件筛选，并补充实时数据
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param stationMrid query string false "所属厂站号"
// @Param bayMrids query string false "间隔(多个用逗号分隔)"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param evalTypes query string false "计算类型(多个用逗号分隔);0:表达式;1:凝露点计算"
// @Param keyword query string false "关键字(名称或描述模糊查询)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.CalcPageVO}
// @Router /common/dataquery/realtime/getDtCalcPage [get]
func (ctrl *RealtimeDataQueryController) getDtCalcPage(c *gin.Context) {
	var req struct {
		Page           int    `form:"page" binding:"required"`
		Rows           int    `form:"rows" binding:"required"`
		StationMrid    string `form:"stationMrid"`
		BayMrids       string `form:"bayMrids"`
		EquipmentMrids string `form:"equipmentMrids"`
		EvalTypes      string `form:"evalTypes"`
		Keyword        string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtCalcPage(c, req.Page, req.Rows, req.StationMrid, req.BayMrids, req.EquipmentMrids, req.EvalTypes, req.Keyword)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时逻辑计算发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetRangeData godoc
// @Summary 查询可调能力数据-配网
// @Description 查询可调能力数据-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param stationMrid query string false "所属厂站"
// @Param feederMrid query string false "所属馈线"
// @Param radioAreaMrid query string false "所属台区"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.RangeDataVO}
// @Router /common/dataquery/realtime/getRangeData [get]
func (ctrl *RealtimeDataQueryController) getRangeData(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")

	result, err := ctrl.realtimeDataQueryService.GetRangeData(c, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询可调能力数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetRangeDataList godoc
// @Summary 查询可调能力数据列表-配网
// @Description 查询可调能力数据列表-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param radioAreaMrids body []string true "台区mrid列表"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.RangeDataVO}
// @Router /common/dataquery/realtime/getRangeDataList [post]
func (ctrl *RealtimeDataQueryController) getRangeDataList(c *gin.Context) {
	var radioAreaMrids []string
	if err := c.ShouldBindBodyWithJSON(&radioAreaMrids); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, err := ctrl.realtimeDataQueryService.GetRangeDataList(c, radioAreaMrids)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询可调能力数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetRangeDataFromRedis godoc
// @Summary 查询可调能力数据-配网（从Redis）
// @Description 查询可调能力数据-配网（从Redis）
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param stationMrid query string false "所属厂站"
// @Param feederMrid query string false "所属馈线"
// @Param radioAreaMrid query string false "所属台区"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.RangeDataVO}
// @Router /common/dataquery/realtime/getRangeDataFromRedis [get]
func (ctrl *RealtimeDataQueryController) getRangeDataFromRedis(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")

	result, err := ctrl.realtimeDataQueryService.GetRangeDataFromRedis(c, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询可调能力数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetRadioAreaByType godoc
// @Summary 按类型查询台区-配网
// @Description 按类型查询台区-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param dto body dataquery_api.RadioAreaDTO true "台区查询参数"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.RadioAreaAndTransformerVO}
// @Router /common/dataquery/realtime/getRadioAreaByType [post]
func (ctrl *RealtimeDataQueryController) getRadioAreaByType(c *gin.Context) {
	var req dataquery_api.RadioAreaDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, err := ctrl.realtimeDataQueryService.GetRadioAreaByType(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：按类型查询台区发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetStatisticDataPlus godoc
// @Summary 查询统计数据Plus-配网
// @Description 查询统计数据Plus-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param subregionMrid query string false "所属子区域"
// @Param stationMrid query string false "所属厂站"
// @Param feederMrid query string false "所属馈线"
// @Param radioAreaMrid query string false "所属台区"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.StatisticsDataVO}
// @Router /common/dataquery/realtime/getStatisticDataPlus [get]
func (ctrl *RealtimeDataQueryController) getStatisticDataPlus(c *gin.Context) {
	subregionMrid := c.Query("subregionMrid")
	stationMrid := c.Query("stationMrid")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")

	result, err := ctrl.realtimeDataQueryService.GetStatisticDataPlus(c, subregionMrid, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询统计数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// GetStatisticData godoc
// @Summary 查询统计数据-配网
// @Description 查询统计数据-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param stationMrid query string false "所属厂站"
// @Param feederMrid query string false "所属馈线"
// @Param radioAreaMrid query string false "所属台区"
// @Success 200 {object} response.YfkResponse{data=dataquery_api.StatisticsDataVO}
// @Router /common/dataquery/realtime/getStatisticData [get]
func (ctrl *RealtimeDataQueryController) getStatisticData(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")

	result, err := ctrl.realtimeDataQueryService.GetStatisticsData(c, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询统计数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result)
}
