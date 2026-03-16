package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"gorm.io/gorm"
)

// BalanceConfigRepository repository.go/BalanceConfigRepository的接口的具体实现
type BalanceConfigRepository struct {
	db *gorm.DB //持有 GORM 数据库连接，用于执行 SQL
}

// NewBalanceConfigRepository 每次调用都创建一个新的 Repository 实例，包装传入的 db 连接
func NewBalanceConfigRepository(ds *datastore) *BalanceConfigRepository {
	return &BalanceConfigRepository{db: ds.db}
}

// FindByAreaId 根据区域ID查询配置
func (r *BalanceConfigRepository) FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceConfig, error) {
	var configs []*api.BalanceConfig // 1. 定义结果变量
	query := r.db.WithContext(ctx)   // 2. 获取带上下文的 DB 实例
	if areaId != "" {                // 3. 条件判断
		query = query.Where("area_id = ?", areaId) // 4. 动态添加查询条件
	}
	err := query.Find(&configs).Error // 5. 执行查询
	return configs, err               // 6. 返回结果
}

// SaveConfig 保存控制参数配置
// 使用 GORM 的 Save 方法批量保存配置（存在则更新，不存在则插入）
func (r *BalanceConfigRepository) SaveConfig(ctx context.Context, configs []*api.BalanceConfig) error {
	if len(configs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Save(configs).Error
}

// GetBalanceConfig 根据区域ID和运行状态查询配置
func (r *BalanceConfigRepository) GetBalanceConfig(ctx context.Context, areaId string, runStatus string) ([]*api.BalanceConfig, error) {
	var configs []*api.BalanceConfig
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	if runStatus != "" {
		query = query.Where("run_status = ?", runStatus)
	}
	err := query.Find(&configs).Error
	return configs, err
}

// ListByAreaIdAndType 根据区域ID、区域类型和运行状态查询配置
func (r *BalanceConfigRepository) ListByAreaIdAndType(ctx context.Context, areaId string, areaType enums.AreaTypeEnum, runStatus enums.StatusTypeEnum) ([]*api.BalanceConfig, error) {
	var configs []*api.BalanceConfig
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	query = query.Where("type = ?", areaType.Label)
	query = query.Where("run_status = ?", string(runStatus))
	err := query.Find(&configs).Error
	return configs, err
}

// ListByRunStatus 根据运行状态查询所有配置（用于定时任务）
func (r *BalanceConfigRepository) ListByRunStatus(ctx context.Context, runStatus enums.StatusTypeEnum) ([]*api.BalanceConfig, error) {
	var configs []*api.BalanceConfig
	query := r.db.WithContext(ctx)
	query = query.Where("run_status = ?", string(runStatus))
	err := query.Find(&configs).Error
	return configs, err
}

// ListRunLineIds 查询所有运行状态的线路ID列表
func (r *BalanceConfigRepository) ListRunLineIds(ctx context.Context) ([]string, error) {
	var lineIds []string
	err := r.db.WithContext(ctx).
		Model(&api.BalanceConfig{}).
		Select("DISTINCT area_id").
		Where("run_status = ?", "RUN").
		Where("type = ?", "LINE").
		Pluck("area_id", &lineIds).Error
	return lineIds, err
}
