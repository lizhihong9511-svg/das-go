package controller

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// 预先定义的 const 字符串字面量：errors.WithCode 第二个参数被 go vet
// 视为 format string（依赖 pkg-base/errors.WithCode 的签名风格），
// 所以字面量需用 const 声明而非 :=，避免触发 "non-constant format string" 报警。
const (
	errIDEmpty             = "id不能为空"
	errParseBody           = "请求体解析失败"
	errReadUploadFile      = "读取上传文件失败: %s"
	errReadUploadOpenFail  = "打开上传文件失败: %s"
	errReadUploadBytesFail = "读取 ONNX 字节失败: %s"
)

func InstallForecastModelRouter(router *gin.Engine) {
	g := router.Group("config/forecast/model")
	forecastModelController := newForecastModelController(service.NewService().ForecastModelService())
	g.POST("/add", forecastModelController.Add)      // 合并新增 + 上传 Excel
	g.GET("/delete", forecastModelController.Delete) // 物理删除 + 联动清理 Excel
	g.POST("/update", forecastModelController.Update)
	g.GET("/get", forecastModelController.Get)
	g.GET("/page", forecastModelController.Page)
	g.GET("/train", forecastModelController.Train) // 触发模型训练
	g.GET("/apply", forecastModelController.Apply) // 应用模型（仅更新 status + apply_time）

	// Excel 文件元信息 + 下载（GET，浏览器可直接打开 / a 标签触发）。
	g.GET("/excel/info", forecastModelController.GetExcelInfo)
	g.GET("/excel/download", forecastModelController.DownloadExcel)
	g.GET("/trainExcelTemplate", forecastModelController.TrainExcelTemplate) // 训练数据导入模板

	// ONNX 模型上传：把前端 multipart/form-data 透传到 das-python-forecast 的
	// POST /api/upload_model。
	g.POST("/uploadModel", forecastModelController.UploadModel)

	// 模型模版下载：把入参透传到 das-python-forecast 的 POST /api/upload_model/download。
	// 上游返回二进制模版文件 → 以附件形式下载；返回 JSON → 原样透传给前端。
	g.POST("/downloadModelTemplate", forecastModelController.DownloadModelTemplate)

	// 手动预测（按模型 id 触发）：服务端自行取历史 + 气象，调上游预测后落库。
	// 用 GET 而非 POST：本接口无请求体、语义为"对既有资源触发动作"，与 /train、/apply 保持一致。
	g.GET("/manualPredict", forecastModelController.ManualPredict)

	// 手动预测（按时间段）：通过 (radioAreaMrid, mrid, modelType, algorithmType) 定位预测目标，
	// startTime/endTime 指定预测时间段（不要求整数天，预测点数 = (endTime-startTime)/15min），
	// 服务端自行取过去 7 天历史 + 未来气候，调上游预测后落库。
	g.POST("/manualPredictByRange", forecastModelController.ManualPredictByRange)

	// 手动预测（Excel 入参）：按 id 选模型，把 Excel 文件交给 service 解析后调上游预测。
	g.POST("/manualPredictExcel", forecastModelController.ManualPredictWithExcel)

	// 手动预测 Excel 模板下载（GET，浏览器可直接打开 / a 标签触发）。
	// 模板结构与 utils.DefaultPredictExcelConfig 严格对齐（Sheet1=历史672行 / Sheet2=未来96行），
	// 任何对列名的修改都自动同步到模板，避免"模板能导入但解析不到列"的不一致。
	g.GET("/manualPredictExcelTemplate", forecastModelController.ManualPredictExcelTemplate)
}

type ForecastModelController struct {
	forecastModelService srv_interface.ForecastModelService
}

func newForecastModelController(srv srv_interface.ForecastModelService) *ForecastModelController {
	return &ForecastModelController{forecastModelService: srv}
}

