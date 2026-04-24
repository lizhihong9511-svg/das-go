package database

import (
	"errors"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type historyOperateRepository struct {
	db *gorm.DB
}

func NewHistoryOperateRepository(ds *datastore) store.HistoryOperateRepository {
	return &historyOperateRepository{
		db: ds.db,
	}
}

// GetById 根据ID获取遥控历史记录
func (r *historyOperateRepository) GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error) {
	var historyOperate t_history_operate.THistoryOperate
	err := r.db.WithContext(c).Where("id = ?", id).First(&historyOperate).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &historyOperate, nil
}

// SaveOrUpdate 保存或更新遥控历史记录
func (r *historyOperateRepository) SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error) {
	var existing t_history_operate.THistoryOperate
	result := r.db.WithContext(c).Where("id = ?", historyOperate.Id).First(&existing)

	// 如果记录不存在，则创建新记录
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		err := r.db.WithContext(c).Create(historyOperate).Error
		if err != nil {
			return false, err
		}
		return true, nil
	} else if result.Error != nil {
		// 其他错误情况
		return false, result.Error
	}

	// 如果记录存在，则更新记录
	err := r.db.WithContext(c).Model(&existing).Updates(historyOperate).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// SaveBatch 批量保存遥控历史记录
func (r *historyOperateRepository) SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error) {
	if len(historyOperates) == 0 {
		return true, nil
	}

	err := r.db.WithContext(c).CreateInBatches(historyOperates, 100).Error
	if err != nil {
		return false, err
	}
	return true, nil
}
