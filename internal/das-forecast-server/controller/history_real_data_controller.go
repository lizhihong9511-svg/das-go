package controller

import (
	"fmt"
	"reflect"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/historyrealdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// InstallHistoryRealDataRouter 注册历史实时数据相关路由。
func InstallHistoryRealDataRouter(router *gin.Engine) {
	g := router.Group("config/forecast/history-real-data")
	ctrl := newHistoryRealDataController(service.NewService().HistoryRealDataService())
	g.POST("/add", ctrl.Add)                    // 手动新增
	g.PUT("/update", ctrl.Update)               // 手动修改
	g.DELETE("/delete", ctrl.Delete)            // 手动删除
	g.GET("/get", ctrl.Get)                     // 单条查询
	g.POST("/list", ctrl.List)                  // 列表查询（不分页）
	g.POST("/page", ctrl.Page)                  // 分页查询
	g.POST("/import", ctrl.Import)              // Excel 导入（UPSERT 覆盖）
	g.GET("/excelExport", ctrl.ExcelExport)     // 数据导出
	g.GET("/excelTemplate", ctrl.ExcelTemplate) // 模板下载
}

type historyRealDataController struct {
	service srv_interface.HistoryRealDataService
}

func newHistoryRealDataController(srv srv_interface.HistoryRealDataService) *historyRealDataController {
	return &historyRealDataController{service: srv}
}

// historyRealDataExcelHeaders 历史/模板/导入共用的 Excel 列配置。
//
// 表头固定顺序：设备台账mrid | 台区mrid | 采集点mrid | 记录时间 | 功率值；
// Field 与 historyrealdata.HistoryRealDataImportVO / HistoryRealData 字段名对应。
func historyRealDataExcelHeaders() []utils.ExcelHeader {
	return []utils.ExcelHeader{
		{Field: "Mrid", Title: "设备台账mrid", Required: true, Width: 22},
		{Field: "RadioAreaMrid", Title: "台区mrid", Width: 22},
		{Field: "MonitorMrid", Title: "采集点mrid", Width: 22},
		{Field: "RecordTime", Title: "记录时间", Required: true, Width: 22},
		{Field: "Value", Title: "功率值", Required: true, Width: 14},
		{Field: "ModelType", Title: "数据类型（Photovoltaic/Load）", Required: true, Width: 14},
	}
}

// Add 手动新增一条历史实时数据。
//
// (mrid, record_time) 已存在时返回业务错误（不覆盖，明确提示维护者）。
func (ctrl *historyRealDataController) Add(context *gin.Context) {
	var d historyrealdata.HistoryRealData
	if err := context.ShouldBindBodyWithJSON(&d); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	ok, err := ctrl.service.Add(context, &d)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, ok)
}

// Update 手动修改历史实时数据（按 id）。
func (ctrl *historyRealDataController) Update(context *gin.Context) {
	var d historyrealdata.HistoryRealData
	if err := context.ShouldBindBodyWithJSON(&d); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	ok, err := ctrl.service.Update(context, &d)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, ok)
}

// Delete 手动删除历史实时数据（按 id + 月份子表定位，query 传参）。
//
// query：id 必填；month = 记录所在月份子表后缀 YYYYMM（如 202610）必填。
// 分表后无法仅凭 id 定位物理子表（id 不含时间语义），由前端从列表行数据取 month 透传。
func (ctrl *historyRealDataController) Delete(context *gin.Context) {
	id := context.Query("id")
	month := context.Query("month")
	ok, err := ctrl.service.Delete(context, id, month)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, ok)
}

