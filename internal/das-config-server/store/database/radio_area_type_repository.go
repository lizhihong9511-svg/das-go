package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type radioAreaTypeRepository struct {
	db *gorm.DB
}

func NewRadioAreaTypeRepository(ds *datastore) store.RadioAreaTypeRepository {
	return &radioAreaTypeRepository{
		db: ds.db,
	}
}

func (r *radioAreaTypeRepository) GetByAliasName(c *gin.Context, typ string) (*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaType *tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Where("alias_name = ?", typ).First(&radioAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaType, nil
}

func (r *radioAreaTypeRepository) ListAll(c *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaTypes []*tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Find(&radioAreaTypes)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaTypes, nil
}

func (r *radioAreaTypeRepository) FindById(c *gin.Context, id int64) (*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaType *tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Where("id = ?", id).First(&radioAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaType, nil
}

func (r *radioAreaTypeRepository) GetMaxId(c *gin.Context) (*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaType *tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Order("id desc").First(&radioAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaType, nil
}

func (r *radioAreaTypeRepository) Add(c *gin.Context, areaType *tbaseradioareatype.TBaseRadioAreaType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Create(areaType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaTypeRepository) Update(c *gin.Context, areaType *tbaseradioareatype.TBaseRadioAreaType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Where("id = ?", areaType.ID).Updates(areaType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	//查询是否存在关联台区数据
	var count int64
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.New("存在关联台区数据")
	}
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	resultDelete := query.Where("id = ?", id).Delete(&tbaseradioareatype.TBaseRadioAreaType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *radioAreaTypeRepository) IsUsedOfSmallType(c *gin.Context, id int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r *radioAreaTypeRepository) BatchDelete(c *gin.Context, list []int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("type in ?", list).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.New("存在关联台区数据")
	}
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	resultDelete := query.Where("id in ?", list).Delete(&tbaseradioareatype.TBaseRadioAreaType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *radioAreaTypeRepository) Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbaseradioareatype.TBaseRadioAreaType, int, error) {
	var radioAreaTypeList []*tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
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
		Find(&radioAreaTypeList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return radioAreaTypeList, int(total), nil
}
