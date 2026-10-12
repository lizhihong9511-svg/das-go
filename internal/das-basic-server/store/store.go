package store

import (
	"context"

	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"gorm.io/gorm"
)

// Factory 定义仓储工厂接口
type Factory interface {
	HistoryOperateRepository() HistoryOperateRepository
	DeviceHangTagRepository() DeviceHangTagRepository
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

// DeviceHangTagRepository 设备挂牌仓储接口
type DeviceHangTagRepository interface {
	// GetByEquipmentAndTagType 根据设备和牌类型查询
	GetByEquipmentAndTagType(ctx context.Context, equipmentMrid, tagTypeId string) (*model.DeviceHangTag, error)
	// Save 保存记录
	Save(ctx context.Context, record *model.DeviceHangTag) error
	// ListByEquipmentId 根据设备ID查询挂牌列表
	ListByEquipmentId(ctx context.Context, equipmentMrid string) ([]*model.DeviceHangTag, error)
	// ListByTagTypeId 根据牌类型ID查询挂牌列表
	ListByTagTypeId(ctx context.Context, tagTypeId string) ([]*model.DeviceHangTag, error)
}
