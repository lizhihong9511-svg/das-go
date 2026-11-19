package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BalanceControlLogRepository struct {
	db *gorm.DB
	ds *datastore
}

func NewBalanceControlLogRepository(ds *datastore) *BalanceControlLogRepository {
	return &BalanceControlLogRepository{db: ds.db, ds: ds}
}

func (repo *BalanceControlLogRepository) GetByAreaId(ctx context.Context, areaIds []string, assessType enums.AssessTypeEnum) ([]*api.BalanceControlLog, error) {
	var logs []*api.BalanceControlLog
	query := repo.db.WithContext(ctx)
	if len(areaIds) > 0 {
		query = query.Where("area_id IN ?", areaIds)
	}
	// 根据控制类型筛选：ACTIVE-有功控制, REACTIVE-无功控制
	if assessType != "" {
		query = query.Where("control_type = ?", assessType)
	}
	// 只查询当天的记录
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.Add(24 * time.Hour)
	query = query.Where("send_time >= ?", todayStart).Where("send_time < ?", tomorrowStart)

	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// ListByManagerIds 根据管理ID集合查询控制记录
func (repo *BalanceControlLogRepository) ListByManagerIds(ctx context.Context, managerIds []string) ([]*api.BalanceControlLog, error) {
	// 如果管理ID集合为空，返回空列表
	if len(managerIds) == 0 {
		return []*api.BalanceControlLog{}, nil
	}

	var logs []*api.BalanceControlLog
	query := repo.db.WithContext(ctx)

	// 使用 IN 查询管理ID集合
	query = query.Where("control_manage_id IN ?", managerIds)

	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// ListByFeederIdAndManageId 根据馈线ID和管理ID查询控制记录
func (repo *BalanceControlLogRepository) ListByFeederIdAndManageId(ctx context.Context, feederId string, manageId string) ([]*api.BalanceControlLog, error) {
	var logs []*api.BalanceControlLog
	err := repo.db.WithContext(ctx).
		Where("feeder_id = ?", feederId).
		Where("control_manage_id = ?", manageId).
		Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// SaveOrUpdateBatch 批量保存或更新控制记录
func (repo *BalanceControlLogRepository) SaveOrUpdateBatch(ctx context.Context, logs []*api.BalanceControlLog) error {
	if len(logs) == 0 {
		return nil
	}

	return repo.db.WithContext(ctx).Save(logs).Error
}

// UpdateControlStatus 更新控制状态（用于超时检测）
// 方法作用：根据Redis中的执行结果更新控制日志状态
// 必要性：完成控制指令的状态追踪和结果记录
// 说明：语义为"到达检测点即判超时"，等价于 deadline=当前时间的 SyncControlResult
func (repo *BalanceControlLogRepository) UpdateControlStatus(ctx context.Context, logId string) error {
	_, err := repo.SyncControlResult(ctx, logId, time.Now())
	return err
}

// SyncControlResult 从Redis同步一次数采回执，按截止时间决定是否判超时
// 方法作用：读取配置服务写回的执行结果，落到控制日志并返回是否已进入终态
// 必要性：配置服务的结果 key 只保留 120 秒，调度侧必须在有效期内多次尝试读取，
// 否则会出现"设备实际已回执、调度仍判超时"的假超时
func (repo *BalanceControlLogRepository) SyncControlResult(ctx context.Context, logId string, deadline time.Time) (bool, error) {
	// 查询控制记录
	var controlLog api.BalanceControlLog
	err := repo.db.WithContext(ctx).Where("id = ?", logId).First(&controlLog).Error
	if err != nil {
		return true, err
	}

	// 只有运行中的状态才需要更新
	if controlLog.ControlStatus != enums.ControlStatusRun {
		return true, nil
	}

	// 从Redis获取执行结果（key 与 config-server base_task.go 写入格式一致：t_tmp_peiwang_result:<uuid>:<deviceId>）
	key := fmt.Sprintf("t_tmp_peiwang_result:%s:%s", controlLog.ID, controlLog.ControlID)
	resultStr, getErr := repo.getRedisValue(ctx, key)

	// 未取到结果：未到截止时间先不落状态，交由调用方重试；到点仍未取到才判超时
	if getErr != nil || resultStr == "" {
		if time.Now().Before(deadline) {
			if getErr != nil && !errors.Is(getErr, goredis.Nil) {
				log.Printf("控制回执读取失败(稍后重试): logId=%s, key=%s, err=%v", logId, key, getErr)
			}
			return false, nil
		}
		controlLog.ControlStatus = enums.ControlStatusTimeOut
		controlLog.Reason = buildMissingResultReason(getErr)
		return true, repo.db.WithContext(ctx).Save(&controlLog).Error
	}

	// 解析结果
	var tmpPWResult api.TmpPWResult
	if err := json.Unmarshal([]byte(resultStr), &tmpPWResult); err != nil {
		controlLog.ControlStatus = enums.ControlStatusTimeOut
		controlLog.Reason = fmt.Sprintf("数采回执解析失败: %v, 原始内容: %s", err, resultStr)
		return true, repo.db.WithContext(ctx).Save(&controlLog).Error
	}

	// 回执时间：配置服务写入的是毫秒时间戳
	controlLog.ReceiveTime = timeFromTimestamp(tmpPWResult.Time)

	switch tmpPWResult.Result {
	case 1:
		// 成功
		controlLog.ControlStatus = enums.ControlStatusSuccess
	case 2:
		// 配置服务已判定超时（设备未在同步等待窗口内回执）
		controlLog.ControlStatus = enums.ControlStatusTimeOut
		controlLog.Reason = fallbackReason(tmpPWResult.Reason, "数采侧判定超时：设备未在等待窗口内回执")
	case -1:
		// 请求中：仍未有最终结论，交给调用方在窗口内继续重试
		if time.Now().Before(deadline) {
			return false, nil
		}
		controlLog.ControlStatus = enums.ControlStatusTimeOut
		controlLog.Reason = fallbackReason(tmpPWResult.Reason, "数采侧超时：截止时间到达仍未返回最终结果")
	default:
		// 0 及其它未知值按失败处理
		controlLog.ControlStatus = enums.ControlStatusFail
		controlLog.Reason = fallbackReason(tmpPWResult.Reason, "数采侧返回失败")
	}

	return true, repo.db.WithContext(ctx).Save(&controlLog).Error
}

// buildMissingResultReason 构造"取不到回执"的超时原因
// 必要性：超时原因此前为空，导致前端与日志无法区分"设备未响应"和"调度未取到结果"
func buildMissingResultReason(getErr error) string {
	if getErr == nil || errors.Is(getErr, goredis.Nil) {
		return "超时未取到数采回执：Redis 中无该次下发结果（配置服务结果仅保留 120 秒，可能已过期）"
	}
	return fmt.Sprintf("超时未取到数采回执：读取 Redis 失败(%v)", getErr)
}

// fallbackReason 回执原因为空时使用默认原因
func fallbackReason(reason string, defaultReason string) string {
	if strings.TrimSpace(reason) == "" {
		return defaultReason
	}
	return reason
}

// getRedisValue 从Redis获取值
func (repo *BalanceControlLogRepository) getRedisValue(ctx context.Context, key string) (string, error) {
	if repo.ds == nil || repo.ds.redisClient == nil || repo.ds.redisClient.Client == nil {
		return "", fmt.Errorf("redis客户端未初始化")
	}
	return repo.ds.redisClient.Client.Get(ctx, key).Result()
}

// timeFromTimestamp 将时间戳转换为time.Time指针
// 说明：配置服务写入的是毫秒时间戳（如 1793702673012），按秒解析会得到公元 5 万年这种错误时间，
// 因此按量级自动识别：>=1e12 视为毫秒，否则视为秒（兼容历史秒级数据）
func timeFromTimestamp(ts int64) *time.Time {
	if ts <= 0 {
		return nil
	}
	var t time.Time
	if ts >= 1e12 {
		t = time.UnixMilli(ts)
	} else {
		t = time.Unix(ts, 0)
	}
	return &t
}

// GetByID 根据ID查询控制记录
func (repo *BalanceControlLogRepository) GetByID(ctx context.Context, id string) (*api.BalanceControlLog, error) {
	var controlLog api.BalanceControlLog
	err := repo.db.WithContext(ctx).Where("id = ?", id).First(&controlLog).Error
	if err != nil {
		return nil, err
	}
	return &controlLog, nil
}

// UpdateById 根据ID更新控制记录
func (repo *BalanceControlLogRepository) UpdateById(ctx context.Context, log *api.BalanceControlLog) error {
	return repo.db.WithContext(ctx).Save(log).Error
}

// UpdateControlSample 回写一次遥测采样结果
// 只更新采样相关的列：控制值、采样时间、采样状态。
// 必要性：采样任务与回执检测任务并发运行，若用整行 Save，两者会互相覆盖
// （采样回写把刚写入的 ControlStatus 覆盖回 RUN，或反之把 ControlValue 覆盖回 0）
func (repo *BalanceControlLogRepository) UpdateControlSample(ctx context.Context, logId string,
	value *float32, sampleTime time.Time, status string) error {

	updates := map[string]interface{}{
		"sample_time":   sampleTime,
		"sample_status": status,
	}
	if value != nil {
		updates["control_value"] = *value
	}
	return repo.db.WithContext(ctx).
		Model(&api.BalanceControlLog{}).
		Where("id = ?", logId).
		Updates(updates).Error
}

// DeleteByManageIds 根据管理ID集合删除控制记录
func (repo *BalanceControlLogRepository) DeleteByManageIds(ctx context.Context, manageIds []string) error {
	if len(manageIds) == 0 {
		return nil
	}
	return repo.db.WithContext(ctx).Where("control_manage_id IN ?", manageIds).Delete(&api.BalanceControlLog{}).Error
}
