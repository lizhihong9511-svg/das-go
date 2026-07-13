package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeedertype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type feederTypeRepository struct {
	db *gorm.DB
}

func NewFeederTypeRepository(ds *datastore) store.FeederTypeRepository {
	return &feederTypeRepository{
		db: ds.db,
	}
}

func (r *feederTypeRepository) GetMaxId(c *gin.Context) (*tbasefeedertype.TBaseFeederType, error) {
	var feederType tbasefeedertype.TBaseFeederType
	result := r.db.WithContext(c).Order("id desc").First(&feederType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &feederType, nil
}

func (r *feederTypeRepository) Add(c *gin.Context, feederType *tbasefeedertype.TBaseFeederType) (bool, error) {
	result := r.db.WithContext(c).Create(&feederType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederTypeRepository) Update(c *gin.Context, feederType *tbasefeedertype.TBaseFeederType) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasefeedertype.TBaseFeederType{}).Where("id = ?", feederType.ID).Updates(feederType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	//查询是否存在关联馈线数据
	var count int64
	result := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联馈线数据")
	}
	resultDelete := r.db.WithContext(c).Model(&tbasefeedertype.TBaseFeederType{}).Where("id = ?", id).Delete(&tbasefeedertype.TBaseFeederType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *feederTypeRepository) IsUsedOfSmallType(c *gin.Context, mrid int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{}).Where("type = ?", mrid).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r *feederTypeRepository) BatchDelete(c *gin.Context, list []int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbasefeedertype.TBaseFeederType{}).Where("type in (?)", list).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联馈线数据")
	}
	resultDelete := r.db.WithContext(c).Model(&tbasefeedertype.TBaseFeederType{}).Where("id in (?)", list).Delete(&tbasefeedertype.TBaseFeederType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *feederTypeRepository) List(c *gin.Context) ([]*tbasefeedertype.TBaseFeederType, error) {
	var feederTypeList []*tbasefeedertype.TBaseFeederType
	result := r.db.WithContext(c).Find(&feederTypeList)
	if result.Error != nil {
		return nil, result.Error
	}
	return feederTypeList, nil
}

func (r *feederTypeRepository) GetOne(c *gin.Context, id int64) (*tbasefeedertype.TBaseFeederType, error) {
	var feederType tbasefeedertype.TBaseFeederType
	result := r.db.WithContext(c).Where("id = ?", id).First(&feederType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &feederType, nil
}

func (r *feederTypeRepository) Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbasefeedertype.TBaseFeederType, int, error) {
	var feederTypeList []*tbasefeedertype.TBaseFeederType
	query := r.db.WithContext(c).Model(&tbasefeedertype.TBaseFeederType{})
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
		Find(&feederTypeList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return feederTypeList, int(total), nil
}
