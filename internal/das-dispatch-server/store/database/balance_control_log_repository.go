package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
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
func (repo *BalanceControlLogRepository) UpdateControlStatus(ctx context.Context, logId string) error {
	// 查询控制记录
	var controlLog api.BalanceControlLog
	err := repo.db.WithContext(ctx).Where("id = ?", logId).First(&controlLog).Error
	if err != nil {
		return err
	}

	// 只有运行中的状态才需要更新
	if controlLog.ControlStatus != enums.ControlStatusRun {
		return nil
	}

	// 从Redis获取执行结果（key 与 config-server base_task.go 写入格式一致：t_tmp_peiwang_result:<uuid>:<deviceId>）
	key := fmt.Sprintf("t_tmp_peiwang_result:%s:%s", controlLog.ID, controlLog.ControlID)
	resultStr, err := repo.getRedisValue(ctx, key)
	if err != nil || resultStr == "" {
		// Redis中没有结果，设置为超时
		controlLog.ControlStatus = enums.ControlStatusTimeOut
	} else {
		// 解析结果
		var tmpPWResult api.TmpPWResult
		if err := json.Unmarshal([]byte(resultStr), &tmpPWResult); err != nil {
			controlLog.ControlStatus = enums.ControlStatusTimeOut
		} else {
			if tmpPWResult.Result == 1 {
				// 成功
				controlLog.ControlStatus = enums.ControlStatusSuccess
				controlLog.ReceiveTime = timeFromTimestamp(tmpPWResult.Time)
			} else {
				// 失败
				controlLog.ControlStatus = enums.ControlStatusFail
				controlLog.ReceiveTime = timeFromTimestamp(tmpPWResult.Time)
				controlLog.Reason = tmpPWResult.Reason
			}
		}
	}

	// 更新记录
	return repo.db.WithContext(ctx).Save(&controlLog).Error
}

// getRedisValue 从Redis获取值
func (repo *BalanceControlLogRepository) getRedisValue(ctx context.Context, key string) (string, error) {
	if repo.ds == nil || repo.ds.redisClient == nil || repo.ds.redisClient.Client == nil {
		return "", fmt.Errorf("redis客户端未初始化")
	}
	return repo.ds.redisClient.Client.Get(ctx, key).Result()
}

// timeFromTimestamp 将时间戳转换为time.Time指针
func timeFromTimestamp(ts int64) *time.Time {
	t := time.Unix(ts, 0)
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

// DeleteByManageIds 根据管理ID集合删除控制记录
func (repo *BalanceControlLogRepository) DeleteByManageIds(ctx context.Context, manageIds []string) error {
	if len(manageIds) == 0 {
		return nil
	}
	return repo.db.WithContext(ctx).Where("control_manage_id IN ?", manageIds).Delete(&api.BalanceControlLog{}).Error
}
