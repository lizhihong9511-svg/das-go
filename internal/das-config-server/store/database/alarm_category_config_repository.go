package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmcategory"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type alarmCategoryConfigRepository struct {
	db *gorm.DB
}

func NewAlarmCategoryConfigRepository(ds *datastore) store.AlarmCategoryConfigRepository {
	return &alarmCategoryConfigRepository{
		db: ds.db,
	}
}

func (r *alarmCategoryConfigRepository) List(c *gin.Context) ([]*tbasealarmcategory.TBaseAlarmCategory, error) {
	var alarmCategoryConfig []*tbasealarmcategory.TBaseAlarmCategory
	if err := r.db.WithContext(c).Find(&alarmCategoryConfig).Error; err != nil {
		return nil, err
	}
	return alarmCategoryConfig, nil
}

func (r *alarmCategoryConfigRepository) SaveOrUpdate(c *gin.Context, category *tbasealarmcategory.TBaseAlarmCategory) (bool, error) {
	if err := r.db.WithContext(c).Save(category).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *alarmCategoryConfigRepository) GetById(c *gin.Context, id int) (*tbasealarmcategory.TBaseAlarmCategory, error) {
	var alarmCategoryConfig *tbasealarmcategory.TBaseAlarmCategory
	if err := r.db.WithContext(c).First(&alarmCategoryConfig, id).Error; err != nil {
		return nil, err
	}
	return alarmCategoryConfig, nil
}

func (r *alarmCategoryConfigRepository) UpdateCategoryById(c *gin.Context, id int, str string) (bool, error) {
	if err := r.db.WithContext(c).Model(&tbasealarmcategory.TBaseAlarmCategory{}).Where("id = ?", id).Update("category", str).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *alarmCategoryConfigRepository) UpdateWebUseFlag(c *gin.Context, id int32, flag int32) (bool, error) {
	if err := r.db.WithContext(c).Model(&tbasealarmcategory.TBaseAlarmCategory{}).Where("id = ?", id).Update("web_use_flag", flag).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *alarmCategoryConfigRepository) UpdateCUseFlag(c *gin.Context, id int32, flag int32) (bool, error) {
	if err := r.db.WithContext(c).Model(&tbasealarmcategory.TBaseAlarmCategory{}).Where("id = ?", id).Update("c_use_flag", flag).Error; err != nil {
		return false, err
	}
	return true, nil
}
