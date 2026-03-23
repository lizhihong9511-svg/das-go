package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"gorm.io/gorm"
)

type BalanceControlLogRepository struct {
	db *gorm.DB
}

func NewBalanceControlLogRepository(ds *datastore) *BalanceControlLogRepository {
	return &BalanceControlLogRepository{db: ds.db}
}

func (repo *BalanceControlLogRepository) GetByAreaId(ctx context.Context, areaId string, assessType enums.AssessTypeEnum) ([]*api.BalanceControlLog, error) {
	var logs []*api.BalanceControlLog
	query := repo.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	// 根据控制类型筛选：ACTIVE-有功控制, REACTIVE-无功控制
	if assessType != "" {
		query = query.Where("control_type = ?", assessType)
	}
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

	// TODO: 从Redis获取执行结果
	// key := fmt.Sprintf("YT:LOG:RESULT:%s:%s", controlLog.ID, controlLog.ControlID)
	// resultStr := redisUtil.Get(key)
	// 简化实现：暂时直接设置为超时
	controlLog.ControlStatus = enums.ControlStatusTimeOut

	// 更新记录
	return repo.db.WithContext(ctx).Save(&controlLog).Error
}
