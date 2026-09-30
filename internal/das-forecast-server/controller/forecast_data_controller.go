package controller

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

const (
	errForecastDataParseBody = "请求体解析失败"
	errForecastDataMonth     = "月份格式错误，应为YYYYMM"
)

func InstallForecastDataRouter(router *gin.Engine) {
	g := router.Group("config/forecast/data")
	forecastDataController := newForecastDataController(service.NewService().ForecastDataService())
	g.POST("/add", forecastDataController.Add)
	g.DELETE("/delete", forecastDataController.Delete)
	g.PUT("/update", forecastDataController.Update)
	g.GET("/get", forecastDataController.Get)
	g.POST("/list", forecastDataController.List)
	g.POST("/statisticsData", forecastDataController.StatisticsData)
	g.POST("/decomposeLoadCurve", forecastDataController.DecomposeLoadCurve)
	g.POST("/excelExport", forecastDataController.ExcelExport)
}

type ForecastDataController struct {
	forecastDataService srv_interface.ForecastDataService
}

func newForecastDataController(srv srv_interface.ForecastDataService) *ForecastDataController {
	return &ForecastDataController{forecastDataService: srv}
}

// Add 写入预测数据。
func (ctrl *ForecastDataController) Add(context *gin.Context) {
	var d forecastdata.ForecastData
	if err := context.ShouldBindBodyWithJSON(&d); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataParseBody), nil)
		return
	}
	res, err := ctrl.forecastDataService.Add(context, &d)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete 按 ID + month 删除预测数据。
// id 与 month 走 query 参数。
func (ctrl *ForecastDataController) Delete(context *gin.Context) {
	id := context.Query("id")
	month := context.Query("month")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	if month == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "月份不能为空"), nil)
		return
	}
	res, err := ctrl.forecastDataService.Delete(context, id, month)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update 按 ID 更新预测数据；定位子表依赖 body 里的 CreateTime/CreateTimeStamp。
func (ctrl *ForecastDataController) Update(context *gin.Context) {
	var d forecastdata.ForecastData
	if err := context.ShouldBindBodyWithJSON(&d); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataParseBody), nil)
		return
	}
	res, err := ctrl.forecastDataService.Update(context, &d)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Get 按 ID + month 查询单条预测数据。
func (ctrl *ForecastDataController) Get(context *gin.Context) {
	id := context.Query("id")
	month := context.Query("month")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	if month == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "月份不能为空"), nil)
		return
	}
	if !forecastdata.IsValidMonthSuffix(month) {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataMonth), nil)
		return
	}
	res, err := ctrl.forecastDataService.Get(context, id, month)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List 按时间范围查询预测数据列表（不分页，跨月合并）。
//
// 入参：mrid/model_type/algorithm_type/start_time/end_time；
// 至少传一个时间范围。
func (ctrl *ForecastDataController) List(context *gin.Context) {
	var dto api.ForecastDataQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataParseBody), nil)
		return
	}
	res, err := ctrl.forecastDataService.List(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// StatisticsData 预测数据统计：
//   - 跨月聚合预测值的 MAX / MIN / AVG / COUNT；
//   - 通过 Mrid/modelType/algorithmType 在 t_base_forecast_model
//     中查找匹配模型，返回训练数据量与质量。
func (ctrl *ForecastDataController) StatisticsData(context *gin.Context) {
	var dto api.ForecastDataStatisticsDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataParseBody), nil)
		return
	}
	res, err := ctrl.forecastDataService.Statistics(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// DecomposeLoadCurve 负荷预测曲线分解：
//   - 入参：mrid/model_type/algorithm_type/start_time/end_time（与 List 一致）；
//   - 返回：每个采样点的 power / base_load / weather_load，
//     以及区间总电量 / 基础电量 / 气象贡献电量；
//   - 算法：min-baseline（基础负荷 = 全段最小值）。
//
// 前端可基于 points 直接画双线/堆叠面积图；电量字段用于卡片统计。
func (ctrl *ForecastDataController) DecomposeLoadCurve(context *gin.Context) {
	var dto api.DecomposeLoadCurveRequest
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		//nolint:govet
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errForecastDataParseBody), nil)
		return
	}
	res, err := ctrl.forecastDataService.DecomposeLoadCurve(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ExcelExport 导出预测数据为 Excel。
//
// 入参（query）字段与 List 一致：mrid/model_type/algorithm_type/start_time/end_time；
// 另支持 file_name / file_type 自定义文件名。
//
// 行为：
//   - 复用 forecastDataService.List 拉取全部命中记录（不分页，跨月合并）；
//   - 通过 utils.ExcelUtil.Export 流式写入 HTTP 响应；
//   - 数据量较大时建议在调用方对时间范围收敛。
func (ctrl *ForecastDataController) ExcelExport(context *gin.Context) {
	var dto api.ForecastDataExportDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "绑定参数失败"), nil)
		return
	}

	list, err := ctrl.forecastDataService.List(context, api.ForecastDataQueryDTO{
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出预测数据%d条", len(list))

	config := &utils.ExcelConfig{
		SheetName:  "预测数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "ID", Title: "主键", Width: 24},
			{Field: "ModelName", Title: "模型名称", Width: 20},
			{Field: "Mrid", Title: "台账Mrid", Width: 24},
			{Field: "ModelType", Title: "模型类型", Width: 14},
			{Field: "AlgorithmType", Title: "算法类型", Width: 14},
			{Field: "CreateTime", Title: "创建时间", Width: 20},
			{Field: "CreateTimeStamp", Title: "创建时间戳", Width: 16},
			{Field: "Value", Title: "预测值", Width: 14},
		},
	}

	excelUtil := utils.NewExcelUtil(config)
	fileName := dto.FileName
	if fileName == "" {
		fileName = fmt.Sprintf("预测数据_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if dto.FileType != "" {
			fileName = fileName + "." + dto.FileType
		} else {
			fileName = fileName + ".xlsx"
		}
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, "导出失败"), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}
