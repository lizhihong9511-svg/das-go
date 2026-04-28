package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type mapInfoRepository struct {
	db *gorm.DB
}

func NewMapInfoRepository(ds *datastore) store.MapInfoRepository {
	return &mapInfoRepository{
		db: ds.db,
	}
}

func (r *mapInfoRepository) Add(c *gin.Context, info tmapinfo.TMapInfo) (bool, error) {
	result := r.db.WithContext(c).Create(info)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *mapInfoRepository) Update(c *gin.Context, info tmapinfo.TMapInfo) (bool, error) {
	result := r.db.WithContext(c).Where("adcode = ?", info.Adcode).Updates(info)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *mapInfoRepository) Delete(c *gin.Context, adcode string) (bool, error) {
	result := r.db.WithContext(c).Where("adcode = ?", adcode).Delete(tmapinfo.TMapInfo{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *mapInfoRepository) GeoJson(c *gin.Context, code string) (*tmapinfo.TMapInfo, error) {
	info := tmapinfo.TMapInfo{}
	result := r.db.WithContext(c).Where("adcode = ?", code).First(&info)
	if result.Error != nil {
		return nil, result.Error
	}
	return &info, nil
}

func (r *mapInfoRepository) List(c *gin.Context) ([]*tmapinfo.TMapInfo, error) {
	info := make([]*tmapinfo.TMapInfo, 0)
	result := r.db.WithContext(c).Find(&info)
	if result.Error != nil {
		return nil, result.Error
	}
	return info, nil
}
