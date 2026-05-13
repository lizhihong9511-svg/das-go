package dataquery

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

// InstallStatisticsRouter 【配网光储充】统计数据接口
func InstallStatisticsRouter(router *gin.Engine) {
	statisticsCtrl := newStatisticsController(service.NewService()) // 传入实际的 service
	statisticsGroup := router.Group("/common/dataquery/statistics")
	{
		statisticsGroup.POST("/getConvergeData", statisticsCtrl.GetConvergeData)

		statisticsGroup.GET("/photovoltaicList", statisticsCtrl.PhotovoltaicList)
		statisticsGroup.GET("/photovoltaicPage", statisticsCtrl.PhotovoltaicPage)
		statisticsGroup.GET("/photovoltaicStationInfo", statisticsCtrl.PhotovoltaicStationInfo)
		statisticsGroup.GET("/photovoltaicLine", statisticsCtrl.PhotovoltaicLine)
		statisticsGroup.GET("/photovoltaicRadioLine", statisticsCtrl.PhotovoltaicRadioLine)

		statisticsGroup.GET("/energyStorageList", statisticsCtrl.EnergyStorageList)
		statisticsGroup.GET("/energyStoragePage", statisticsCtrl.EnergyStoragePage)
		statisticsGroup.GET("/energyStorageInfo", statisticsCtrl.EnergyStorageInfo)
		statisticsGroup.GET("/storagePowerLine", statisticsCtrl.StoragePowerLine)
		statisticsGroup.GET("/getStorageAdjustment", statisticsCtrl.GetStorageAdjustment)

		statisticsGroup.GET("/chargingList", statisticsCtrl.ChargingList)
		statisticsGroup.GET("/chargingPowerLine", statisticsCtrl.ChargingPowerLine)

		statisticsGroup.GET("/userPowerLine", statisticsCtrl.UserPowerLine)
		statisticsGroup.GET("/transformerPowerLine", statisticsCtrl.TransformerPowerLine)
		statisticsGroup.GET("/powerLineByCondition", statisticsCtrl.PowerLineByCondition)
		statisticsGroup.POST("/getRealPowerByFeeders", statisticsCtrl.GetRealPowerByFeeders)
		statisticsGroup.GET("/getHistoryPowerByFeeders", statisticsCtrl.GetHistoryPowerByFeeders)
		statisticsGroup.GET("/powerLineBySubregion", statisticsCtrl.PowerLineBySubregion)
		//statisticsGroup.GET("/biogasStationInfo", statisticsCtrl.BiogasStationInfo)
		//statisticsGroup.GET("/windStationInfo", statisticsCtrl.WindStationInfo)
		//statisticsGroup.GET("/getStateOfCharge", statisticsCtrl.GetStateOfCharge)
		//statisticsGroup.GET("/getHomePageParams", statisticsCtrl.GetHomePageParams)
		//statisticsGroup.POST("/getConsumeRate", statisticsCtrl.GetConsumeRate)
		statisticsGroup.GET("/getConventionLoadLine", statisticsCtrl.GetConventionLoadLine)
		statisticsGroup.GET("/getCourtsList", statisticsCtrl.GetCourtsList)
		//statisticsGroup.GET("/getCourtsListByType", statisticsCtrl.GetCourtsListByType)
	}

}

// StatisticsController 配网光储充统计数据接口
type StatisticsController struct {
	StatisticsService srv_interface.StatisticsService
}

// newStatisticsController 创建控制器实例
func newStatisticsController(srv srv_interface.Service) *StatisticsController {
	return &StatisticsController{
		StatisticsService: srv.DataQueryService().StatisticsService(),
	}
}

