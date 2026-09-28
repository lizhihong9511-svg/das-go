package store

import (
	"context"

	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"gorm.io/gorm"
)

// Factory 定义仓储工厂接口
type Factory interface {
	HistoryOperateRepository() HistoryOperateRepository
	Close() error
	GetGORMDB() *gorm.DB
}

// HistoryOperateRepository 历史操作记录仓储接口
type HistoryOperateRepository interface {
	// Page 分页查询
	Page(ctx context.Context, pageIndex, pageSize int, conds ...func(*gorm.DB) *gorm.DB) ([]*model.HistoryOperate, int64, error)
	// List 列表查询
	List(ctx context.Context, conds ...func(*gorm.DB) *gorm.DB) ([]*model.HistoryOperate, error)
	// GetById 根据ID查询
	GetById(ctx context.Context, id string) (*model.HistoryOperate, error)
	// Save 保存记录
	Save(ctx context.Context, record *model.HistoryOperate) error
	// UpdateById 根据ID更新记录
	UpdateById(ctx context.Context, record *model.HistoryOperate) error
}
