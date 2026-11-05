package api

import "encoding/json"

// ModelQueryPageDTO 模型分页查询 DTO。
type ModelQueryPageDTO struct {
	Page          *int64 `json:"page" form:"page"`
	Rows          *int64 `json:"rows" form:"rows"`
	ModelType     string `json:"modelType" form:"modelType"`
	AlgorithmType string `json:"algorithmType" form:"algorithmType"`
	StartTime     string `json:"startTime" form:"startTime"`
	EndTime       string `json:"endTime" form:"endTime"`
	ModelName     string `json:"modelName" form:"modelName"`
	Status        string `json:"status" form:"status"`
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"`
}

// ModelTemplateDownloadRequest 模型模版下载入参。
//
// 对应上游 das-python-forecast 的 POST /api/upload_model/download 请求体：
//
//	{
//	    "mrid": "TAIQU_001",
//	    "model_type": "Photovoltaic",
//	    "algorithm_type": "LSTM",
//	    "is_variable_length": false
//	}
//
// 字段命名兼容两种风格：JSON body 优先按本服务前端习惯的驼峰解析
// （modelType / algorithmType / isVariableLength），
// 同时兼容上游样例中的下划线写法（model_type / algorithm_type / is_variable_length），
// query / form 参数同样支持驼峰。
type ModelTemplateDownloadRequest struct {
	Mrid             string `json:"mrid"             form:"mrid"             mapstructure:"mrid"`
	ModelType        string `json:"modelType"        form:"modelType"        mapstructure:"modelType"`
	AlgorithmType    string `json:"algorithmType"    form:"algorithmType"    mapstructure:"algorithmType"`
	IsVariableLength bool   `json:"isVariableLength" form:"isVariableLength" mapstructure:"isVariableLength"`
}

// UnmarshalJSON 兼容驼峰 / 下划线两种字段名。
//
// 上游样例用 model_type / algorithm_type / is_variable_length（下划线），
// 而本服务其它前端接口惯用驼峰，这里两种都接受，避免前端按不同风格调用时解析失败。
// 冲突时以驼峰为准。
func (r *ModelTemplateDownloadRequest) UnmarshalJSON(data []byte) error {
	type alias struct {
		Mrid                 string `json:"mrid"`
		ModelType            string `json:"modelType"`
		ModelTypeSnake       string `json:"model_type"`
		AlgorithmType        string `json:"algorithmType"`
		AlgorithmTypeSnake   string `json:"algorithm_type"`
		IsVariableLength     *bool  `json:"isVariableLength"`
		IsVariableLengthSnak *bool  `json:"is_variable_length"`
	}
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	r.Mrid = a.Mrid
	r.ModelType = a.ModelType
	if r.ModelType == "" {
		r.ModelType = a.ModelTypeSnake
	}
	r.AlgorithmType = a.AlgorithmType
	if r.AlgorithmType == "" {
		r.AlgorithmType = a.AlgorithmTypeSnake
	}
	if a.IsVariableLength != nil {
		r.IsVariableLength = *a.IsVariableLength
	} else if a.IsVariableLengthSnak != nil {
		r.IsVariableLength = *a.IsVariableLengthSnak
	}
	return nil
}

