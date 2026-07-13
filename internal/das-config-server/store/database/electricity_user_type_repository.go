package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type electricityUserTypeRepository struct {
	db *gorm.DB
}

func NewElectricityUserTypeRepository(ds *datastore) store.ElectricityUserTypeRepository {
	return &electricityUserTypeRepository{db: ds.db}
}

func (r electricityUserTypeRepository) ListAll(c *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error) {
	var electricityUserTypeList []*tbaseelectricityusertype.TBaseElectricityUserType
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Find(&electricityUserTypeList)
	if result.Error != nil {
		return nil, result.Error
	}
	return electricityUserTypeList, nil
}

func (r electricityUserTypeRepository) GetMaxId(c *gin.Context) (*tbaseelectricityusertype.TBaseElectricityUserType, error) {
	var electricityUserType tbaseelectricityusertype.TBaseElectricityUserType
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Order("id desc").First(&electricityUserType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &electricityUserType, nil
}

func (r electricityUserTypeRepository) Add(c *gin.Context, userType *tbaseelectricityusertype.TBaseElectricityUserType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Create(userType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r electricityUserTypeRepository) Update(c *gin.Context, userType *tbaseelectricityusertype.TBaseElectricityUserType) (bool, error) {
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Where("id = ?", userType.ID).Updates(userType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r electricityUserTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	//查询是否存在关联用户数据
	var count int64
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联用户数据")
	}
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	resultDelete := query.Where("id = ?", id).Delete(&tbaseelectricityusertype.TBaseElectricityUserType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r electricityUserTypeRepository) IsUsedOfSmallType(c *gin.Context, id int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r electricityUserTypeRepository) BatchDelete(c *gin.Context, list []int64) (bool, error) {
	//查询是否存在关联用户数据
	var count int64
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("type in (?)", list).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联用户数据")
	}
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	resultDelete := query.Where("id in (?)", list).Delete(&tbaseelectricityusertype.TBaseElectricityUserType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r electricityUserTypeRepository) GetOneById(c *gin.Context, id int64) (*tbaseelectricityusertype.TBaseElectricityUserType, error) {
	var electricityUserType tbaseelectricityusertype.TBaseElectricityUserType
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Where("id = (?)", id).First(&electricityUserType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &electricityUserType, nil
}

func (r electricityUserTypeRepository) Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbaseelectricityusertype.TBaseElectricityUserType, int, error) {
	var electricityUserTypeList []*tbaseelectricityusertype.TBaseElectricityUserType
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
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
		Find(&electricityUserTypeList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return electricityUserTypeList, int(total), nil
}
