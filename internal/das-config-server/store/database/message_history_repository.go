package database

import (
	"errors"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_message_history"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type messageHistoryRepository struct {
	db *gorm.DB
}

func NewMessageHistoryRepository(ds *datastore) store.MessageHistoryRepository {
	return &messageHistoryRepository{
		db: ds.db,
	}
}

// GetById 根据ID获取消息历史
func (r *messageHistoryRepository) GetById(c *gin.Context, id string) (*t_message_history.TMessageHistory, error) {
	var messageHistory t_message_history.TMessageHistory
	err := r.db.WithContext(c).Where("id = ?", id).First(&messageHistory).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &messageHistory, nil
}

// SaveOrUpdate 保存或更新消息历史
func (r *messageHistoryRepository) SaveOrUpdate(c *gin.Context, messageHistory *t_message_history.TMessageHistory) (bool, error) {
	var existing t_message_history.TMessageHistory
	result := r.db.WithContext(c).Where("id = ?", messageHistory.Id).First(&existing)

	// 如果记录不存在，则创建新记录
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		err := r.db.WithContext(c).Create(messageHistory).Error
		if err != nil {
			return false, err
		}
		return true, nil
	} else if result.Error != nil {
		// 其他错误情况
		return false, result.Error
	}

	// 如果记录存在，则更新记录
	err := r.db.WithContext(c).Model(&existing).Updates(messageHistory).Error
	if err != nil {
		return false, err
	}
	return true, nil
}
