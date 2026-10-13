package api

// TrainRequest 模型训练触发请求 DTO。
//
// 入参字段：
//   - id  必填，预测模型主键（t_base_forecast_model.id）
//
// 流程：
//  1. 按 id 在 t_base_forecast_model 查出记录，从 excel_path 读取保存的 Excel；
//  2. Excel 每行 = 一个 15min 采样点（列：时间 / 负荷 / 温度），自动聚合成 96 点/天；
//  3. 要求 ≥14 天 = 1344 个采样点，缺失直接报错不做降级；
//  4. 按 (model_type, algorithm_type) 在 options.ForecastTrainURLs 中取
//     对应的训练服务 URL，POST {mrid, load_data} 给上游；
//  5. 上游 200 后回写 training_data_size（如未回填则用解析点数）。
type TrainRequest struct {
	ID string `json:"id" form:"id" binding:"required"`
}

// TrainLoadPoint 训练上报的单点（与上游约定的 {time, power, temp} 形态）。
//
// 单位：
//   - time  字符串，统一归一化为 "2006-01-02 15:04:05"；
//   - power 负荷功率 kW；
//   - temp  温度 ℃，来自 Excel temp 列。
type TrainLoadPoint struct {
	Time          string   `json:"time"`                     // "2006-01-02 15:04:05"
	Power         float64  `json:"power"`                    // kW
	Temp          *float64 `json:"temp"`                     // ℃；nil → JSON null（"未采集"），0 → 0（"显式 0"，夜间合法值）
	Irradiance    *float64 `json:"irradiance"`               // 辐照度 W/m²；同上
	RadioAreaName string   `json:"radioAreaName,omitempty"`  // 台区名称（业务侧辅助标识）
}

// TrainLoadData 训练上报的负载数据整体 payload。
//
// 与上游约定结构保持一致：{mrid, load_data: [{time, power, temp}, ...]}。
// Mrid 来自 t_base_forecast_model.mrid；load_data 为按时间升序排列的 ≥14 天
// × 96 点/天 = 1344 个采样点。
type TrainLoadData struct {
	Mrid     string           `json:"mrid"`
	LoadData []TrainLoadPoint `json:"load_data"`
}
