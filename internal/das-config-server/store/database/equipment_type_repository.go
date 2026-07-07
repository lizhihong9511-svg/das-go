package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	baseErrors "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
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
		if baseErrors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 如果没有找到记录，返回nil和nil表示没有对应类型的记录
			return nil, nil
		}
		return nil, result.Error
	}
	return &equipmentType, nil
}

func (r *equipmentTypeRepository) Add(ctx *gin.Context, equipmentType *tbaseequipmenttype.TBaseEquipmentType) (bool, error) {
	// 如果ID为0，说明是新记录，让数据库自动生成ID
	if equipmentType.ID == 0 {
		// 使用数据库自动生成ID的方式
		result := r.db.WithContext(ctx).Omit("id").Create(equipmentType)
		if result.Error != nil {
			return false, result.Error
		}
	} else {
		// 如果指定了ID，需要确保ID不存在
		var existing tbaseequipmenttype.TBaseEquipmentType
		result := r.db.WithContext(ctx).Where("id = ?", equipmentType.ID).First(&existing)
		if result.Error == nil {
			// 记录已存在，返回错误
			return false, baseErrors.New("设备类型ID已存在")
		} else if !baseErrors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 其他数据库错误
			return false, result.Error
		}
		// ID不存在，可以插入
		result = r.db.WithContext(ctx).Create(equipmentType)
		if result.Error != nil {
			return false, result.Error
		}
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
		return false, baseErrors.WithCode(code.ErrBusinessCode, "存在关联设备小类数据")
	}
	//查询是否存在关联设备数据
	var count int64
	result := r.db.WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, baseErrors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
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
