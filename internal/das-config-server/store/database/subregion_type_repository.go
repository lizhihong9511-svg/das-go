package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregiontype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type subregionTypeRepository struct {
	db *gorm.DB
}

func NewSubregionTypeRepository(ds *datastore) store.SubregionTypeRepository {
	return &subregionTypeRepository{
		db: ds.db,
	}
}

func (r *subregionTypeRepository) GetMaxId(c *gin.Context) (*tbasesubregiontype.TBaseSubregionType, error) {
	var subregionType tbasesubregiontype.TBaseSubregionType
	result := r.db.WithContext(c).Order("id desc").First(&subregionType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &subregionType, nil
}

func (r *subregionTypeRepository) Add(c *gin.Context, subregionType *tbasesubregiontype.TBaseSubregionType) (bool, error) {
	result := r.db.WithContext(c).Create(subregionType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionTypeRepository) Update(c *gin.Context, subregionType *tbasesubregiontype.TBaseSubregionType) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasesubregiontype.TBaseSubregionType{}).Where("id = ?", subregionType.ID).Updates(subregionType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	//查询是否存在关联区域数据
	var count int64
	result := r.db.WithContext(c).Model(&tbasesubregion.TBaseSubregion{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联区域数据")
	}
	resultDelete := r.db.WithContext(c).Model(&tbasesubregiontype.TBaseSubregionType{}).Where("id = ?", id).Delete(&tbasesubregiontype.TBaseSubregionType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *subregionTypeRepository) IsUsedOfSmallType(c *gin.Context, mrid int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasesubregion.TBaseSubregion{}).Where("type = ?", mrid).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r *subregionTypeRepository) BatchDelete(c *gin.Context, list []int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasesubregion.TBaseSubregion{}).Where("type in (?)", list).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联区域数据")
	}
	resultDelete := r.db.WithContext(c).Model(&tbasesubregiontype.TBaseSubregionType{}).Where("id in (?)", list).Delete(&tbasesubregiontype.TBaseSubregionType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *subregionTypeRepository) List(c *gin.Context) ([]*tbasesubregiontype.TBaseSubregionType, error) {
	var subregionTypeList []*tbasesubregiontype.TBaseSubregionType
	result := r.db.WithContext(c).Find(&subregionTypeList)
	if result.Error != nil {
		return nil, result.Error
	}
	return subregionTypeList, nil
}

func (r *subregionTypeRepository) QueryModelByid(c *gin.Context, id int64) (*tbasesubregiontype.TBaseSubregionType, error) {
	var subregionType tbasesubregiontype.TBaseSubregionType
	result := r.db.WithContext(c).Where("id = ?", id).First(&subregionType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &subregionType, nil
}

func (r *subregionTypeRepository) Page(c *gin.Context, page *int64, size *int64, keyword string) ([]*tbasesubregiontype.TBaseSubregionType, int, error) {
	var subregionType []*tbasesubregiontype.TBaseSubregionType
	query := r.db.WithContext(c).Model(&tbasesubregiontype.TBaseSubregionType{})
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(page, size)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id asc").
		Find(&subregionType).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return subregionType, int(total), nil
}