// Add 新增预测模型 + 上传 Excel 文件（multipart/form-data 一步完成）。
//
// 业务字段（form 必填，缺失时给空字符串也可，service 层不强校验）：
//   - model_name       模型名称
//   - description      模型描述
//   - mrid             业务标识（设备/区域）
//   - model_type       模型类型
//   - algorithm_type   算法类型
//   - status           状态（Apply/Train/...）
//
// 文件字段（可选，但本接口设计目的就是携带 Excel）：
//   - file  Excel 文件
//
// 行为：
//  1. server 端生成 id（utils.GenerateID）；
//  2. 保存到 options.ForecastExcelUploadPath 下，命名 {id}_{YYYYMMDDHHMMSS}.xlsx；
//  3. 完整路径写入 t_base_forecast_model.excel_path 并 Create；
//  4. 不解析 Excel 内容、不赋值 training_data_size / training_data_quality；
//  5. 数据库写入失败时回滚删除已保存的文件。
//
// 响应：{"data": {"id": "新生成的模型ID", "excel_path": "完整保存路径"}}
func (ctrl *ForecastModelController) Add(context *gin.Context) {
	// 业务字段通过 form 取（非 JSON）。
	forecastModel := tbaseforecastmodel.TBaseForecastModel{
		Name:          context.PostForm("name"),
		SubregionMrid: context.PostForm("subregionMrid"),
		Description:   context.PostForm("description"),
		RadioAreaMrid: context.PostForm("radioAreaMrid"),
		Mrid:          context.PostForm("mrid"),
		ModelType:     context.PostForm("modelType"),
		AlgorithmType: context.PostForm("algorithmType"),
	}

	// 文件字段可选；未上传时本接口仍允许创建不带 Excel 的记录。
	file, _ := context.FormFile("file")

	id, err := ctrl.forecastModelService.AddWithExcel(context, &forecastModel, file)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]string{
		"id":         id,
		"excel_path": forecastModel.ExcelPath,
	})
}

