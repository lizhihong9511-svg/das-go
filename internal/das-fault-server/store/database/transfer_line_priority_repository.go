package database

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/6/11 16:27
 * @desc
 * @version 1.0
 */

type TransferLinePriorityRepository struct {
	db *gorm.DB
}

// NewTransferLinePriorityRepository 创建实例
func NewTransferLinePriorityRepository(ds *datastore) *TransferLinePriorityRepository {
	return &TransferLinePriorityRepository{
		db: ds.db,
	}
}

func (r *TransferLinePriorityRepository) List() ([]*api.TransferLinePriority, error) {
	var list []*api.TransferLinePriority
	if err := r.db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
