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
// @Description     "forecast_temp": [25.0, 25.3, ...],        # 正好 96 点
// @Description     "forecast_irradiance": [0.0, 100.0, ...]  # 正好 96 点（必填）
// @Description }
// @Description
// @Description JSON tag 全部用 snake_case（与历史接口 / 上游 alg-* 约定保持一致），同时用 mapstructure tag
// @Description 兼容 snake_case 字段名解析（Viper 的 mapstructure 会强制 key 小写化）。

package api

import "time"

// ManualPredictRequest 手动预测（测试接口）入参。
//
// 字段对齐：
//   - LoadData            对应 "load_data"，672 点（过去 7 天，每 15min 1 点）。
//     复用 api.TrainLoadPoint：已包含 time/power/temp/irradiance 字段，
//     其中 temp/irradiance 为 *float64 指针，区分"未采集(nil)"与"显式 0"。
//   - StartTime           对应 "start_time"，预测窗口起点，格式 "2006-01-02 15:04:05"。
//   - ForecastTemp        对应 "forecast_temp"，96 点未来温度（℃）。
//   - ForecastIrradiance  对应 "forecast_irradiance"，96 点未来辐照度（W/m²）。
//
// 备注：
//   - 入参样例里也有 "mrid" 字段，但实际手动预测不需要读取 —
//     系统按 model_id 查到模型后从表里取 mrid 填到上游请求，避免传错。
//   - 历史每个数据点的 time 字段是上游必填（第 0 步对齐 hour 特征），复用 TrainLoadPoint 已带该字段。
type ManualPredictRequest struct {
	Id                 string           `json:"id"            mapstructure:"id"`
	LoadData           []TrainLoadPoint `json:"load_data"            mapstructure:"load_data"`
	StartTime          string           `json:"start_time"           mapstructure:"start_time"`
	ForecastTemp       []float64        `json:"forecast_temp"        mapstructure:"forecast_temp"`
	ForecastIrradiance []float64        `json:"forecast_irradiance"  mapstructure:"forecast_irradiance"`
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

type PredictRequestVO struct {
	LoadData           []TrainLoadPoint `json:"load_data"            mapstructure:"load_data"`
	StartTime          string           `json:"start_time"           mapstructure:"start_time"`
	ForecastTemp       []float64        `json:"forecast_temp"        mapstructure:"forecast_temp"`
	ForecastIrradiance []float64        `json:"forecast_irradiance"  mapstructure:"forecast_irradiance"`
}