// UploadModel 把前端 multipart/form-data 上传的 ONNX 模型透明转发到
// das-python-forecast 的 POST /api/upload_model。
//
// 入参（multipart/form-data 字段）：
//   - mrid                必填 form 字段（业务标识，model 落盘后上游用作模型 namespace）
//   - model_type          必填 form 字段
//   - algorithm_type      必填 form 字段
//   - is_variable_length  必填 form 字段（true/false）
//   - file                必填文件字段，ONNX 字节（curl -F "file=@model.onnx"）
//
// 行为：
//  1. 校验 mrid / model_type / algorithm_type / file 全部非空；
//  2. 把文件整块读入内存（ONNX 单文件通常 < 100 MB，可接受）；
//  3. 构造 httpclient.UploadModelParams，调 service.UploadModel；
//  4. 上游成功 → 回写 {"data": {success, message, model_path, status_code}}，
//     controller 不再二次落库（由前端按需触发 Add / Update）；
//  5. 任意环节失败 → 通过 WriteYfkResponse 统一返回业务错误。
func (ctrl *ForecastModelController) UploadModel(context *gin.Context) {
	id := context.PostForm("id")
	mrid := context.PostForm("mrid")
	modelType := context.PostForm("modelType")
	algorithmType := context.PostForm("algorithmType")
	isVariableStr := context.PostForm("isVariableLength")
	dataSize := context.PostForm("dataSize")
	dataQuality := context.PostForm("dataQuality")
	dataSizeInt := 0
	dataQualityFloat := 0.0
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid 不能为空"), nil)
		return
	}
	if modelType == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "model_type 不能为空"), nil)
		return
	}
	if algorithmType == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "algorithm_type 不能为空"), nil)
		return
	}
	if isVariableStr == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "is_variable_length 不能为空"), nil)
		return
	}
	if dataSize != "" {
		parsedSize, parseErr := strconv.Atoi(dataSize)
		if parseErr != nil {
			response.WriteYfkResponse(context,
				errors.WithCode(code.ErrBusinessCode, "dataSize 解析失败，必须为整数: %s", parseErr.Error()),
				nil)
			return
		}
		dataSizeInt = parsedSize
	}
	if dataQuality != "" {
		parsedQuality, parseErr := strconv.ParseFloat(dataQuality, 64)
		if parseErr != nil {
			response.WriteYfkResponse(context,
				errors.WithCode(code.ErrBusinessCode, "dataQuality 解析失败，必须为浮点数: %s", parseErr.Error()),
				nil)
			return
		}
		dataQualityFloat = parsedQuality
	}
	isVariable, err := strconv.ParseBool(isVariableStr)
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "is_variable_length 解析失败，必须为 true/false"), nil)
		return
	}

	fileHeader, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errReadUploadFile, err.Error()), nil)
		return
	}
	if fileHeader == nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "ONNX 文件未上传"), nil)
		return
	}
	if fileHeader.Size <= 0 {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "ONNX 文件为空"), nil)
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errReadUploadOpenFail, err.Error()), nil)
		return
	}
	defer src.Close()

	fileBytes, err := io.ReadAll(src)
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errReadUploadBytesFail, err.Error()), nil)
		return
	}

	log.Infof("UploadModel 接收上传: mrid=%s model_type=%s algorithm_type=%s variable=%v size=%d",
		mrid, modelType, algorithmType, isVariable, len(fileBytes))

	params := &httpclient.UploadModelParams{
		Id:               id,
		Mrid:             mrid,
		ModelType:        modelType,
		AlgorithmType:    algorithmType,
		IsVariableLength: isVariable,
		FileName:         fileHeader.Filename,
		FileContent:      fileBytes,
		TrainDataSize:    dataSizeInt,
		TrainDataQuality: dataQualityFloat,
	}
	result, err := ctrl.forecastModelService.UploadModel(context, params)
	if err != nil {
		// 上游非 2xx 或本地解析失败：把上游详细 result 也回传给前端，便于排查。
		if result != nil {
			response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "上传模型失败: %s", err.Error()),
				result)
			return
		}
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// DownloadModelTemplate 下载模型模版：把入参透传到 das-python-forecast 的
// POST /api/upload_model/download。
//
// 入参（JSON body，也可走 query / form）：
//   - mrid                必填，业务标识
//   - modelType           必填，模型类型（也兼容下划线写法 model_type）
//   - algorithmType       必填，算法类型（也兼容下划线写法 algorithm_type）
//   - isVariableLength    可选，是否变长序列（也兼容下划线写法 is_variable_length，默认 false）
//
// 行为：
//  1. service 层转发上游，不落库、不改台账状态；
//  2. 上游返回二进制模版文件（Content-Type 非 JSON）→ 以附件形式写回浏览器，
//     文件名优先取上游 Content-Disposition，其次按 mrid/模型类型/算法类型生成；
//  3. 上游返回 JSON → 去掉外层信封后把 data 透传给前端（无 data 时透传整个 body）。
func (ctrl *ForecastModelController) DownloadModelTemplate(context *gin.Context) {
	var req api.ModelTemplateDownloadRequest
	// JSON body 优先（兼容驼峰 / 下划线两种字段名，见 api.ModelTemplateDownloadRequest）；
	// 未带 JSON 时回落到 query / form（便于 a 标签直接下载）。
	if strings.Contains(context.ContentType(), "application/json") {
		if err := context.ShouldBindJSON(&req); err != nil {
			response.WriteYfkResponse(context,
				errors.WithCode(code.ErrBusinessCode, "请求参数解析失败: %v", err), nil)
			return
		}
	} else if err := context.ShouldBind(&req); err != nil {
		response.WriteYfkResponse(context,
			errors.WithCode(code.ErrBusinessCode, "请求参数解析失败: %v", err), nil)
		return
	}
	// query / form 兜底：JSON body 里只给了部分字段时，剩余字段允许从 query 补齐。
	if req.Mrid == "" {
		req.Mrid = context.Query("mrid")
	}
	if req.ModelType == "" {
		req.ModelType = context.Query("modelType")
		if req.ModelType == "" {
			req.ModelType = context.Query("model_type")
		}
	}
	if req.AlgorithmType == "" {
		req.AlgorithmType = context.Query("algorithmType")
		if req.AlgorithmType == "" {
			req.AlgorithmType = context.Query("algorithm_type")
		}
	}

	params := &httpclient.ModelTemplateParams{
		Mrid:             req.Mrid,
		ModelType:        req.ModelType,
		AlgorithmType:    req.AlgorithmType,
		IsVariableLength: req.IsVariableLength,
	}

	result, err := ctrl.forecastModelService.DownloadModelTemplate(context, params)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}

	// 上游返回 JSON：原样透传业务数据。
	if result.IsJSON {
		if data, ok := result.BusinessData(); ok {
			response.WriteYfkResponse(context, nil, data)
			return
		}
		response.WriteYfkResponse(context, nil, result.Payload)
		return
	}

	// 上游返回二进制模版文件：触发浏览器下载。
	fileName := httpclient.ExtractFileName(result.ContentDisposition)
	if fileName == "" {
		fileName = fmt.Sprintf("模型模版_%s_%s_%s.onnx", params.Mrid, params.ModelType, params.AlgorithmType)
	}
	contentType := result.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	context.Header("Content-Type", contentType)
	context.Header("Content-Disposition", httpclient.BuildContentDisposition(fileName))
	context.Header("Content-Length", strconv.Itoa(len(result.Content)))
	if _, err := io.Copy(context.Writer, bytes.NewReader(result.Content)); err != nil {
		log.Errorf("DownloadModelTemplate 写出响应失败: mrid=%s err=%v", params.Mrid, err)
	}
}

