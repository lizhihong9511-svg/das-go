package database

import (
	"fmt"
	"net/http"

	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type alarmLevelConfigRepository struct {
	db *gorm.DB
}

func NewAlarmLevelConfigRepository(ds *datastore) store.AlarmLevelConfigRepository {
	return &alarmLevelConfigRepository{
		db: ds.db,
	}
}

func (r *alarmLevelConfigRepository) List(c *gin.Context) ([]*tbasealarmlevel.TBaseAlarmLevel, error) {
	var alarmLevels []*tbasealarmlevel.TBaseAlarmLevel
	if err := r.db.Find(&alarmLevels).Error; err != nil {
		return nil, err
	}
	return alarmLevels, nil
}

func (r *alarmLevelConfigRepository) Page(c *gin.Context, page *int64, rows *int64, name string) ([]*tbasealarmlevel.TBaseAlarmLevel, int, error) {
	var alarmLevels []*tbasealarmlevel.TBaseAlarmLevel
	query := r.db.WithContext(c).Model(&tbasealarmlevel.TBaseAlarmLevel{})
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(page, rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id asc").
		Find(&alarmLevels).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return alarmLevels, int(total), nil
}

func (r *alarmLevelConfigRepository) Update(c *gin.Context, config tbasealarmlevel.TBaseAlarmLevel) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tbasealarmlevel.TBaseAlarmLevel{}).Where("alarm_level = ?", config.AlarmLevel).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, configerr.New(configerr.AlarmErrLevelDuplicate, bizerr.ResponsePolicy{HTTPStatus: http.StatusInternalServerError, Success: true})
	}
	result := r.db.WithContext(c).Model(&tbasealarmlevel.TBaseAlarmLevel{}).Where("id = ?", config.ID).Updates(&config)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *alarmLevelConfigRepository) ResetColor(c *gin.Context, id int32) (*tbasealarmlevel.TBaseAlarmLevel, error) {
	var alarmLevel tbasealarmlevel.TBaseAlarmLevel
	result := r.db.WithContext(c).Model(&tbasealarmlevel.TBaseAlarmLevel{}).Where("id = ?", id).Find(&alarmLevel)
	if result.Error != nil {
		return nil, result.Error
	}
	return &alarmLevel, nil
}
