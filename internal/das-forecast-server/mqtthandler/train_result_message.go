// @File train_result_message.go
// @Description alg-train 通过 MQTT 主题 "das/forecast/train/result" 推送的训练结果消息结构。
// @Description
// @Description 字段命名与 alg-train 推送 JSON 完全一致（snake_case）；
// @Description 通过 MQTT 主题字面订阅消费，handler 只关心本结构对应的业务行为。
// @Description
// @Description 落库策略：handler 不会把全部字段都写入 t_base_forecast_model，
// @Description 仅落 user 明确要求的 status / model_name / model_path / apply_time，
// @Description 其他字段（model_version / accuracy_percent / eval_metrics / train_loss /
// @Description val_loss / train_duration_seconds / epochs / model_size_bytes / finished_at /
// @Description supports_forecast_days / uses_hour_feature / plots）只写日志，
// @Description 避免越界扩字段。如未来要持久化，请显式在 t_base_forecast_model
// @Description 或新建 t_train_result 表里加列，本结构 + handler 同步更新。

package mqtthandler

// TrainResultMessage alg-train 训练结果消息。
//
// 与上游约定（snake_case JSON）的字段映射：
//   - task_id              : 异步任务 id，与 t_base_forecast_model.task_id 对应（核心查找 key）
//   - mrid                 : 模型台账 mrid（冗余字段，用于日志 / 排查）
//   - status               : 训练结果状态，"success" 视为成功，其他视为失败
//   - model_name           : ONNX 模型文件名（成功时落库）
//   - model_path           : 训练产物完整路径（成功时落库）
//   - model_version        : 模型版本号（日志）
//   - accuracy_percent     : 训练精度（success 时日志）
//   - train_loss           : 训练损失（日志）
//   - val_loss             : 验证损失（日志）
//   - train_duration_seconds: 训练时长秒（日志）
//   - epochs               : 训练轮数（日志）
//   - model_size_bytes     : 模型文件大小字节（日志）
//   - finished_at          : 训练完成时间（用于日志 / 排查）
//   - supports_forecast_days: 支持预测天数（日志）
//   - uses_hour_feature    : 是否使用时序特征（PV 场景，日志）
//   - eval_metrics         : 详细评估指标（MAPE / RMSE / MAE / R2 / ...，日志）
//   - plots                : 训练产物图路径 map（仅日志）
type TrainResultMessage struct {
	TaskID               string             `json:"task_id"`
	Mrid                 string             `json:"mrid"`
	Status               string             `json:"status"`
	ModelName            string             `json:"model_name"`
	ModelPath            string             `json:"model_path"`
	ModelVersion         string             `json:"model_version"`
	AccuracyPercent      float64            `json:"accuracy_percent"`
	TrainLoss            float64            `json:"train_loss"`
	ValLoss              float64            `json:"val_loss"`
	TrainDurationSeconds float64            `json:"train_duration_seconds"`
	Epochs               int                `json:"epochs"`
	ModelSizeBytes       int64              `json:"model_size_bytes"`
	FinishedAt           string             `json:"finished_at"`
	SupportsForecastDays string             `json:"supports_forecast_days"`
	UsesHourFeature      bool               `json:"uses_hour_feature"`
	EvalMetrics          map[string]float64 `json:"eval_metrics"`
	Plots                map[string]string  `json:"plots"`
}