// Delete 按 ID 物理删除预测模型，ID 从 query 参数 id 读取
func (ctrl *ForecastModelController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	res, err := ctrl.forecastModelService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update 按 ID 更新预测模型 +（可选）保存上传的 Excel 文件。
//
// 入参（multipart/form-data）：
//   - id              必填（form 或 query）
//   - model_name      模型名称
//   - description     模型描述
//   - mrid            业务标识
//   - status          状态（Apply/Train/...）
//   - file            可选 Excel 文件；存在则重新保存并回写 excel_path
//
// 行为：
//  1. 业务字段全量覆盖；Status="Apply" 时刷新 ApplyTime；
//  2. file 非空：保存到 options.FortExcelUploadPath 下，命名 {id}_{YYYYMMDDHHMMSS}.xlsx，
//     完整路径写入 excel_path；数据库 Save 失败时回滚删除文件。
//  3. file 为空：仅按业务字段更新，excel_path 保持原值不变。
func (ctrl *ForecastModelController) Update(context *gin.Context) {
	id := context.PostForm("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	forecastModel := tbaseforecastmodel.TBaseForecastModel{
		ID:            id,
		Name:          context.PostForm("name"),
		SubregionMrid: context.PostForm("subregionMrid"),
		Description:   context.PostForm("description"),
		Mrid:          context.PostForm("mrid"),
		ModelType:     context.PostForm("modelType"),
		AlgorithmType: context.PostForm("algorithmType"),
	}

	file, _ := context.FormFile("file")
	ok, err := ctrl.forecastModelService.UpdateWithExcel(context, &forecastModel, file)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]any{
		"updated":    ok,
		"excel_path": forecastModel.ExcelPath,
	})
}

// Get 按 ID 查询单条预测模型，ID 从 query 参数 id 读取
func (ctrl *ForecastModelController) Get(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	res, err := ctrl.forecastModelService.Get(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page 分页查询预测模型列表
func (ctrl *ForecastModelController) Page(context *gin.Context) {
	var modelQueryPageDTO api.ModelQueryPageDTO
	if err := context.ShouldBindQuery(&modelQueryPageDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errParseBody), nil)
		return
	}
	res, total, err := ctrl.forecastModelService.Page(context, modelQueryPageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 与 yfk return msg {"list":[], "total":int} 结构对齐：
	// 复用一个匿名结构体返回，避免 response 工具不支持复杂对象。
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*modelQueryPageDTO.Rows), int(total)))
}

