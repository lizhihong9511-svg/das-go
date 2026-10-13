// @File train_result_handler.go
// @Description 训练结果 MQTT 消息处理器。
// @Description
// @Description 监听主题 "das/forecast/train/result"，按 task_id 找到 t_base_forecast_model
// @Description 对应记录，按 status 字段更新终态：
// @Description   - status == "success" → StatusApply（已就绪，可用于预测）
// @Description   - 其他               → StatusFail  （训练失败）
// @Description
// @Description 异步训练链路闭环：
// @Description   1) service.ForecastModelService.Train 调 alg-train 入队 → 落 status=Training + task_id
// @Description   2) alg-train 异步训练完成 → 通过 MQTT 主题 "das/forecast/train/result" 推本消息
// @Description   3) 本 handler 收到后按 task_id 查模型 → 改 status=Apply/Fail + 落 model_name/model_path/apply_time
// @Description
// @Description 与 NATS 实现的差异：
// @Description   - MQTT 没有原生 ManualAck 机制（paho 走 QoS 1/2 收发确认，但 broker 不会因为业务失败重投）；
// @Description   - 业务失败仅记日志（errlog），由下一次连接恢复 / 重订阅后用最新消息覆盖；
// @Description   - 因此 handler 是幂等的：重复处理同 task_id 消息时 id+task_id 条件 update 第二次会 0 行，
// @Description     自然不会污染数据。
// @Description
// @Description 并发安全：
// @Description   - 条件 update `WHERE id=? AND task_id=?`：如果 task_id 已被并发请求改掉，
// @Description     影响 0 行 → 视为并发冲突，跳过；避免覆盖新一轮训练的 task_id。

package mqtthandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// TrainResultHandler 训练结果 MQTT 消息处理器。
type TrainResultHandler struct {
	srv srv_interface.Server
}

// NewTrainResultHandler 构造训练结果处理器。
func NewTrainResultHandler(srv srv_interface.Server) *TrainResultHandler {
	return &TrainResultHandler{srv: srv}
}

// Handle 处理一条训练结果消息。
//
//   - 解析失败 → 返回 error 便于上层日志排查；
//   - DB 失败 → 返回 error（MQTT 没有 ack/nak 重试机制，仅记日志）；
//   - 业务成功 / 找不到 task_id → 返回 nil。
func (h *TrainResultHandler) Handle(ctx context.Context, raw []byte) error {
	if h.srv == nil {
		return fmt.Errorf("训练结果处理器未注入 service, raw=%s", string(raw))
	}

	var payload TrainResultMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("解析消息失败: %w, raw=%s", err, string(raw))
	}
	if payload.TaskID == "" {
		return fmt.Errorf("消息缺 task_id, raw=%s", string(raw))
	}

	db := h.srv.Store().GetGORMDB().WithContext(ctx)

	// 1. 按 task_id 查模型。
	var m tbaseforecastmodel.TBaseForecastModel
	if err := db.Where("task_id = ?", payload.TaskID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 找不到视为"历史 task_id 已落库后改 task_id"或"测试消息"，静默跳过，
			// 避免业务误判。日志 warn 级别便于排查。
			log.Warnf("[MQ] 训练结果: task_id=%s 未找到对应模型（可能已重新训练或为历史/测试消息），跳过", payload.TaskID)
			return nil
		}
		return fmt.Errorf("查模型失败: %w", err)
	}

	// 2. 状态判定：success → Apply；其他 → Fail。
	newStatus := api.StatusFail
	if payload.Status == "success" {
		newStatus = api.StatusReady
	}

	// 3. 准备 update map。
	//   - model_name / model_path 仅成功时写（失败时没必要覆盖原值）；
	//   - 失败时不写 model_name / model_path，避免破坏原 apply 状态的模型文件路径。
	updates := map[string]interface{}{
		"status": newStatus,
	}
	if newStatus == api.StatusReady {
		if payload.ModelName != "" {
			updates["model_name"] = payload.ModelName
		}
		if payload.ModelPath != "" {
			updates["model_path"] = payload.ModelPath
		}
		updates["training_data_quality"] = payload.AccuracyPercent
	}

	// 4. 条件 update：id + task_id 双键兜底，
	//    避免覆盖并发新训练的 task_id（如果 m.TaskId 已被 service.Train 改写，RowsAffected = 0 → 跳过）。
	res := db.Model(&tbaseforecastmodel.TBaseForecastModel{}).
		Where("id = ? AND task_id = ?", m.ID, payload.TaskID).
		Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("更新模型状态失败: id=%s, task_id=%s, err=%w", m.ID, payload.TaskID, res.Error)
	}
	if res.RowsAffected == 0 {
		// 任务 id 已被并发改写（新一轮训练接管），跳过本条历史结果。
		log.Warnf("[MQ] 训练结果: id=%s, task_id=%s 的任务 id 已被并发改写，跳过本条历史结果", m.ID, payload.TaskID)
		return nil
	}

	// 5. 业务元数据日志（仅日志，不落库 —— 见 train_result_message.go 顶部说明）。
	log.Infof(
		"[MQ] 训练结果处理成功: id=%s, mrid=%s, task_id=%s, status=%s → %s, "+
			"model_name=%s, model_path=%s, model_version=%s, accuracy=%.4f%%, "+
			"train_loss=%.6f, val_loss=%.6f, duration=%.1fs, model_size=%d bytes, "+
			"finished_at=%s, supports_forecast_days=%s, uses_hour_feature=%v, eval_metrics=%v",
		m.ID, payload.Mrid, payload.TaskID, payload.Status, newStatus,
		payload.ModelName, payload.ModelPath, payload.ModelVersion, payload.AccuracyPercent,
		payload.TrainLoss, payload.ValLoss, payload.TrainDurationSeconds, payload.ModelSizeBytes,
		payload.FinishedAt, payload.SupportsForecastDays, payload.UsesHourFeature, payload.EvalMetrics,
	)
	return nil
}
