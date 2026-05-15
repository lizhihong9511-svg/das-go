package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"gorm.io/gorm"
)

// SimulationLogRepository 仿真日志 Repository 实现
type SimulationLogRepository struct {
	db *gorm.DB
}

// NewSimulationLogRepository 创建仿真日志 Repository 实例
func NewSimulationLogRepository(ds *datastore) store.SimulationLogRepository {
	return &SimulationLogRepository{db: ds.db}
}

// SaveBatch 批量保存仿真日志
func (repo *SimulationLogRepository) SaveBatch(ctx context.Context, logs []*api.SimulationLog) error {
	if len(logs) == 0 {
		return nil
	}
	return repo.db.WithContext(ctx).CreateInBatches(logs, 100).Error
}

// GetByFeederIdAndMockId 根据馈线ID和模拟ID查询仿真日志列表
func (repo *SimulationLogRepository) GetByFeederIdAndMockId(ctx context.Context, feederId string, mockId string) ([]*api.SimulationLog, error) {
	var logs []*api.SimulationLog
	query := repo.db.WithContext(ctx)
	if feederId != "" {
		query = query.Where("feeder = ?", feederId)
	}
	if mockId != "" {
		query = query.Where("mock_id = ?", mockId)
	}
	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// QuerySimulationLogPage 分页查询仿真日志
func (repo *SimulationLogRepository) QuerySimulationLogPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, int64, error) {
	var logs []*api.SimulationLog
	var total int64
	query := repo.db.WithContext(ctx).Model(&api.SimulationLog{})

	if feederId != "" {
		query = query.Where("feeder = ?", feederId)
	}
	if mockId != "" {
		query = query.Where("mock_id = ?", mockId)
	}
	if simulateTime != "" {
		query = query.Where("simulate_time = ?", simulateTime)
	}
	if equipmentName != "" {
		query = query.Where("equipment_name LIKE ?", "%"+equipmentName+"%")
	}
	if mockType != "" {
		query = query.Where("type = ?", mockType)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (pageIndex - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// QuerySimulationAssessPage 分页查询仿真评估
func (repo *SimulationLogRepository) QuerySimulationAssessPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, int64, error) {
	var logs []*api.SimulationLog
	var total int64
	query := repo.db.WithContext(ctx).Model(&api.SimulationLog{})

	if feederId != "" {
		query = query.Where("feeder = ?", feederId)
	}
	if mockId != "" {
		query = query.Where("mock_id = ?", mockId)
	}
	if simulateTime != "" {
		query = query.Where("simulate_time = ?", simulateTime)
	}
	if equipmentName != "" {
		query = query.Where("equipment_name LIKE ?", "%"+equipmentName+"%")
	}
	if mockType != "" {
		query = query.Where("type = ?", mockType)
	}
	query = query.Where("target IS NOT NULL")
	query = query.Order("equipment_id DESC")

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (pageIndex - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// QueryStatisticsLog 查询统计日志列表
func (repo *SimulationLogRepository) QueryStatisticsLog(ctx context.Context, feederId string, mockId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error) {
	var logs []*api.SimulationLog
	query := repo.db.WithContext(ctx)

	if feederId != "" {
		query = query.Where("feeder = ?", feederId)
	}
	if mockId != "" {
		query = query.Where("mock_id = ?", mockId)
	}
	if simulateTime != "" {
		query = query.Where("simulate_time = ?", simulateTime)
	}
	if mockType != "" {
		query = query.Where("type = ?", mockType)
	}
	query = query.Where("target IS NOT NULL")

	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// GetLastLog 查询指定馈线的最新仿真日志
func (repo *SimulationLogRepository) GetLastLog(ctx context.Context, feederId string) (*api.SimulationLog, error) {
	var log api.SimulationLog
	err := repo.db.WithContext(ctx).Where("feeder = ?", feederId).Order("simulate_time DESC").First(&log).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &log, nil
}

// GetSimulationLogList 根据条件查询仿真日志列表
func (repo *SimulationLogRepository) GetSimulationLogList(ctx context.Context, feederId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error) {
	var logs []*api.SimulationLog
	query := repo.db.WithContext(ctx)
	if feederId != "" {
		query = query.Where("feeder = ?", feederId)
	}
	if simulateTime != "" {
		query = query.Where("simulate_time = ?", simulateTime)
	}
	if mockType != "" {
		query = query.Where("type = ?", mockType)
	}
	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}