// Apply 启用模型：仅把 status 置为 "Apply" 并刷新 apply_time。
//
// 入参（form / query）：
//   - id  必填
//
// 设计动机：与 Update 语义拆分，前端"应用"按钮不应该有覆盖其他字段的能力。
func (ctrl *ForecastModelController) Apply(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	if _, err := ctrl.forecastModelService.Apply(context, id); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// Train 触发模型训练：按 id 查模型 → 解析已保存的 Excel → 按 (model_type, algorithm_type)
// 路由到上游训练服务 → 成功后回写 training_data_size 和 status=Train。
//
// 入参（form / query）：
//   - id  必填
//
// 响应（成功）：
//   - data.success       上游 success 字段
//   - data.message       上游 message 字段
//   - data.model_id      上游返回的模型 id（如有）
//   - data.point_count   实际解析到的采样点数（≥1344）
func (ctrl *ForecastModelController) Train(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	result, pointCount, err := ctrl.forecastModelService.Train(context, id)
	if err != nil {
		// 上游 / 解析 / 路由错误一并抛出（业务已经包成 WithCode）。
		response.WriteYfkResponse(context, err, nil)
		return
	}
	payload := map[string]any{
		"point_count": pointCount,
	}
	if result != nil {
		payload["success"] = result.Success
		payload["message"] = result.Message
		payload["model_id"] = result.ModelID
		// 上游 data 块带回的字段：ONNX 文件名 + 异步任务 id（已落库）。
		payload["model_name"] = result.ModelName
		payload["task_id"] = result.TaskID
		payload["mrid"] = result.Mrid
	}
	response.WriteYfkResponse(context, nil, payload)
}

// GetExcelInfo 查询模型训练 Excel 的元信息（id 取 query）。
//
// 响应：api.ExcelInfoVO{id, createTime, fileName, fileSize}
func (ctrl *ForecastModelController) GetExcelInfo(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	info, err := ctrl.forecastModelService.GetExcelInfo(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, info)
}

// DownloadExcel 下载模型训练 Excel 文件（id 取 query）。
//
// 行为：
//   - 服务层校验模型存在 + excel_path 已落盘；
//   - 通过 gin's c.FileAttachment 触发浏览器下载；
//     filename 仅取 Base 后的纯文件名（含扩展名），不会暴露服务器目录。
func (ctrl *ForecastModelController) DownloadExcel(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	fileName, absPath, err := ctrl.forecastModelService.DownloadExcel(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// FileAttachment = File + Content-Disposition: attachment; filename="..."
	// 由浏览器接管"另存为"弹窗。
	context.FileAttachment(absPath, fileName)
}

// floatPtr 返回 *float64 字面量（TrainLoadPoint.Temp / Irradiance 是 *float64 指针）。
func floatPtr(f float64) *float64 { return &f }

// TrainExcelTemplate 下载训练数据导入模板。
//
// 仅导出表头 + 两行示例行，方便用户参照填写。
//
// 表头对齐（与 utils.DefaultTrainingExcelConfig 严格一致）：
//
//	台区名称 (RadioAreaName) | 时间 (Time) | 功率值 (Power) | 温度 (Temp) | 辐照度 (Irradiance)
//
// 保证 utils.ParseTrainingExcel 的列名匹配能命中，不退化到列下标兜底。
//
// 关于"台区名称（RadioAreaName）"：
//
//	作为 Excel 正式列（顺序 = 第 1 列），解析后进入 api.TrainLoadPoint.RadioAreaName。
//	归属台区仍以 t_base_forecast_model.mrid 为唯一权威（/config/forecast/model/add 与
//	/config/forecast/model/train 的 mrid 表单字段），Excel 里的台区名称仅作业务侧辅助标识，
//	供前端 / 上游 alg-train 联调时一眼可见。
//
// 行要求：sheet 数据行 ≥ 14 天 × 96 点/天 = 1344 行（utils.minTrainingPoints），
// 模板只展示 2 行示例，实际导入时请按 15min 步长铺平后再上传。
func (ctrl *ForecastModelController) TrainExcelTemplate(context *gin.Context) {
	templates := []api.TrainLoadPoint{
		{
			RadioAreaName: "示例台区A",
			Time:          "2024-11-14 00:00:00",
			Power:         123.4,
			Temp:          floatPtr(15.0),
			Irradiance:    floatPtr(0),
		},
		{
			RadioAreaName: "示例台区A",
			Time:          "2024-11-14 00:15:00",
			Power:         125.6,
			// Temp / Irradiance 不赋值 → 序列化为 null，
			// 对应"温度 / 辐照度缺列/留空"的真实业务样本。
		},
	}

	// 表头 Title 直接绑定 utils.DefaultTrainingExcelConfig 的列名字段，
	// 任何人改了默认列名，模板会跟随更新，不会出现"模板能导入但解析不到列"的不一致。
	config := &utils.ExcelConfig{
		SheetName:    "训练数据",
		DataStartRow: 2,
		AutoFilter:   true,
		FreezePane:   "A2",
		Headers: []utils.ExcelHeader{
			{Field: "RadioAreaName", Title: utils.DefaultTrainingExcelConfig.RadioAreaNameColName, Width: 18},
			{Field: "Time", Title: utils.DefaultTrainingExcelConfig.TimeColName, Required: true, Width: 22},
			{Field: "Power", Title: utils.DefaultTrainingExcelConfig.PowerColName, Required: true, Width: 14},
			{Field: "Temp", Title: utils.DefaultTrainingExcelConfig.TempColName, Width: 12},
			{Field: "Irradiance", Title: utils.DefaultTrainingExcelConfig.IrradianceColName, Width: 14},
		},
	}
	excelUtil := utils.NewExcelUtil(config)
	fileName := fmt.Sprintf("训练数据导入模板_%s.xlsx", time.Now().Format("20060102"))
	if err := excelUtil.Export(context, templates, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, "导出模板失败"), nil)
		return
	}
}

