package controller

import (
	"fmt"
	"reflect"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallForecastWeatherRouter 注册气象数据相关路由。
func InstallForecastWeatherRouter(router *gin.Engine) {
	g := router.Group("config/forecast/weather")
	ctrl := newForecastWeatherController(service.NewService().WeatherDataService())
	g.POST("/import", ctrl.Import)              // Excel 兜底导入（预测）
	g.POST("/importActual", ctrl.ImportActual)  // Excel 兜底导入（实测）
	g.POST("/list", ctrl.List)                  // 查询
	g.POST("/page", ctrl.Page)                  // 查询
	g.GET("/excelExport", ctrl.ExcelExport)     // 数据导出
	g.GET("/excelTemplate", ctrl.ExcelTemplate) // 模板下载
}

type forecastWeatherController struct {
	weatherService srv_interface.WeatherDataService
}

func newForecastWeatherController(srv srv_interface.WeatherDataService) *forecastWeatherController {
	return &forecastWeatherController{weatherService: srv}
}

// ExcelExport 导出气象数据为 Excel（参考 FeederController.ExcelExport 风格）。
//
// 入参（query）：region/start_time/end_time/file_name/file_type。
func (ctrl *forecastWeatherController) ExcelExport(context *gin.Context) {
	var dto api.WeatherDataExportDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "绑定参数失败"), nil)
		return
	}

	list, err := ctrl.weatherService.List(context, api.WeatherDataQueryDTO{
		SubregionMrid: dto.SubregionMrid,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出气象数据%d条", len(list))

	config := &utils.ExcelConfig{
		SheetName:  "气象数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "DataTime", Title: "时间", Width: 22},
			{Field: "SubregionMrid", Title: "地区mrid", Width: 15},
			{Field: "SubregionName", Title: "地区name", Width: 15},
			{Field: "Latitude", Title: "纬度", Width: 12},
			{Field: "Longitude", Title: "经度", Width: 12},
			{Field: "Radiation", Title: "辐射", Width: 14},
			{Field: "Temp", Title: "温度", Width: 12},
			{Field: "Source", Title: "来源", Width: 12},
		},
	}

	excelUtil := utils.NewExcelUtil(config)
	fileName := dto.FileName
	if fileName == "" {
		fileName = fmt.Sprintf("气象数据_%s.xlsx", time.Now().Format("20060102"))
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

// ExcelTemplate 下载导入模板。
//
// 仅导出表头 + 一行示例行，方便用户参照填写。
// 表头与 ExcelUtil.Import 配置完全一致（时间 / 地区 / 纬度 / 经度 / 辐射 / 温度），
// 保证导入时表头校验能通过。
func (ctrl *forecastWeatherController) ExcelTemplate(context *gin.Context) {
	templates := []forecastweatherdata.WeatherImportVO{
		{
			DataTime:      "2026-09-25 00:00:00",
			SubregionMrid: "cd1213131",
			SubregionName: "成都",
			Latitude:      30.66,
			Longitude:     104.07,
			Radiation:     0,
			Temp:          18.5,
		},
	}

	config := &utils.ExcelConfig{
		SheetName:    "气象数据",
		DataStartRow: 2,
		AutoFilter:   true,
		FreezePane:   "A2",
		Headers: []utils.ExcelHeader{
			{Field: "DataTime", Title: "时间", Required: true, Width: 22},
			{Field: "SubregionMrid", Title: "地区mrid", Required: true, Width: 15},
			{Field: "SubregionName", Title: "地区name", Width: 15},
			{Field: "Latitude", Title: "纬度", Width: 12},
			{Field: "Longitude", Title: "经度", Width: 12},
			{Field: "Radiation", Title: "辐射", Width: 14},
			{Field: "Temp", Title: "温度", Width: 12},
		},
	}
	excelUtil := utils.NewExcelUtil(config)
	fileName := fmt.Sprintf("气象数据导入模板_%s.xlsx", time.Now().Format("20060102"))
	if err := excelUtil.Export(context, templates, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, "导出模板失败"), nil)
		return
	}
}

