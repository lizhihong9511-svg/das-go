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
	g.POST("/data", realtimeDataQueryCtrl.getRealtimeData)
	g.GET("/getDtYxPage", realtimeDataQueryCtrl.getDtYxPage)
	g.GET("/getDtYxPageStatus", realtimeDataQueryCtrl.getDtYxPageStatus)
	g.GET("/getDtYx", realtimeDataQueryCtrl.getDtYx)
	g.GET("/getDtYcPage", realtimeDataQueryCtrl.getDtYcPage)
	g.GET("/getDtYcPageStatus", realtimeDataQueryCtrl.getDtYcPageStatus)
	g.GET("/getDtYc", realtimeDataQueryCtrl.getDtYc)
	g.GET("/getDtYkPageStatus", realtimeDataQueryCtrl.getDtYkPageStatus)
	g.GET("/getDtCalcPage", realtimeDataQueryCtrl.getDtCalcPage)
	g.GET("/getDtStatPage", realtimeDataQueryCtrl.getDtStatPage)
	g.GET("/getSCDtYxPage", realtimeDataQueryCtrl.getSCDtYxPage)
	g.GET("/pageDtYm", realtimeDataQueryCtrl.pageDtYm)
	g.GET("/getStatisticData", realtimeDataQueryCtrl.getStatisticData)
	g.GET("/getStatisticDataPlus", realtimeDataQueryCtrl.getStatisticDataPlus)
	g.GET("/getRangeData", realtimeDataQueryCtrl.getRangeData)
	g.GET("/getRangeDataFromRedis", realtimeDataQueryCtrl.getRangeDataFromRedis)

	g.POST("/getRadioAreaByType", realtimeDataQueryCtrl.getRadioAreaByType)
	g.POST("/getRangeDataList", realtimeDataQueryCtrl.getRangeDataList)
	g.GET("/getEquipmentFiveValue", realtimeDataQueryCtrl.getEquipmentFiveValue)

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