// ManualPredict 手动预测（按模型 id 触发）。
//
// 入参（query / form）：
//   - id  必填，预测模型 id
//
// 行为链路与每日 00:30 定时任务完全一致，由 service 复用 task.PredictionTask.RunOnceForModel：
//  1. 按 id 查模型，校验存在且 status='Apply'（未应用模型禁止预测）；
//  2. 按今日 00:00 为锚点取过去 7 天（672 点）历史功率；
//  3. 拉历史实测气象填入每点 temp / irradiance，拉目标日预测气象（96 点）；
//  4. 按 (model_type, algorithm_type) 路由到上游预测接口后返回结果并落库；
//  5. 落库 forecast_data_YYYYMM，同 model_name + create_time 覆盖写，重复调用幂等。
//
// 与 ManualPredictWithExcel 的差异：入参只需 id（无需 Excel），历史与气象由服务端自取，
// 且结果落库；Excel 版由用户提供数据、只返回预测结果不落库。
//
// 注意：这是同步接口，链路较长（查历史 → 拉气象 → 调上游 → 落库），
// 前端需给出足够的等待时间（服务端上限 10 分钟）。
// 若上游响应较慢导致前端超时，建议改用异步任务接口，此处会随请求取消而中止。
//
// 响应：{"data": {"saved": 落库条数, "mrid": 模型业务标识}}
func (ctrl *ForecastModelController) ManualPredict(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		id = context.PostForm("id")
	}
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	log.Infof("ManualPredict 接收请求: id=%s", id)

	saved, err := ctrl.forecastModelService.ManualPredictById(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]any{
		"saved": saved,
		"id":    id,
	})
}

// ManualPredictByRange 手动预测（按时间段）。
//
// 入参（JSON body）：
//   - radioAreaMrid：台区 mrid（可选，留空时取模型台账中的 radioAreaMrid）；
//   - mrid：预测对象台账 mrid（必填）；
//   - modelType：模型类型（必填）；
//   - algorithmType：算法类型（必填）；
//   - startTime：预测时间段起点（必填，格式 yyyy-MM-dd HH:mm:ss，须 15min 对齐）；
//   - endTime：预测时间段终点（必填，须 15min 对齐且晚于 startTime，预测点数 = (endTime-startTime)/15min）。
//
// 预测流程：
//   - 以 startTime 为锚点取过去 7 天历史功率 + 实测气象；
//   - 查 [startTime, endTime) 未来气候数据作为预测协变量；
//   - 调上游 ForecastStrict 接口，预测点数 = 未来气象输入点数（不要求整数天）；
//   - 预测结果落库 forecast_data_YYYYMM。
func (ctrl *ForecastModelController) ManualPredictByRange(context *gin.Context) {
	var req api.ManualPredictByRangeRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode,
			"请求参数解析失败: %v", err), nil)
		return
	}

	saved, err := ctrl.forecastModelService.ManualPredictByRange(context, req)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, map[string]any{
		"saved":     saved,
		"mrid":      req.Mrid,
		"startTime": req.StartTime,
		"endTime":   req.EndTime,
	})
}