// Import Excel 兜底导入（参考 FeederController.ExcelIncImport 风格）。
//
// 入参（query）：file_name / file_type（仅记录用，ExcelUtil 自动识别格式）。
// 文件表单字段：file
//
// 行为：
//  1. 通过 utils.ExcelUtil.Import 反射映射到 WeatherImportVO；
//  2. 行级校验失败聚合到 utils.ImportError；
//  3. 时间字段归一化：通过 utils.ParseTimeString 兼容 Excel 各种时间形态
//     （如 "2026-09-25 00:00:15" / "2026/9/25 0:00:15" / Excel 序列号等）；
//  4. 校验通过的数据交给 weatherService.BatchSave 落库。
func (ctrl *forecastWeatherController) Import(context *gin.Context) {
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}

	config := &utils.ExcelConfig{
		SheetName:    "气象数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "DataTime", Title: "时间", Required: true, Width: 22},
			{Field: "SubregionMrid", Title: "地区mrid", Required: true, Width: 15},
			{Field: "SubregionName", Title: "地区name", Width: 15},
			{Field: "Latitude", Title: "纬度", Width: 12},
			{Field: "Longitude", Title: "经度", Width: 12},
			{Field: "Radiation", Title: "辐射", Width: 14},
			{Field: "Temp", Title: "温度", Width: 12},
		},
	}

	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(forecastweatherdata.WeatherImportVO{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "%s", importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, "%s", err.Error()), nil)
		return
	}
	vos := result.([]forecastweatherdata.WeatherImportVO)

	// 把 VO 转换为领域实体，再调用 service 落库（按 DataTimeStamp 自动分表）。
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.UnixMilli()
	rows := make([]*forecastweatherdata.ForecastWeatherData, 0, len(vos))
	for _, vo := range vos {
		// 1. 时间归一化：兼容 Excel 各种时间格式（"2026/9/25 0:00:15" / Excel 序列号等）。
		var ts int64
		var dataTime string
		if vo.DataTime != "" {
			t, normalized, parseErr := utils.ParseTimeString(vo.DataTime)
			if parseErr != nil {
				log.Warnf("气象数据导入跳过一行，时间格式无法解析: %s, raw=%q", parseErr.Error(), vo.DataTime)
				continue
			}
			ts = t.Unix()
			dataTime = normalized
		} else if vo.DataTimeStamp > 0 {
			// 没有 DataTime 但有 DataTimeStamp，按秒级时间戳回填。
			ts = vo.DataTimeStamp
			dataTime = time.Unix(ts, 0).Format("2006-01-02 15:04:05")
		} else {
			continue
		}
		rows = append(rows, &forecastweatherdata.ForecastWeatherData{
			SubregionMrid:   vo.SubregionMrid,
			SubregionName:   vo.SubregionName,
			Latitude:        vo.Latitude,
			Longitude:       vo.Longitude,
			DataTime:        dataTime,
			DataTimeStamp:   ts,
			Radiation:       vo.Radiation,
			Temp:            vo.Temp,
			Source:          "forecast",
			CreateTime:      createStr,
			CreateTimeStamp: createStamp,
		})
	}

	n, err := ctrl.weatherService.BatchSave(context, rows)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导入气象数据%d条", n)
	response.WriteYfkResponse(context, nil, map[string]int{"imported": n})
}

// ImportActual 实测气象数据 Excel 兜底导入。
//
// 与 Import 的差异：
//   - 落表：actual_weather_data_YYYYMM（实测表，与预测表物理隔离，互不覆盖）；
//   - 默认 Source：archive（实测来源）；
//   - Excel 表头布局与预测导入完全一致，便于维护同一份模板。
//
// 行为：
//  1. 通过 utils.ExcelUtil.Import 反射映射到 actualweatherdata.ActualWeatherImportVO；
//  2. 行级校验失败聚合到 utils.ImportError；
//  3. 时间字段归一化（utils.ParseTimeString）；
//  4. 校验通过的数据交给 weatherService.BatchSaveActual 落库（按 DataTimeStamp 自动分表）。
func (ctrl *forecastWeatherController) ImportActual(context *gin.Context) {
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}

	config := &utils.ExcelConfig{
		SheetName:    "气象数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "DataTime", Title: "时间", Required: true, Width: 22},
			{Field: "SubregionMrid", Title: "地区mrid", Required: true, Width: 15},
			{Field: "SubregionName", Title: "地区name", Width: 15},
			{Field: "Latitude", Title: "纬度", Width: 12},
			{Field: "Longitude", Title: "经度", Width: 12},
			{Field: "Radiation", Title: "辐射", Width: 14},
			{Field: "Temp", Title: "温度", Width: 12},
		},
	}

	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(actualweatherdata.ActualWeatherImportVO{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "%s", importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, "%s", err.Error()), nil)
		return
	}
	vos := result.([]actualweatherdata.ActualWeatherImportVO)

	// 把 VO 转换为领域实体，再调用 service 落库（按 DataTimeStamp 自动分表到实测表）。
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()
	rows := make([]*actualweatherdata.ActualWeatherData, 0, len(vos))
	for _, vo := range vos {
		// 1. 时间归一化：兼容 Excel 各种时间格式（"2026/9/25 0:00:15" / Excel 序列号等）。
		var ts int64
		var dataTime string
		if vo.DataTime != "" {
			t, normalized, parseErr := utils.ParseTimeString(vo.DataTime)
			if parseErr != nil {
				log.Warnf("实测气象数据导入跳过一行，时间格式无法解析: %s, raw=%q", parseErr.Error(), vo.DataTime)
				continue
			}
			ts = t.Unix()
			dataTime = normalized
		} else if vo.DataTimeStamp > 0 {
			// 没有 DataTime 但有 DataTimeStamp，按秒级时间戳回填。
			ts = vo.DataTimeStamp
			dataTime = time.Unix(ts, 0).Format("2006-01-02 15:04:05")
		} else {
			continue
		}
		rows = append(rows, &actualweatherdata.ActualWeatherData{
			SubregionMrid:   vo.SubregionMrid,
			SubregionName:   vo.SubregionName,
			Latitude:        vo.Latitude,
			Longitude:       vo.Longitude,
			DataTime:        dataTime,
			DataTimeStamp:   ts,
			Radiation:       vo.Radiation,
			Temp:            vo.Temp,
			Source:          "archive",
			CreateTime:      createStr,
			CreateTimeStamp: createStamp,
		})
	}

	n, err := ctrl.weatherService.BatchSaveActual(context, rows)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导入实测气象数据%d条", n)
	response.WriteYfkResponse(context, nil, map[string]int{"imported": n})
}

// List 查询气象数据列表（按时间范围 + region 跨月合并）。
func (ctrl *forecastWeatherController) List(context *gin.Context) {
	var dto api.WeatherDataQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	res, err := ctrl.weatherService.List(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl *forecastWeatherController) Page(context *gin.Context) {
	var dto api.WeatherDataQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	rows, total, err := ctrl.weatherService.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 包装为 {list, total} 给前端 PageInfo 组件算总页数；
	// 与 forecastModelController.Page 的分页响应结构保持一致。
	response.WriteYfkResponse(context, nil, rows, response.WithYfkResponsePage(int(*dto.Rows), int(total)))
}
