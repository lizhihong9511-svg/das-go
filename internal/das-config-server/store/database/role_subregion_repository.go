package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolemap"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type roleSubregionRepository struct {
	db *gorm.DB
}

func NewRoleSubregionRepository(ds *datastore) store.RoleSubregionRepository {
	return &roleSubregionRepository{
		db: ds.db,
	}
}

func (r *roleSubregionRepository) DeleteByRoleId(c *gin.Context, id int64) (bool, error) {
	result := r.db.WithContext(c).Where("role_id = ?", id).Delete(&trolesubregion.TRoleSubregion{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *roleSubregionRepository) BatchCreate(c *gin.Context, subregions []*trolesubregion.TRoleSubregion) (bool, error) {
	result := r.db.WithContext(c).Create(subregions)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *roleSubregionRepository) List(c *gin.Context, id int64) ([]*trolesubregion.TRoleSubregion, error) {
	roleSubregionList := make([]*trolesubregion.TRoleSubregion, 0)
	result := r.db.WithContext(c).Where("role_id = ?", id).Find(&roleSubregionList)
	if result.Error != nil {
		return nil, result.Error
	}
	return roleSubregionList, nil
}

func (r *roleSubregionRepository) GetRoleList(c *gin.Context, ids []int64, mrid string) ([]*int64, error) {
	roleList := make([]*int64, 0)
	result := r.db.WithContext(c).Select("role_id").Where("role_id in (?) and region_mrid = ?", ids, mrid).Find(&roleList)
	if result.Error != nil {
		return nil, result.Error
	}
	return roleList, nil
}

func (r *roleSubregionRepository) DeleteMapByRoleId(c *gin.Context, id int64) (bool, error) {
	result := r.db.WithContext(c).Where("role_id = ?", id).Delete(&trolemap.TRoleMap{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *roleSubregionRepository) CreateMap(c *gin.Context, t *trolemap.TRoleMap) (bool, error) {
	result := r.db.WithContext(c).Model(&trolemap.TRoleMap{}).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *roleSubregionRepository) GetRoleMapList(c *gin.Context, roles []int64) ([]*trolemap.TRoleMap, error) {
	roleMapList := make([]*trolemap.TRoleMap, 0)
	result := r.db.WithContext(c).Where("role_id in (?)", roles).Find(&roleMapList)
	if result.Error != nil {
		return nil, result.Error
	}
	return roleMapList, nil
}
