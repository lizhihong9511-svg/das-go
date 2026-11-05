package controller

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallForecastAccuracyRouter 注册预测准确率查询路由。
func InstallForecastAccuracyRouter(router *gin.Engine) {
	g := router.Group("config/forecast/accuracy")
	ctrl := newForecastAccuracyController(service.NewService().ForecastAccuracyService())
	g.POST("/list", ctrl.List)
	g.POST("/excelExport", ctrl.ExcelExport)
	g.GET("/calculateDailyAccuracy", ctrl.CalculateDailyAccuracy)
}

type forecastAccuracyController struct {
	accuracyService srv_interface.ForecastAccuracyService
}

func newForecastAccuracyController(srv srv_interface.ForecastAccuracyService) *forecastAccuracyController {
	return &forecastAccuracyController{accuracyService: srv}
}

// List 历史预测准确率查询。
func (ctrl *forecastAccuracyController) List(context *gin.Context) {
	var dto api.ForecastAccuracyRecordQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	res, err := ctrl.accuracyService.List(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ExcelExport 历史预测准确率导出为 Excel。
//
// 入参（query）与 List 一致：mrid/model_type/algorithm_type/start_time/end_time；
// 另支持 file_name / file_type 自定义文件名。
//
// 行为：
//   - 复用 accuracyService.List 拉取全部命中记录（不分页）；
//   - 通过 utils.ExcelUtil.Export 流式写入 HTTP 响应。
func (ctrl *forecastAccuracyController) ExcelExport(context *gin.Context) {
	var dto api.ForecastAccuracyRecordExportDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "绑定参数失败"), nil)
		return
	}

	list, err := ctrl.accuracyService.List(context, api.ForecastAccuracyRecordQueryDTO{
		Mrid:          dto.Mrid,
		RadioAreaMrid: dto.RadioAreaMrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出历史准确率%d条", len(list))

	config := &utils.ExcelConfig{
		SheetName:  "历史准确率",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "ID", Title: "主键", Width: 10},
			{Field: "StatDate", Title: "统计日期", Width: 14},
			{Field: "Mrid", Title: "台账Mrid", Width: 24},
			{Field: "ModelType", Title: "模型类型", Width: 14},
			{Field: "AlgorithmType", Title: "算法类型", Width: 14},
			{Field: "SampleCount", Title: "样本数", Width: 10},
			{Field: "Mae", Title: "MAE", Width: 12},
			{Field: "Mape", Title: "MAPE", Width: 12},
			{Field: "Rmse", Title: "RMSE", Width: 12},
			{Field: "Accuracy", Title: "准确率", Width: 12},
			{Field: "CreateTime", Title: "创建时间", Width: 20},
		},
	}

	excelUtil := utils.NewExcelUtil(config)
	fileName := dto.FileName
	if fileName == "" {
		fileName = fmt.Sprintf("历史准确率_%s.xlsx", time.Now().Format("20060102"))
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

func (ctrl *forecastAccuracyController) CalculateDailyAccuracy(context *gin.Context) {
	date := context.Query("date")
	res, err := ctrl.accuracyService.CalculateDailyAccuracy(context, date)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}
