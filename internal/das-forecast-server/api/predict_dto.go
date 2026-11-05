// @File predict_dto.go
// @Description 手动预测（测试接口）相关 DTO。
// @Description
// @Description 入参字段严格对齐用户给出的样例 JSON：
// @Description {
// @Description     "mrid": "TAIQU_PV_001",                   # 注：手动预测接口不读取该字段；以 t_base_forecast_model.mrid 为准
// @Description     "load_data": [                            # 正好 672 点（过去 7 天）
// @Description         { "time":"2026-10-01 00:00:00", "power":1234.5, "temp":25.3, "irradiance":123.4 },
// @Description         ...
// @Description     ],
// @Description     "start_time": "2026-10-08 00:00:00",     # 必填：预测窗口起点（= load_data[671].time + 15min）
// @Description     "forecast_data": [                        # 正好 96 点（预测目标日）
// @Description         { "time":"2026-10-08 00:00:00", "temp":25.0, "irradiance":0.0 },
// @Description         ...
// @Description     ]
// @Description }
// @Description
// @Description 兼容说明：
// @Description   - forecast_data 是新协议字段（每点自带 time，上游按日内时刻编号分组）；
// @Description   - forecast_temp / forecast_irradiance 是旧协议的裸数组，保留用于兼容既有前端调用，
// @Description     两者互斥：填了 forecast_data 就以它为准，没填才回落到旧的两个数组。
// @Description
// @Description JSON tag 全部用 snake_case（与历史接口 / 上游 alg-* 约定保持一致），同时用 mapstructure tag
// @Description 兼容 snake_case 字段名解析（Viper 的 mapstructure 会强制 key 小写化）。

package api

import "time"

// ForecastDataPoint 预测目标时点的未来协变量（无 power）。
//
// 与 httpclient.ForecastPoint 一一对应，用于手动预测接口的入参 / 出参。
type ForecastDataPoint struct {
	Time       string  `json:"time"       mapstructure:"time"`
	Temp       float64 `json:"temp"       mapstructure:"temp"`
	Irradiance float64 `json:"irradiance" mapstructure:"irradiance"`
}

// ManualPredictRequest 手动预测（测试接口）入参。
//
// 字段对齐：
//   - LoadData            对应 "load_data"，672 点（过去 7 天，每 15min 1 点）。
//     复用 api.TrainLoadPoint：已包含 time/power/temp/irradiance 字段，
//     其中 temp/irradiance 为 *float64 指针，区分"未采集(nil)"与"显式 0"。
//   - StartTime           对应 "start_time"，预测窗口起点，格式 "2006-01-02 15:04:05"。
//   - ForecastData        对应 "forecast_data"，96 点未来协变量（新协议，每点带 time）。
//   - ForecastTemp        对应 "forecast_temp"，96 点未来温度（℃）（旧协议，兼容保留）。
//   - ForecastIrradiance  对应 "forecast_irradiance"，96 点未来辐照度（W/m²）（旧协议，兼容保留）。
//
// 备注：
//   - 入参样例里也有 "mrid" 字段，但实际手动预测不需要读取 —
//     系统按 model_id 查到模型后从表里取 mrid 填到上游请求，避免传错。
//   - 历史每个数据点的 time 字段是上游必填（第 0 步对齐 hour 特征），复用 TrainLoadPoint 已带该字段。
//   - ForecastData 优先：填了就用新协议；没填才回落到 ForecastTemp / ForecastIrradiance。
type ManualPredictRequest struct {
	Id                 string              `json:"id"            mapstructure:"id"`
	LoadData           []TrainLoadPoint    `json:"load_data"            mapstructure:"loadData"`
	StartTime          string              `json:"start_time"           mapstructure:"startTime"`
	ForecastData       []ForecastDataPoint `json:"forecast_data"        mapstructure:"forecastData"`
	ForecastTemp       []float64           `json:"forecast_temp"        mapstructure:"forecastTemp"`
	ForecastIrradiance []float64           `json:"forecast_irradiance"  mapstructure:"forecastIrradiance"`
}

// StartTimeAsTime 把 StartTime 字符串解析为 time.Time，便于校验 / 调试日志。
//
// 返回 err 是否为空：
//   - 原始字符串为空 → err 为 nil，时间零值；
//   - 解析成功 → err 为 nil，返回解析后的时间；
//   - 解析失败 → err 为非 nil（前端给定的格式异常）。
func (r *ManualPredictRequest) StartTimeAsTime() (time.Time, error) {
	if r == nil || r.StartTime == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", r.StartTime, time.Local)
}

// ManualPredictByRangeRequest 手动预测（按时间段）请求体。
//
// 与 ManualPredictById 的差异：不按 id 选模型，而是通过
// (mrid, modelType, algorithmType) 三元组定位预测模型台账行；
// 预测时间窗口由 startTime / endTime 指定（而非固定为"今日"）。
//
// 时间语义：
//   - startTime：预测窗口起点（同时也是历史窗口右界），须为 15min 对齐；
//   - endTime：预测窗口终点（开区间），须为 15min 对齐且晚于 startTime；
//     预测点数 = (endTime-startTime)/15min，不要求整数天——
//     输入多少个未来气象值就输出多少个预测值。
type ManualPredictByRangeRequest struct {
	RadioAreaMrid string `json:"radioAreaMrid" mapstructure:"radioAreaMrid"`
	Mrid          string `json:"mrid"          mapstructure:"mrid"`
	ModelType     string `json:"modelType"     mapstructure:"modelType"`
	AlgorithmType string `json:"algorithmType" mapstructure:"algorithmType"`
	StartTime     string `json:"startTime"     mapstructure:"startTime"`
	EndTime       string `json:"endTime"       mapstructure:"endTime"`
}

type PredictRequestVO struct {
	LoadData           []TrainLoadPoint    `json:"load_data"            mapstructure:"loadData"`
	StartTime          string              `json:"start_time"           mapstructure:"startTime"`
	ForecastData       []ForecastDataPoint `json:"forecast_data"        mapstructure:"forecastData"`
	ForecastTemp       []float64           `json:"forecast_temp"        mapstructure:"forecastTemp"`
	ForecastIrradiance []float64           `json:"forecast_irradiance"  mapstructure:"forecastIrradiance"`
}
