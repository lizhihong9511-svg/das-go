package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type equipmentTypeRepository struct {
	db *gorm.DB
}

func NewEquipmentTypeRepository(ds *datastore) store.EquipmentTypeRepository {
	return &equipmentTypeRepository{
		db: ds.db,
	}
}

func (r *equipmentTypeRepository) GetAllHasPsrtypeId(c *gin.Context) []*tbaseequipmenttype.TBaseEquipmentType {
	var equipmentTypeList []*tbaseequipmenttype.TBaseEquipmentType
	query := r.db.WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{})
	query = query.Where("psrtype_id is not null or psrtype_id != ''")
	result := query.Find(&equipmentTypeList)
	if result.Error != nil {
		return nil
	}
	return equipmentTypeList
}

func (r *equipmentTypeRepository) GetEquipmentTypeIds(ctx *gin.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	query := r.db.WithContext(ctx)
	query = query.Where("equipment_class = ?", equipmentClass)
	var list []*tbaseequipmenttype.TBaseEquipmentType
	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *equipmentTypeRepository) GetMaxId(ctx *gin.Context, equipmentClass int32) (*tbaseequipmenttype.TBaseEquipmentType, error) {
	var equipmentType tbaseequipmenttype.TBaseEquipmentType
	result := r.db.WithContext(ctx).Where("equipment_class = ?", equipmentClass).Order("id desc").First(&equipmentType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &equipmentType, nil
}

func (r *equipmentTypeRepository) Add(ctx *gin.Context, equipmentType *tbaseequipmenttype.TBaseEquipmentType) (bool, error) {
	result := r.db.WithContext(ctx).Create(equipmentType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentTypeRepository) Update(ctx *gin.Context, equipmentType *tbaseequipmenttype.TBaseEquipmentType) (bool, error) {
	result := r.db.WithContext(ctx).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("id = ?", equipmentType.ID).Updates(equipmentType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentTypeRepository) Delete(ctx *gin.Context, id int64) (bool, error) {
	//查询是否存在关联设备小类数据
	var countST int64
	resultST := r.db.WithContext(ctx).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("equipment_type = ?", id).Count(&countST)
	if resultST.Error != nil {
		return false, resultST.Error
	}
	if countST > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备小类数据")
	}
	//查询是否存在关联设备数据
	var count int64
	result := r.db.WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	resultDelete := r.db.WithContext(ctx).Where("id = ?", id).Delete(&tbaseequipmenttype.TBaseEquipmentType{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *equipmentTypeRepository) List(c *gin.Context, id int64, keyword string) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	var equipmentTypeList []*tbaseequipmenttype.TBaseEquipmentType
	query := r.db.WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{})
	if keyword != "" {
		query = query.Where("name LIKE ? OR alias_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if id > 0 {
		query = query.Where("equipment_class = ?", id)
	}
	result := query.Find(&equipmentTypeList)
	if result.Error != nil {
		return nil, result.Error
	}
	return equipmentTypeList, nil
}

func (r *equipmentTypeRepository) QueryModelByid(c *gin.Context, id int64) (*tbaseequipmenttype.TBaseEquipmentType, error) {
	var equipmentType tbaseequipmenttype.TBaseEquipmentType
	result := r.db.WithContext(c).Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("id = ?", id).First(&equipmentType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &equipmentType, nil
}

func (r *equipmentTypeRepository) IsUsedOfSmallType(c *gin.Context, id int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("equipment_type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}
