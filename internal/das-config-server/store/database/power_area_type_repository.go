package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerareatype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type powerAreaTypeRepository struct {
	db *gorm.DB
}

func NewPowerAreaTypeRepository(ds *datastore) store.PowerAreaTypeRepository {
	return &powerAreaTypeRepository{
		db: ds.db,
	}
}

func (r *powerAreaTypeRepository) ListAll(c *gin.Context) ([]*tbasepowerareatype.TBasePowerAreaType, error) {
	var powerAreaTypes []*tbasepowerareatype.TBasePowerAreaType
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	result := query.Find(&powerAreaTypes)
	if result.Error != nil {
		return nil, result.Error
	}
	return powerAreaTypes, nil
}

func (r *powerAreaTypeRepository) FindById(c *gin.Context, id int64) (*tbasepowerareatype.TBasePowerAreaType, error) {
	var powerAreaType *tbasepowerareatype.TBasePowerAreaType
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	result := query.Where("id = ?", id).First(&powerAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return powerAreaType, nil
}

func (r *powerAreaTypeRepository) GetMaxId(c *gin.Context) (*tbasepowerareatype.TBasePowerAreaType, error) {
	var powerAreaType *tbasepowerareatype.TBasePowerAreaType
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	result := query.Order("id desc").First(&powerAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return powerAreaType, nil
}

func (r *powerAreaTypeRepository) Add(c *gin.Context, areaType *tbasepowerareatype.TBasePowerAreaType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	result := query.Create(areaType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaTypeRepository) Update(c *gin.Context, areaType *tbasepowerareatype.TBasePowerAreaType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	result := query.Where("id = ?", areaType.ID).Updates(areaType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	//查询是否存在关联供区数据
	var count int64
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联供区数据")
	}
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	resultDelete := query.Where("id = ?", id).Delete(&tbasepowerareatype.TBasePowerAreaType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *powerAreaTypeRepository) IsUsedOfSmallType(c *gin.Context, id int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{}).Where("id = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r *powerAreaTypeRepository) BatchDelete(c *gin.Context, list []int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("type in (?)", list).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联供区数据")
	}
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	resultDelete := query.Where("id in (?)", list).Delete(&tbasepowerareatype.TBasePowerAreaType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *powerAreaTypeRepository) Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbasepowerareatype.TBasePowerAreaType, int, error) {
	var powerAreaTypeList []*tbasepowerareatype.TBasePowerAreaType
	query := r.db.WithContext(c).Model(&tbasepowerareatype.TBasePowerAreaType{})
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(i, i2)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id asc").
		Find(&powerAreaTypeList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return powerAreaTypeList, int(total), nil
}