// GetConvergeData 获取台区聚合数据
// @Summary 获取台区聚合数据
// @Tags 配网光储充统计
// @Param ids body []string true "台区ID列表"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getConvergeData [post]
func (ctrl *StatisticsController) GetConvergeData(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindBodyWithJSON(&ids); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	result, err := ctrl.StatisticsService.GetConvergeData(c.Request.Context(), ids)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PhotovoltaicList 通过区域mrid获取光伏数据-配网
// @Summary 通过区域mrid获取光伏数据-配网
// @Tags 配网光储充统计
// @Param regionMrid query string true "所属子区域"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/photovoltaicList [get]
func (ctrl *StatisticsController) PhotovoltaicList(c *gin.Context) {
	regionMrid := c.Query("regionMrid")
	if regionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PhotovoltaicList(c.Request.Context(), regionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PhotovoltaicPage 分页获取光伏数据-配网
// @Summary 分页获取光伏数据-配网
// @Tags 配网光储充统计
// @Param pageNum query int true "当前页"
// @Param pageSize query int true "每页记录数"
// @Param regionMrid query string true "所属子区域"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/photovoltaicPage [get]
func (ctrl *StatisticsController) PhotovoltaicPage(c *gin.Context) {
	pageNumStr := c.DefaultQuery("pageNum", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")
	regionMrid := c.Query("regionMrid")
	pageNum, _ := strconv.Atoi(pageNumStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	result, err := ctrl.StatisticsService.PhotovoltaicPage(c.Request.Context(), pageNum, pageSize, regionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PhotovoltaicStationInfo 查询光伏用户电站运行信息
// @Summary 查询光伏用户电站运行信息
// @Tags 配网光储充统计
// @Param userMrid query string true "用户MRID"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/photovoltaicStationInfo [get]
func (ctrl *StatisticsController) PhotovoltaicStationInfo(c *gin.Context) {
	userMrid := c.Query("userMrid")
	if userMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PhotovoltaicStationInfo(c.Request.Context(), userMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// EnergyStorageList 通过区域mrid获取储能数据-配网
// @Summary 通过区域mrid获取储能数据-配网
// @Tags 配网光储充统计
// @Param regionMrid query string true "所属子区域"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/energyStorageList [get]
func (ctrl *StatisticsController) EnergyStorageList(c *gin.Context) {
	regionMrid := c.Query("regionMrid")

	result, err := ctrl.StatisticsService.EnergyStorageList(c.Request.Context(), regionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// EnergyStoragePage 分页获取储能数据-配网
// @Summary 分页获取储能数据-配网
// @Tags 配网光储充统计
// @Param pageNum query int true "当前页"
// @Param pageSize query int true "每页记录数"
// @Param regionMrid query string true "所属子区域"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/energyStoragePage [get]
func (ctrl *StatisticsController) EnergyStoragePage(c *gin.Context) {
	pageNumStr := c.DefaultQuery("pageNum", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")
	regionMrid := c.Query("regionMrid")
	pageNum, _ := strconv.Atoi(pageNumStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	result, err := ctrl.StatisticsService.EnergyStoragePage(c.Request.Context(), pageNum, pageSize, regionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// EnergyStorageInfo 查询储能用户电站运行信息
// @Summary 查询储能用户电站运行信息
// @Tags 配网光储充统计
// @Param userMrid query string true "用户MRID"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/energyStorageInfo [get]
func (ctrl *StatisticsController) EnergyStorageInfo(c *gin.Context) {
	userMrid := c.Query("userMrid")
	if userMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.EnergyStorageInfo(c.Request.Context(), userMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// ChargingList 通过用户mrid获取充电桩数据-配网
// @Summary 通过用户mrid获取充电桩数据-配网
// @Tags 配网光储充统计
// @Param userMrid query string true "用户MRID"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/chargingList [get]
func (ctrl *StatisticsController) ChargingList(c *gin.Context) {
	userMrid := c.Query("userMrid")
	if userMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.ChargingList(c.Request.Context(), userMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// ChargingPowerLine 充电桩功率曲线查询-配网
// @Summary 充电桩功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2023-03-09 00:00:00)
// @Param endTime query string true "结束时间" example(2023-03-11 00:00:00)
// @Param mrid query string true "用户id"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/chargingPowerLine [get]
func (ctrl *StatisticsController) ChargingPowerLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	mrid := c.Query("mrid")

	if beginTime == "" || endTime == "" || mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.ChargingPowerLine(c.Request.Context(), beginTime, endTime, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// UserPowerLine 用户功率曲线查询-配网
// @Summary 用户功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2023-03-09 00:00:00)
// @Param endTime query string true "结束时间" example(2023-03-11 00:00:00)
// @Param mrid query string true "用户id"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/userPowerLine [get]
func (ctrl *StatisticsController) UserPowerLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	mrid := c.Query("mrid")

	if beginTime == "" || endTime == "" || mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.UserPowerLine(c.Request.Context(), beginTime, endTime, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// StoragePowerLine 储能充放电功率曲线查询-配网
// @Summary 储能充放电功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param mrid query string true "所属子区域"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/storagePowerLine [get]
func (ctrl *StatisticsController) StoragePowerLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	mrid := c.Query("mrid")

	if beginTime == "" || endTime == "" || mrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.StoragePowerLine(c.Request.Context(), beginTime, endTime, mrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PhotovoltaicLine 光伏功率曲线查询-配网
// @Summary 光伏功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param subregionMrid query string true "子区域mrid"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/photovoltaicLine [get]
func (ctrl *StatisticsController) PhotovoltaicLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	subregionMrid := c.Query("subregionMrid")

	if beginTime == "" || endTime == "" || subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PhotovoltaicLine(c.Request.Context(), beginTime, endTime, subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PhotovoltaicRadioLine 光伏台区功率曲线查询-配网
// @Summary 光伏台区功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param subregionMrid query string true "子区域mrid"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/photovoltaicRadioLine [get]
func (ctrl *StatisticsController) PhotovoltaicRadioLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	subregionMrid := c.Query("subregionMrid")

	if beginTime == "" || endTime == "" || subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PhotovoltaicRadioLine(c.Request.Context(), beginTime, endTime, subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// TransformerPowerLine 配变功率曲线查询-配网
// @Summary 配变功率曲线查询-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2023-03-09 00:00:00)
// @Param endTime query string true "结束时间" example(2023-03-11 00:00:00)
// @Param lineId query string true "馈线id"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/transformerPowerLine [get]
func (ctrl *StatisticsController) TransformerPowerLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	lineId := c.Query("lineId")

	if beginTime == "" || endTime == "" || lineId == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.TransformerPowerLine(c.Request.Context(), beginTime, endTime, lineId)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PowerLineByCondition 按条件查询功率曲线-配网
// @Summary 按条件查询功率曲线-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param subregionMrid query string false "子区域"
// @Param stationMird query string false "厂站"
// @Param feederMrid query string false "馈线"
// @Param radioAreaMrid query string false "台区"
// @Param type query string true "类型"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/powerLineByCondition [get]
func (ctrl *StatisticsController) PowerLineByCondition(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	subregionMrid := c.Query("subregionMrid")
	stationMird := c.Query("stationMird")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")
	typeParam := c.Query("type")

	if beginTime == "" || endTime == "" || typeParam == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PowerLineByCondition(
		c.Request.Context(),
		beginTime, endTime,
		subregionMrid, stationMird, feederMrid, radioAreaMrid,
		equipment_type_enum.EquipmentTypeEnum(typeParam),
	)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetRealPowerByFeeders 按馈线列表查询聚合实时功率
// @Summary 按馈线列表查询聚合实时功率
// @Tags 配网光储充统计
// @Param dto body dataquery_api.HistoryPowerByFeedersQueryDTO true "查询参数"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getRealPowerByFeeders [post]

func (ctrl *StatisticsController) GetRealPowerByFeeders(c *gin.Context) {
	var feeders []string
	if err := c.ShouldBindBodyWithJSON(&feeders); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	result, err := ctrl.StatisticsService.GetRealPowerByFeeders(c.Request.Context(), feeders)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetHistoryPowerByFeeders 按馈线列表查询聚合历史功率
// @Summary 按馈线列表查询聚合历史功率
// @Tags 配网光储充统计
// @Param dto body dataquery_api.HistoryPowerByFeedersQueryDTO true "查询参数"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getHistoryPowerByFeeders [post]

func (ctrl *StatisticsController) GetHistoryPowerByFeeders(c *gin.Context) {
	var dto struct {
		// BeginTime 开始时间（格式：yyyy-MM-dd HH:mm:ss）
		// @Description 开始时间
		// @Example "2024-01-15 00:00:00"
		BeginTime string `form:"beginTime" binding:"required"`

		// EndTime 结束时间（格式：yyyy-MM-dd HH:mm:ss）
		// @Description 结束时间
		// @Example "2024-01-15 23:59:59"
		EndTime string `form:"endTime" binding:"required"`

		// Feeders 馈线MRID列表
		// @Description 馈线MRID列表
		// @Example ["feeder001", "feeder002"]
		Feeders []string `form:"feeders" binding:"required"`

		// Type 设备类型
		// @Description 设备类型（可选）
		// @Enum PHOTOVOLTAIC WIND STORAGE CHARGING TRANSFORMER BIOGAS
		Type equipment_type_enum.EquipmentTypeEnum `form:"type"`
	}
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	result, err := ctrl.StatisticsService.GetHistoryPowerByFeeders(
		c.Request.Context(),
		dto.BeginTime,
		dto.EndTime,
		dto.Feeders,
		dto.Type,
	)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// PowerLineBySubregion 查询区域下聚合功率曲线-配网
// @Summary 查询区域下聚合功率曲线-配网
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param subregionMrid query string false "子区域"
// @Param stationMird query string false "厂站"
// @Param feederMrid query string false "馈线"
// @Param radioAreaMrid query string false "台区"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/powerLineBySubregion [get]

func (ctrl *StatisticsController) PowerLineBySubregion(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	subregionMrid := c.Query("subregionMrid")
	stationMird := c.Query("stationMird")
	feederMrid := c.Query("feederMrid")
	radioAreaMrid := c.Query("radioAreaMrid")

	if beginTime == "" || endTime == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.PowerLineBySubregion(
		c.Request.Context(),
		beginTime, endTime,
		subregionMrid, stationMird, feederMrid, radioAreaMrid,
	)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// // BiogasStationInfo 查询沼气用户电站运行信息
// // @Summary 查询沼气用户电站运行信息
// // @Tags 配网光储充统计
// // @Param userMrid query string true "用户MRID"
// // @Success 200 {object} response.ResultData
// // @Router /common/dataquery/statistics/biogasStationInfo [get]
//
//	func (ctrl *StatisticsController) BiogasStationInfo(c *gin.Context) {
//		userMrid := c.Query("userMrid")
//		if userMrid == "" {
//			response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode,"请求参数缺失",nil), nil)
//			return
//		}
//
//		result, err := ctrl.StatisticsService.BiogasStationInfo(c.Request.Context(), userMrid)
//		if err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		response.WriteYfkResponse(c, result, nil)
//	}
//
// // WindStationInfo 查询风机用户电站运行信息
// // @Summary 查询风机用户电站运行信息
// // @Tags 配网光储充统计
// // @Param userMrid query string true "用户MRID"
// // @Success 200 {object} response.ResultData
// // @Router /common/dataquery/statistics/windStationInfo [get]
//
//	func (ctrl *StatisticsController) WindStationInfo(c *gin.Context) {
//		userMrid := c.Query("userMrid")
//		if userMrid == "" {
//			response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode,"请求参数缺失",nil), nil)
//			return
//		}
//
//		result, err := ctrl.StatisticsService.WindStationInfo(c.Request.Context(), userMrid)
//		if err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		response.WriteYfkResponse(c, result, nil)
//	}
//
// // GetStateOfCharge 查询剩余电量和运行时间
// // @Summary 查询剩余电量和运行时间
// // @Tags 配网光储充统计
// // @Param feeders query []string true "馈线列表"
// // @Success 200 {object} response.ResultData
// // @Router /common/dataquery/statistics/getStateOfCharge [get]
//
//	func (ctrl *StatisticsController) GetStateOfCharge(c *gin.Context) {
//		feeders := c.QueryArray("feeders")
//		if len(feeders) == 0 {
//			response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode,"请求参数缺失",nil), nil)
//			return
//		}
//
//		result, err := ctrl.StatisticsService.GetStateOfCharge(c.Request.Context(), feeders)
//		if err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		response.WriteYfkResponse(c, result, nil)
//	}
//
// // GetHomePageParams 查询系统首页新能源参数
// // @Summary 查询系统首页新能源参数
// // @Tags 配网光储充统计
// // @Param subregionMrid query string true "子区域mrid"
// // @Success 200 {object} response.ResultData
// // @Router /common/dataquery/statistics/getHomePageParams [get]
//
//	func (ctrl *StatisticsController) GetHomePageParams(c *gin.Context) {
//		subregionMrid := c.Query("subregionMrid")
//		if subregionMrid == "" {
//			response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode,"请求参数缺失",nil), nil)
//			return
//		}
//
//		result, err := ctrl.StatisticsService.GetHomePageParams(c.Request.Context(), subregionMrid)
//		if err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		response.WriteYfkResponse(c, result, nil)
//	}
//
// // GetConsumeRate 查询台区光伏消纳率
// // @Summary 查询台区光伏消纳率
// // @Tags 配网光储充统计
// // @Param radioAreaMrids body []string true "台区MRID列表"
// // @Success 200 {object} response.ResultData
// // @Router /common/dataquery/statistics/getConsumeRate [post]
//
//	func (ctrl *StatisticsController) GetConsumeRate(c *gin.Context) {
//		var radioAreaMrids []string
//		if err := c.ShouldBindBodyWithJSON(&radioAreaMrids); err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		result, err := ctrl.StatisticsService.GetConsumeRate(c.Request.Context(), radioAreaMrids)
//		if err != nil {
//			response.WriteYfkResponse(c,  err,nil)
//			return
//		}
//
//		response.WriteYfkResponse(c, result, nil)
//	}

// GetConventionLoadLine 查询区域常规负荷曲线
// @Summary 查询区域范围常规负荷曲线
// @Tags 配网光储充统计
// @Param beginTime query string true "开始时间" example(2025-03-05 00:00:00)
// @Param endTime query string true "结束时间" example(2025-03-05 23:59:59)
// @Param subregionMrid query string true "子区域mrid"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getConventionLoadLine [get]
func (ctrl *StatisticsController) GetConventionLoadLine(c *gin.Context) {
	beginTime := c.Query("beginTime")
	endTime := c.Query("endTime")
	subregionMrid := c.Query("subregionMrid")

	if beginTime == "" || endTime == "" || subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.GetConventionLoadLine(c.Request.Context(), beginTime, endTime, subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetCourtsList 查询馈线下光伏或负荷台区列表
// @Summary 查询光伏或负荷台区列表
// @Tags 配网光储充统计
// @Param feederId query string true "馈线id"
// @Param type query string true "类型"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getCourtsList [get]
func (ctrl *StatisticsController) GetCourtsList(c *gin.Context) {
	feederId := c.Query("feederId")
	typeParam := c.Query("type")

	if feederId == "" || typeParam == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.GetCourtsList(c.Request.Context(), feederId, typeParam)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

// GetStorageAdjustment 查询区域下储能台区的上下调节能力
// @Summary 查询区域下储能台区的上下调节能力
// @Tags 配网光储充统计
// @Param subregionMrid query string true "子区域mrid"
// @Success 200 {object} response.ResultData
// @Router /common/dataquery/statistics/getStorageAdjustment [get]
func (ctrl *StatisticsController) GetStorageAdjustment(c *gin.Context) {
	subregionMrid := c.Query("subregionMrid")
	if subregionMrid == "" {
		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode, "请求参数缺失", nil), nil)
		return
	}

	result, err := ctrl.StatisticsService.GetStorageAdjustment(c.Request.Context(), subregionMrid)
	if err != nil {
		response.WriteYfkResponse(c, err, nil)
		return
	}

	response.WriteYfkResponse(c, nil, result)
}

//// GetCourtsListByType 查询馈线下指定类型设备的台区列表
//// @Summary 查询馈线下指定类型设备的台区列表
//// @Tags 配网光储充统计
//// @Param feederId query string true "馈线id"
//// @Param type query string true "类型"
//// @Success 200 {object} response.ResultData
//// @Router /common/dataquery/statistics/getCourtsListByType [get]
//func (ctrl *StatisticsController) GetCourtsListByType(c *gin.Context) {
//	feederId := c.Query("feederId")
//	typeParam := c.Query("type")
//
//	if feederId == "" || typeParam == "" {
//		response.WriteYfkResponse(c, errors.WithCode(code.ErrBusinessCode,"请求参数缺失",nil), nil)
//		return
//	}
//
//	result, err := ctrl.StatisticsService.GetCourtsListByType(c.Request.Context(), feederId, typeParam)
//	if err != nil {
//		response.WriteYfkResponse(c,  err,nil)
//		return
//	}
//
//	response.WriteYfkResponse(c, result, nil)
//}
