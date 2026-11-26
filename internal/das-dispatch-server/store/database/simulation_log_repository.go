package database

import (
	"context"
	"strings"
	"time"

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
	query = applySimulateTimeFilter(query, simulateTime)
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
	query = applySimulateTimeFilter(query, simulateTime)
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
	query = applySimulateTimeFilter(query, simulateTime)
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
	query = applySimulateTimeFilter(query, simulateTime)
	if mockType != "" {
		query = query.Where("type = ?", mockType)
	}
	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// simulateTimeLayouts 按精度从高到低排列的时间格式。
// 同时覆盖前端回传的 time.Time JSON 序列化结果（RFC3339），
// 以及服务内部用 time.Format("2006-01-02 15:04:05") 生成的字符串。
var simulateTimeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

// parseSimulateTime 解析查询条件中的时间字符串，并返回该字符串表达的
// 时间粒度。数据库中的 simulate_time 带亚秒精度，而查询参数通常只精确到
// 秒或毫秒，直接等值比较在 MySQL 会报 1292、在 SQLite 则会静默匹配不到，
// 因此统一改为 [t, t+window) 区间查询。
func parseSimulateTime(value string) (time.Time, time.Duration, bool) {
	s := strings.TrimSpace(value)
	if s == "" {
		return time.Time{}, 0, false
	}

	for _, layout := range simulateTimeLayouts {
		t, err := time.ParseInLocation(layout, s, time.Local)
		if err != nil {
			continue
		}

		window := time.Second
		switch {
		case layout == "2006-01-02":
			// 只给了日期，按整天匹配
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
			window = 24 * time.Hour
		case strings.Contains(s, "."):
			// 带亚秒部分，按毫秒匹配；先截断到毫秒，
			// 避免亚毫秒输入计算出落在区间外的下界。
			window = time.Millisecond
			t = t.Truncate(window)
		}
		return t, window, true
	}

	return time.Time{}, 0, false
}

// applySimulateTimeFilter 对 simulate_time 施加区间过滤。
// 无法解析时退回等值比较，保持原有行为。
func applySimulateTimeFilter(query *gorm.DB, simulateTime string) *gorm.DB {
	if simulateTime == "" {
		return query
	}

	t, window, ok := parseSimulateTime(simulateTime)
	if !ok {
		return query.Where("simulate_time = ?", simulateTime)
	}
	return query.Where("simulate_time >= ? AND simulate_time < ?", t, t.Add(window))
}