// ManualPredictWithExcel 手动预测（Excel 入参版）。
//
// 入参（multipart/form-data）：
//   - id    必填 form 字段，预测模型 id（与 Apply 状态绑定，未就绪会被 service 拒绝）；
//   - file  必填文件字段，.xlsx 格式。
//
// Excel 结构（与 utils.ParsePredictExcel 严格一致）：
//   - Sheet1：过去 7 天历史负荷，每行 4 列（时间/功率/温度/辐照度），共 672 行；
//   - Sheet2：未来 1 天输入，每行 3 列（时间/温度/辐照度），共 96 行。
//
// 响应：与 ManualPredict 一致 —— httpclient.ForecastResult 原样透传（model_name /
// model_version / forecast_days / load_data 等），由 service 层负责按 model_type /
// algorithm_type 路由到上游。
//
// 与 ManualPredict 的差异：仅入参渠道（Excel vs JSON body），不落库预测结果，
// 业务校验（id 必填、status=Apply）保持一致。
func (ctrl *ForecastModelController) ManualPredictWithExcel(context *gin.Context) {
	id := context.PostForm("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errIDEmpty), nil)
		return
	}
	fileHeader, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, errReadUploadFile, err.Error()), nil)
		return
	}
	if fileHeader == nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "Excel 文件未上传"), nil)
		return
	}
	if fileHeader.Size <= 0 {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "Excel 文件为空"), nil)
		return
	}
	log.Infof("ManualPredictWithExcel 接收上传: id=%s filename=%s size=%d", id, fileHeader.Filename, fileHeader.Size)

	result, err := ctrl.forecastModelService.ManualPredictWithExcel(context, id, fileHeader)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// ManualPredictExcelTemplate 手动预测 Excel 数据模板下载。