// GetDtYxPageStatus godoc
// @Summary 分页查询实时遥信数据(多态)
// @Description 分页查询实时遥信数据，支持多态：研究态按断面查询，实时态从实时库查询；结果补充术语、遥信封锁、告警抑制
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param keyword query string false "关键字(名称或前缀模糊查询)"
// @Param equipmentMrid query string false "设备"
// @Param sectionId query string false "断面ID(研究态下需要)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YxPageStatusVo}
// @Router /common/dataquery/realtime/getDtYxPageStatus [get]
func (ctrl *RealtimeDataQueryController) getDtYxPageStatus(c *gin.Context) {
	var req dataquery_api.YxPageStatusQueryDTO
	if err := c.ShouldBindQuery(&req); err != nil || req.Page <= 0 || req.Rows <= 0 {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	// 对应 Java: RpcTraceContext extraAttributes("status")，Go 侧沿用 HTTP Header Status 传递
	if req.Status == "" {
		req.Status = c.GetHeader("Status")
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtYxPageStatus(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：分页查询实时遥信发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetDtYcPageStatus godoc
// @Summary 分页查询实时遥测数据(多态)
// @Description 分页查询实时遥测数据，支持多态：研究态回退为实时态取值；结果补充单位、实时值、遥测封锁
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param keyword query string false "关键字(名称或mrid模糊查询)"
// @Param equipmentMrid query string false "设备"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YcPageStatusVo}
// @Router /common/dataquery/realtime/getDtYcPageStatus [get]
func (ctrl *RealtimeDataQueryController) getDtYcPageStatus(c *gin.Context) {
	var req dataquery_api.YcPageStatusQueryDTO
	if err := c.ShouldBindQuery(&req); err != nil || req.Page <= 0 || req.Rows <= 0 {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	// 对应 Java: RpcTraceContext extraAttributes("status")，Go 侧沿用 HTTP Header Status 传递
	if req.Status == "" {
		req.Status = c.GetHeader("Status")
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtYcPageStatus(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：分页查询实时遥测发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetDtYkPageStatus godoc
// @Summary 分页查询实时遥控数据(多态)
// @Description 分页查询实时遥控数据，支持多态：研究态使用断面遥控封锁；结果补充实时值、质量码、遥控闭锁
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param keyword query string false "关键字(名称或mrid模糊查询)"
// @Param equipmentMrid query string false "设备"
// @Param sectionId query string false "断面ID(研究态下需要)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YkPageStatusVo}
// @Router /common/dataquery/realtime/getDtYkPageStatus [get]
func (ctrl *RealtimeDataQueryController) getDtYkPageStatus(c *gin.Context) {
	var req dataquery_api.YkPageStatusQueryDTO
	if err := c.ShouldBindQuery(&req); err != nil || req.Page <= 0 || req.Rows <= 0 {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	// 对应 Java: RpcTraceContext extraAttributes("status")，Go 侧沿用 HTTP Header Status 传递
	if req.Status == "" {
		req.Status = c.GetHeader("Status")
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtYkPageStatus(c, &req)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：分页查询实时遥控发生异常！%v", err), nil)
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

// GetDtYcPage godoc
// @Summary 分页查询实时遥测数据
// @Description 分页查询实时遥测数据，支持按厂站、间隔、设备等条件筛选，并补充实时数据和单位
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param stationMrid query string false "所属厂站号"
// @Param bayMrids query string false "间隔(多个用逗号分隔)"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param types query string false "量测类型(多个用逗号分隔)"
// @Param keyword query string false "关键字(点名称、点前缀模糊查询)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YcPageVO}
// @Router /common/dataquery/realtime/getDtYcPage [get]
func (ctrl *RealtimeDataQueryController) getDtYcPage(c *gin.Context) {
	var req struct {
		Page           int    `form:"page" binding:"required"`
		Rows           int    `form:"rows" binding:"required"`
		StationMrid    string `form:"stationMrid"`
		BayMrids       string `form:"bayMrids"`
		EquipmentMrids string `form:"equipmentMrids"`
		Types          string `form:"types"`
		Keyword        string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtYcPage(c, req.Page, req.Rows, req.StationMrid, req.BayMrids, req.EquipmentMrids, req.Types, req.Keyword)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：分页查询实时遥测发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetDtYc godoc
// @Summary 查询实时遥测数据列表
// @Description 查询实时遥测数据列表（不分页），支持按厂站、间隔、设备等条件筛选，并补充实时数据和单位
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param stationMrid query string false "所属厂站号"
// @Param bayMrids query string false "间隔(多个用逗号分隔)"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param types query string false "量测类型(多个用逗号分隔)"
// @Param keyword query string false "关键字(点名称、点前缀模糊查询)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.YcPageVO}
// @Router /common/dataquery/realtime/getDtYc [get]
func (ctrl *RealtimeDataQueryController) getDtYc(c *gin.Context) {
	var req struct {
		StationMrid    string `form:"stationMrid"`
		BayMrids       string `form:"bayMrids"`
		EquipmentMrids string `form:"equipmentMrids"`
		Types          string `form:"types"`
		Keyword        string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, err := ctrl.realtimeDataQueryService.GetDtYc(c, req.StationMrid, req.BayMrids, req.EquipmentMrids, req.Types, req.Keyword)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时遥测发生异常！%v", err), nil)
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

// GetDtStatPage godoc
// @Summary 分页查询实时统计数据
// @Description 分页查询实时统计数据，支持按厂站、设备、统计类型等条件筛选，并补充实时数据
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param stationMrid query string false "所属厂站号"
// @Param equipmentMrids query string false "关联设备(多个用逗号分隔)"
// @Param types query string false "统计类型(多个用逗号分隔)"
// @Param keyword query string false "关键字(名称或描述模糊查询)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.StatisticsPageVO}
// @Router /common/dataquery/realtime/getDtStatPage [get]
func (ctrl *RealtimeDataQueryController) getDtStatPage(c *gin.Context) {
	var req struct {
		Page           int    `form:"page" binding:"required"`
		Rows           int    `form:"rows" binding:"required"`
		StationMrid    string `form:"stationMrid"`
		EquipmentMrids string `form:"equipmentMrids"`
		Types          string `form:"types"`
		Keyword        string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, total, err := ctrl.realtimeDataQueryService.GetDtStatPage(c, req.Page, req.Rows, req.StationMrid, req.EquipmentMrids, req.Types, req.Keyword)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时统计发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// GetSCDtYxPage godoc
// @Summary 分页查询数采上送原始实时遥信数据
// @Description 查询数采上送原始实时遥信数据，支持按厂站、间隔、设备等条件筛选，sourceType默认0(采集)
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
// @Param sourceType query int false "0:采集;1:非采集(默认0)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.ScDtYxPageVO}
// @Router /common/dataquery/realtime/getSCDtYxPage [get]
func (ctrl *RealtimeDataQueryController) getSCDtYxPage(c *gin.Context) {
	var req struct {
		Page           int    `form:"page" binding:"required"`
		Rows           int    `form:"rows" binding:"required"`
		StationMrid    string `form:"stationMrid"`
		BayMrids       string `form:"bayMrids"`
		EquipmentMrids string `form:"equipmentMrids"`
		Types          string `form:"types"`
		Keyword        string `form:"keyword"`
		SourceType     *int   `form:"sourceType"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	// 默认值为0（采集）
	if req.SourceType == nil {
		defaultSourceType := 0
		req.SourceType = &defaultSourceType
	}

	result, total, err := ctrl.realtimeDataQueryService.GetSCDtYxPage(c, req.Page, req.Rows, req.StationMrid, req.BayMrids, req.EquipmentMrids, req.Types, req.Keyword, *req.SourceType)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时遥信发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(c, nil, result, response.WithYfkResponsePage(req.Rows, total))
}

// PageDtYm godoc
// @Summary 分页查询遥脉数据
// @Description 分页查询某个设备的遥脉数据，支持按设备和关键字筛选，并补充实时数据和单位
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param page query int true "当前页"
// @Param rows query int true "每页记录数"
// @Param equipmentMrid query string false "关联设备(多个用逗号分隔)"
// @Param keyword query string false "关键字(名称或前后模糊查询)"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.DtYmVO}
// @Router /common/dataquery/realtime/pageDtYm [get]
func (ctrl *RealtimeDataQueryController) pageDtYm(c *gin.Context) {
	var req struct {
		Page          int    `form:"page" binding:"required"`
		Rows          int    `form:"rows" binding:"required"`
		EquipmentMrid string `form:"equipmentMrid"`
		Keyword       string `form:"keyword"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}

	result, total, err := ctrl.realtimeDataQueryService.PageDtYm(c, req.Page, req.Rows, req.EquipmentMrid, req.Keyword)
	if err != nil {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询实时遥脉数据发生异常！%v", err), nil)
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

// getEquipmentFiveValue godoc
// @Summary 查询设备五遥数据-配网
// @Description 查询设备五遥数据-配网
// @Tags 实时数据查询
// @Accept json
// @Produce json
// @Param dto query dataquery_api.FiveValueDateDTO true "设备五遥数据查询参数"
// @Success 200 {object} response.YfkResponse{data=[]dataquery_api.EquipmentFiveValueVO}
// @Router /common/dataquery/realtime/getEquipmentFiveValue [get]
func (ctrl *RealtimeDataQueryController) getEquipmentFiveValue(context *gin.Context) {
	var dto dataquery_api.FiveValueDateDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "参数错误"), nil)
		return
	}
	result, total, err := ctrl.realtimeDataQueryService.GetEquipmentFiveValue(context, &dto)
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "操作失败！原因：查询设备五值数据发生异常！%v", err), nil)
		return
	}
	response.WriteYfkResponse(context, nil, result, response.WithYfkResponsePage(int(*dto.Rows), int(total)))
}
