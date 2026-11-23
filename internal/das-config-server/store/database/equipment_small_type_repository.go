package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type equipmentSmallTypeRepository struct {
	db *gorm.DB
}

func NewEquipmentSmallTypeRepository(ds *datastore) store.EquipmentSmallTypeRepository {
	return &equipmentSmallTypeRepository{db: ds.db}
}

func (r *equipmentSmallTypeRepository) GetOneByAliasName(c *gin.Context, s string) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var equipmentSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	result := r.db.WithContext(c).Where("alias_name = ?", s).First(&equipmentSmallType)
	if result.Error != nil {
		return nil, result.Error
	}
	return equipmentSmallType, nil
}

func (r *equipmentSmallTypeRepository) GetAllHasPsrtypeId(c *gin.Context) []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype {
	var equipmentSmallTypeList []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	result := r.db.WithContext(c).Where("psrtype_id is not null or psrtype_id != ''")
	result = result.Find(&equipmentSmallTypeList)
	if result.Error != nil {
		return nil
	}
	return equipmentSmallTypeList
}

func (r *equipmentSmallTypeRepository) GetEquipmentSmallTypeIdsByAliasName(ctx *gin.Context, aliasName []string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var result []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	return result, r.db.WithContext(ctx).Where("alias_name IN ?", aliasName).Find(&result).Error
}

func (r *equipmentSmallTypeRepository) GetMaxId(ctx *gin.Context) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var equipmentSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	result := r.db.WithContext(ctx).Order("id desc").First(&equipmentSmallType)
	if result.Error != nil {
		return nil, result.Error
	}
	return equipmentSmallType, nil
}

func (r *equipmentSmallTypeRepository) GetOneById(ctx *gin.Context, id int64) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var equipmentSmallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	result := r.db.WithContext(ctx).Where("id = ?", id).First(&equipmentSmallType)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return equipmentSmallType, nil
}

func (r *equipmentSmallTypeRepository) Add(ctx *gin.Context, smallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype) (bool, error) {
	result := r.db.WithContext(ctx).Create(smallType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentSmallTypeRepository) Update(ctx *gin.Context, smallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype) (bool, error) {
	result := r.db.WithContext(ctx).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("id = ?", smallType.ID).Updates(smallType)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentSmallTypeRepository) Delete(ctx *gin.Context, id int64) (bool, error) {
	//查询是否存在关联设备数据
	var count int64
	result := r.db.WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_smalltype = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	resultDelete := r.db.WithContext(ctx).Where("id = ?", id).Delete(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *equipmentSmallTypeRepository) BatchDelete(ctx *gin.Context, ids []int64) (bool, error) {
	//查询是否存在关联设备数据
	var count int64
	result := r.db.WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_smalltype IN ?", ids).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	resultDelete := r.db.WithContext(ctx).Where("id IN ?", ids).Delete(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{})
	if resultDelete.Error != nil {
		return false, resultDelete.Error
	}
	return true, nil
}

func (r *equipmentSmallTypeRepository) List(ctx *gin.Context) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var result []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	return result, r.db.WithContext(ctx).Find(&result).Error
}
func (r *equipmentSmallTypeRepository) ListByEquipmentClass(c *gin.Context, class int64) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var res []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	result := r.db.WithContext(c).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).
		Where("equipment_type IN (?)",
			r.db.WithContext(c).
				Table("t_base_equipment_type").
				Select("id").
				Where("equipment_class = ?", class)).
		Find(&res)
	return res, result.Error
}
func (r *equipmentSmallTypeRepository) ListByEquipmentType(c *gin.Context, etype int64, keyword string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var res []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	query := r.db.WithContext(c).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{})
	if etype != 0 {
		query = query.Where("equipment_type = ?", etype)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? or alias_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	result := query.Find(&res)
	return res, result.Error
}

func (r *equipmentSmallTypeRepository) ListNew(c *gin.Context, etype int64, keyword string, eclass int64) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var res []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	query := r.db.WithContext(c).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{})

	// 同时指定了电气类型和设备类型
	if eclass != 0 && etype != 0 {
		// 验证该设备类型是否属于指定的电气类型
		query = query.Where("equipment_type = ? AND equipment_type IN (?)",
			etype,
			r.db.WithContext(c).
				Table("t_base_equipment_type").
				Select("id").
				Where("equipment_class = ?", eclass))
	} else if eclass != 0 {
		// 只指定了电气类型，使用子查询避免IN列表过长
		query = query.Where("equipment_type IN (?)",
			r.db.WithContext(c).
				Table("t_base_equipment_type").
				Select("id").
				Where("equipment_class = ?", eclass))
	} else if etype != 0 {
		// 只指定了设备类型
		query = query.Where("equipment_type = ?", etype)
	}

	if keyword != "" {
		query = query.Where("name LIKE ? or alias_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	result := query.Find(&res)
	return res, result.Error
}

func (r *equipmentSmallTypeRepository) Page(c *gin.Context, dto equipment.EquipmentSmallTypeQueryDTO) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, int64, error) {
	var res []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	query := r.db.WithContext(c).Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{})

	// 同时指定了电气类型和设备类型
	if dto.EquipmentClass != nil && *dto.EquipmentClass != 0 && dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		// 验证该设备类型是否属于指定的电气类型
		query = query.Where("equipment_type = ? AND equipment_type IN (?)",
			dto.EquipmentType,
			r.db.WithContext(c).
				Table("t_base_equipment_type").
				Select("id").
				Where("equipment_class = ?", dto.EquipmentClass))
	} else if dto.EquipmentClass != nil && *dto.EquipmentClass != 0 {
		// 只指定了电气类型，使用子查询避免IN列表过长
		query = query.Where("equipment_type IN (?)",
			r.db.WithContext(c).
				Table("t_base_equipment_type").
				Select("id").
				Where("equipment_class = ?", dto.EquipmentClass))
	} else if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		// 只指定了设备类型
		query = query.Where("equipment_type = ?", dto.EquipmentType)
	}

	if dto.Keyword != nil && *dto.Keyword != "" {
		query = query.Where("name LIKE ? or alias_name LIKE ?", "%"+*dto.Keyword+"%", "%"+*dto.Keyword+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id desc").
		Find(&res).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return res, total, nil
}

func (r *equipmentSmallTypeRepository) IsUsedOfSmallType(c *gin.Context, id int64) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_smalltype = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}