// Get 单条查询（按 id + 月份子表定位，query 传参）。
//
// query：id 必填；month = 记录所在月份子表后缀 YYYYMM 必填。
func (ctrl *historyRealDataController) Get(context *gin.Context) {
	id := context.Query("id")
	month := context.Query("month")
	res, err := ctrl.service.Get(context, id, month)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List 列表查询（不分页，record_time asc）。
func (ctrl *historyRealDataController) List(context *gin.Context) {
	var dto api.HistoryRealDataQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	res, err := ctrl.service.List(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page 分页查询；Page/Rows 为空时 service 按 1/20 兜底。
func (ctrl *historyRealDataController) Page(context *gin.Context) {
	var dto api.HistoryRealDataQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请求体解析失败"), nil)
		return
	}
	rows, total, err := ctrl.service.Page(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 包装为 {list, total} 给前端 PageInfo 组件算总页数；
	// 与 forecastWeatherController.Page 的分页响应结构保持一致。
	pageSize := 20
	if dto.Rows != nil && *dto.Rows > 0 {
		pageSize = int(*dto.Rows)
	}
	response.WriteYfkResponse(context, nil, rows, response.WithYfkResponsePage(pageSize, int(total)))
}

// ExcelExport 导出历史实时数据为 Excel（参考 forecastWeatherController.ExcelExport 风格）。
//
// 入参（query）：radioAreaMrid/mrid/monitorMrid/startTime/endTime/fileName/fileType。
func (ctrl *historyRealDataController) ExcelExport(context *gin.Context) {
	var dto api.HistoryRealDataExportDTO
	if err := context.ShouldBindQuery(&dto); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, "绑定参数失败"), nil)
		return
	}

	list, err := ctrl.service.List(context, api.HistoryRealDataQueryDTO{
		RadioAreaMrid: dto.RadioAreaMrid,
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		MonitorMrid:   dto.MonitorMrid,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出历史实时数据%d条", len(list))

	config := &utils.ExcelConfig{
		SheetName:  "历史实时数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers:    historyRealDataExcelHeaders(),
	}
	excelUtil := utils.NewExcelUtil(config)

	fileName := dto.FileName
	if fileName == "" {
		fileName = fmt.Sprintf("历史实时数据_%s.xlsx", time.Now().Format("20060102"))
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
// 仅导出表头 + 一行示例行，表头与 ExcelUtil.Import 配置完全一致，
// 保证导入时表头校验能通过。
func (ctrl *historyRealDataController) ExcelTemplate(context *gin.Context) {
	templates := []historyrealdata.HistoryRealDataImportVO{
		{
			Mrid:          "DEV_0001",
			RadioAreaMrid: "AREA_0001",
			MonitorMrid:   "MP_0001",
			RecordTime:    "2026-10-20 00:00:00",
			Value:         12.5,
			ModelType:     "Photovoltaic",
		},
	}

	config := &utils.ExcelConfig{
		SheetName:    "历史实时数据",
		DataStartRow: 2,
		AutoFilter:   true,
		FreezePane:   "A2",
		Headers:      historyRealDataExcelHeaders(),
	}
	excelUtil := utils.NewExcelUtil(config)
	fileName := fmt.Sprintf("历史实时数据导入模板_%s.xlsx", time.Now().Format("20060102"))
	if err := excelUtil.Export(context, templates, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, "导出模板失败"), nil)
		return
	}
}

// Import Excel 导入（参考 forecastWeatherController.Import 风格）。
//
// 文件表单字段：file
//
// 行为：
//  1. utils.ExcelUtil.Import 反射映射到 HistoryRealDataImportVO，行级校验失败
//     聚合到 utils.ImportError 整体返回；
//  2. 记录时间归一化：utils.ParseTimeString 兼容 Excel 各种时间形态
//     （"2026/9/25 0:00:15" / Excel 序列号等），无法解析的行 warn 跳过；
//  3. 交给 service.BatchSave 按 (mrid, record_time) UPSERT 落库，
//     与已有数据冲突时覆盖旧值（"后导入者为准"）。
func (ctrl *historyRealDataController) Import(context *gin.Context) {
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}

	excelUtil := utils.NewExcelUtil(&utils.ExcelConfig{
		SheetName:    "历史实时数据",
		DataStartRow: 2,
		Headers:      historyRealDataExcelHeaders(),
	})
	result, err := excelUtil.Import(file, reflect.TypeOf(historyrealdata.HistoryRealDataImportVO{}))
	if err != nil {
		if importErr, ok := err.(*utils.ImportError); ok {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "%s", importErr.Error()), nil)
			return
		}
		response.WriteYfkResponse(context, errors.WithCode(500, "%s", err.Error()), nil)
		return
	}
	vos := result.([]historyrealdata.HistoryRealDataImportVO)

	// VO 转领域实体：时间归一化 + 审计时间，再交 service 批量 UPSERT 落库。
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()
	rows := make([]*historyrealdata.HistoryRealData, 0, len(vos))
	for _, vo := range vos {
		t, normalized, parseErr := utils.ParseTimeString(vo.RecordTime)
		if parseErr != nil {
			log.Warnf("历史实时数据导入跳过一行，时间格式无法解析: %v, raw=%q", parseErr, vo.RecordTime)
			continue
		}
		rows = append(rows, &historyrealdata.HistoryRealData{
			RadioAreaMrid:   vo.RadioAreaMrid,
			Mrid:            vo.Mrid,
			MonitorMrid:     vo.MonitorMrid,
			RecordTime:      normalized,
			ModelType:       vo.ModelType,
			RecordTimeStamp: t.Unix(),
			Value:           vo.Value,
			CreateTime:      createStr,
			CreateTimeStamp: createStamp,
		})
	}

	n, err := ctrl.service.BatchSave(context, rows)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导入历史实时数据%d条", n)
	response.WriteYfkResponse(context, nil, map[string]int{"imported": n})
}