// ForecastDataQueryDTO 预测数据查询 DTO（不分页，按时间范围跨月合并）。
//
// 入参字段：mrid/modelType/algorithmType/startTime/endTime。
// 至少传一个时间范围（startTime/endTime），枚举覆盖 YYYYMM 子表并合并返回。
// 格式：YYYY-MM-DD HH:mm:ss。
type ForecastDataQueryDTO struct {
	RadioAreaMrid string `json:"radioAreaMrid"`
	Mrid          string `json:"mrid"`
	ModelType     string `json:"modelType"`
	AlgorithmType string `json:"algorithmType"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

// ForecastDataStatisticsDTO 预测数据统计 DTO。
//
// 入参字段：mrid/modelType/algorithmType/startTime/endTime。
// 至少传一个时间范围（startTime/endTime）。
type ForecastDataStatisticsDTO struct {
	RadioAreaMrid string `json:"radioAreaMrid"`
	Mrid          string `json:"mrid"`
	ModelType     string `json:"modelType"`
	AlgorithmType string `json:"algorithmType"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

// ForecastDataStatisticsVO 预测数据统计返回值。
//
// 预测值统计：基于 forecast_data 子表跨月聚合；
// 模型信息：通过 Mrid/modelType/algorithmType 在 t_base_forecast_model
// 中查出对应模型的 TrainingDataSize / TrainingDataQuality。
//
// 今日预测电量（TodayForecastEnergy）：
//   - 维度：服务器当前自然日 00:00:00 ~ 23:45:00（共 96 个 15min 采样点）；
//   - 筛选：与 dto 的 Mrid/ModelType/AlgorithmType 一致；
//   - 计算：Σ(value) × 0.25（每点 15min = 0.25h，单位 kW×h → kWh）；
//   - 当今日数据不足 96 点时按实际命中点数积分（与完整 24h 等价）。
type ForecastDataStatisticsVO struct {
	ValueMax            float64 `json:"valueMax"`            // 预测值最大值
	ValueMin            float64 `json:"valueMin"`            // 预测值最小值
	ValueAvg            float64 `json:"valueAvg"`            // 预测值平均值
	DataCount           int64   `json:"dataCount"`           // 时间范围内命中的预测数据条数
	TodayForecastEnergy float64 `json:"todayForecastEnergy"` // 今日预测电量（kWh）
	ModelMatched        bool    `json:"modelMatched"`        // 是否在 t_base_forecast_model 命中
	TrainingDataSize    int     `json:"trainingDataSize"`    // 模型训练数据量
	TrainingDataMonths  float64 `json:"trainingDataMonths"`  // 训练数据量换算成月数（保留1位小数）；按 30 天/月换算
	TrainingDataQuality float64 `json:"trainingDataQuality"` // 模型训练数据质量
}

// ForecastDataExportDTO 预测数据导出 DTO（按 FeederController.ExcelExport 风格）。
//
// 入参与 ForecastDataQueryDTO 一致，便于复用 List 接口的查询逻辑；
// 另支持 fileName / fileType 自定义文件名。
type ForecastDataExportDTO struct {
	Mrid          string `form:"mrid"        json:"mrid"`
	ModelType     string `form:"modelType"   json:"modelType"`
	AlgorithmType string `form:"algorithmType" json:"algorithmType"`
	StartTime     string `form:"startTime"   json:"startTime"`
	EndTime       string `form:"endTime"     json:"endTime"`
	FileName      string `form:"fileName"    json:"fileName"`
	FileType      string `form:"fileType"    json:"fileType"`
}

// PredictLoadPoint 预测入参中的负荷点（与 forecast 接口约定形态一致）。
type PredictLoadPoint struct {
	Time  string  `json:"time"`  // "2006-01-02 15:04:05"
	Power float64 `json:"power"` // 单位：kW
}

// PredictRequest 预测接口入参。
//
// 字段：mrid + 过去 7 天历史负荷 + 未来 1 天温度序列（96 点）；
// 真实预测接口由 httpclient.PredictionClient 调用，未配置 BaseURL 时走 Mock 占位。
type PredictRequest struct {
	Mrid         string             `json:"mrid"`
	LoadData     []PredictLoadPoint `json:"loadData"`
	ForecastTemp []float64          `json:"forecastTemp"`
}

// DecomposeLoadCurveRequest 负荷预测曲线分解请求。
//
// 入参与 ForecastDataQueryDTO 对齐（按时间范围跨月拉预测曲线）；
// 字段说明：
//   - 必填：startTime / endTime；
//   - 可选：mrid / modelType / algorithmType 用于过滤某一模型产生的预测。
//
// 响应端将预测功率曲线分解为：
//   - baseLoad    基础负荷（kW）：过去 7 天同时刻预测的中位数曲线；
//   - weatherLoad 气象预测（kW）：原功率 - 同时刻基础负荷，体现气象驱动部分。
//
// 前置条件：必须能拉满过去 7 天 × 96 桶 = 672 个历史样本，否则直接报错，
// 不做任何降级 / 估算。
type DecomposeLoadCurveRequest struct {
	Mrid          string `json:"mrid"`
	ModelType     string `json:"modelType"`
	AlgorithmType string `json:"algorithmType"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

// DecomposedLoadPoint 分解后的单点结果。
//
// 字段单位均为 kW；createTime 与原始预测点保持一致（"YYYY-MM-DD HH:mm:ss"）。
type DecomposedLoadPoint struct {
	CreateTime  string  `json:"createTime"`  // 与预测点同步
	Power       float64 `json:"power"`       // 原始预测功率 kW
	BaseLoad    float64 `json:"baseLoad"`    // 基础负荷 kW
	WeatherLoad float64 `json:"weatherLoad"` // 气象预测 kW
}

// DecomposeLoadCurveVO 负荷预测曲线分解结果。
//
// 仅返回按时间升序排列的分解点，每点包含：
//   - createTime  时间（YYYY-MM-DD HH:mm:ss）
//   - power       原始预测功率（kW）
//   - baseLoad    基础负荷功率（kW）— 过去 7 天同时刻预测的中位数
//   - weatherLoad 气象预测功率（kW）— power - baseLoad（不允许负）
//
// 算法固定为"典型日（同时刻中位数）"，历史样本必须覆盖满 7 天 × 96 桶 = 672 个，
// 否则返回业务错误，不做任何降级 / 估算。
type DecomposeLoadCurveVO struct {
	Points []DecomposedLoadPoint `json:"points"`
}

// ExcelInfoVO 模型训练用 Excel 文件的元信息 VO。
//
// 与存储路径解耦：仅暴露给前端用于"列表 → 详情"展示与下载触发所需的最小信息：
//   - id          预测模型主键；
//   - createTime  模型创建时间（"2006-01-02 15:04:05"）；
//   - fileName    文件名（含扩展名，如 "{id}_{时间戳}.xlsx"）；
//   - fileSize    文件字节数；不存在时为 0。
//
// 设计原则：不去拼接"完整路径"（避免泄漏服务器目录结构）；下载用独立接口，
// 前端拿到 fileName 后调 /config/forecast/model/excel/download?id={id} 触发。
type ExcelInfoVO struct {
	ID         string `json:"id"`
	CreateTime string `json:"createTime"`
	FileName   string `json:"fileName"`
	FileSize   int64  `json:"fileSize"`
}