//
// 用途：前端"准备数据"页面提供 .xlsx 下载，让用户按约定的列结构填写后再
// 调用 POST /config/forecast/model/manualPredictExcel。
//
// Excel 结构（与 utils.DefaultPredictExcelConfig 严格对齐，解析侧与生成侧共用列名常量）：
//   - Sheet1（默认名 "Sheet1"，name 可改但 ParsePredictExcel 按配置匹配）：
//     列：时间 / 功率 / 温度 / 辐照度
//     行数：≤672（用户至少要填过去 7 天 × 96 点/天 = 672 条记录，缺一行 ParsePredictExcel 会拒）
//   - Sheet2（默认名 "Sheet2"）：
//     列：时间 / 温度 / 辐照度
//     行数：≤96（未来 1 天 × 96 点/天）
//
// 行为：
//   - 用 excelize 直接写两个 sheet + 表头；不预先塞示例数据行（避免用户照抄示例后误传 5 行 /
//     12 行等不合规样本），仅在 A2 单元格写一行"请按 15min 步长填写 672 行"提示；
//   - 表头标题直接绑定 utils.DefaultPredictExcelConfig 的列名常量，列名改了模板自动同步；
//   - 时间列宽度给到 22、功率 / 温度 / 辐照度按需宽度，方便人工填写；
//   - Sheet1 / Sheet2 都冻结首行，便于横向滚动查看字段名。
//   - 文件名：手动预测数据模板_YYYYMMDD.xlsx，避免覆盖用户本地同名文件。
func (ctrl *ForecastModelController) ManualPredictExcelTemplate(context *gin.Context) {
	// 列名 / sheet 名从 utils.DefaultPredictExcelConfig 取（唯一真源）。
	cfg := utils.DefaultPredictExcelConfig

	f := excelize.NewFile()
	defer f.Close()

	// ----- Sheet1：过去 7 天历史负荷（672 行上限） -----
	historySheet := cfg.HistorySheetName
	if historySheet == "" {
		historySheet = "Sheet1"
	}
	if _, err := f.NewSheet(historySheet); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "创建 Sheet1 失败: %s", err.Error()), nil)
		return
	}
	// 默认新文件自带 "Sheet1" 工作区，我们重命名为目标名。
	if err := f.SetSheetName("Sheet1", historySheet); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "重命名 Sheet1 失败: %s", err.Error()), nil)
		return
	}
	historyHeaders := []string{
		cfg.HistoryTimeColName,
		cfg.HistoryPowerColName,
		cfg.HistoryTempColName,
		cfg.HistoryIrradianceColName,
	}
	if err := writeExcelTemplateHeader(f, historySheet, historyHeaders, []int{22, 14, 12, 14}); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "写入 Sheet1 表头失败: %s", err.Error()), nil)
		return
	}
	if err := f.SetCellValue(historySheet, "A2", "请按 15min 步长填写 672 行（7 天 × 96 点/天），第 1 列为时间、第 2 列为功率（必填）、第 3 列为温度、第 4 列为辐照度"); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "写入 Sheet1 提示失败: %s", err.Error()), nil)
		return
	}

	// ----- Sheet2：未来 1 天输入（96 行上限） -----
	forecastSheet := cfg.ForecastSheetName
	if forecastSheet == "" {
		forecastSheet = "Sheet2"
	}
	if _, err := f.NewSheet(forecastSheet); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "创建 Sheet2 失败: %s", err.Error()), nil)
		return
	}
	forecastHeaders := []string{
		cfg.ForecastTimeColName,
		cfg.ForecastTempColName,
		cfg.ForecastIrradianceColName,
	}
	if err := writeExcelTemplateHeader(f, forecastSheet, forecastHeaders, []int{22, 12, 14}); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "写入 Sheet2 表头失败: %s", err.Error()), nil)
		return
	}
	if err := f.SetCellValue(forecastSheet, "A2", "请按 15min 步长填写 96 行（1 天 × 96 点/天），第 1 列为时间、第 2 列为温度、第 3 列为辐照度（光伏必填，负荷可留空）"); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "写入 Sheet2 提示失败: %s", err.Error()), nil)
		return
	}

	// ----- 序列化到内存 + 触发浏览器下载 -----
	buf, err := f.WriteToBuffer()
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "生成 Excel 失败: %s", err.Error()), nil)
		return
	}
	fileName := fmt.Sprintf("手动预测数据模板_%s.xlsx", time.Now().Format("20060102"))
	context.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	context.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	context.Header("Content-Length", strconv.Itoa(buf.Len()))
	if _, err := io.Copy(context.Writer, bytes.NewReader(buf.Bytes())); err != nil {
		log.Errorf("ManualPredictExcelTemplate 写出响应失败: %v", err)
		return
	}
}

// writeExcelTemplateHeader 把 headers 按列宽写入 sheet 第 1 行并冻结首行。
// 失败原因：传 widths 长度与 headers 不一致时，返回 error 让上层直接报错。
func writeExcelTemplateHeader(f *excelize.File, sheet string, headers []string, widths []int) error {
	if len(widths) != len(headers) {
		return fmt.Errorf("列宽数(%d)与表头数(%d)不匹配", len(widths), len(headers))
	}
	for i, h := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return fmt.Errorf("计算单元格坐标失败: %w", err)
		}
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return fmt.Errorf("写入表头 %s 失败: %w", h, err)
		}
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(sheet, col, col, float64(widths[i])); err != nil {
			return fmt.Errorf("设置列宽 %s 失败: %w", col, err)
		}
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	}); err != nil {
		return fmt.Errorf("冻结首行失败: %w", err)
	}
	return nil
}
